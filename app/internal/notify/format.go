package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode"

	"vcv/internal/certs"
	"vcv/internal/config"
)

// maxListedCertificates and maxFieldRunes keep a message within the tightest
// service limit (2000 characters on Discord).
const (
	maxListedCertificates = 10
	maxFieldRunes         = 60
)

// message is what an alert says, before it is encoded for a service.
type message struct {
	tier         string
	summary      string
	warning      int
	critical     int
	thresholds   config.ExpirationThresholds
	certificates []certs.Certificate
}

type webhookPayload struct {
	// Text is a plain-language summary that Slack-compatible receivers render.
	Text          string               `json:"text"`
	Tier          string               `json:"tier"`
	WarningCount  int                  `json:"warning_count"`
	CriticalCount int                  `json:"critical_count"`
	Thresholds    webhookThresholds    `json:"thresholds"`
	Certificates  []webhookCertificate `json:"certificates"`
}

type webhookThresholds struct {
	WarningDays  int `json:"warning_days"`
	CriticalDays int `json:"critical_days"`
}

type webhookCertificate struct {
	ID         string    `json:"id"`
	CommonName string    `json:"common_name"`
	ExpiresAt  time.Time `json:"expires_at"`
}

// resolveFormat picks the format of a target. Only hosts that serve a single
// service are detected; the rest keep the generic JSON body. Power Automate
// hosts are left out because any flow can sit behind them, not just Teams.
func resolveFormat(format, webhookURL string) string {
	if format != config.WebhookFormatAuto {
		return format
	}
	parsed, err := url.Parse(webhookURL)
	if err != nil {
		return config.WebhookFormatJSON
	}
	host := strings.ToLower(parsed.Hostname())
	query := parsed.Query()
	switch {
	case host == "hooks.slack.com":
		return config.WebhookFormatSlack
	case host == "discord.com" || host == "discordapp.com" || strings.HasSuffix(host, ".discord.com"):
		// Discord's own Slack-compatible endpoint expects a Slack body.
		if strings.HasSuffix(strings.TrimRight(parsed.Path, "/"), "/slack") {
			return config.WebhookFormatSlack
		}
		return config.WebhookFormatDiscord
	case host == "ntfy.sh" && !query.Has("template") && !query.Has("tpl"):
		// A template reads the fields of the generic JSON body.
		return config.WebhookFormatNtfy
	default:
		return config.WebhookFormatJSON
	}
}

// newWebhookRequest encodes the message for the target's service.
func newWebhookRequest(ctx context.Context, webhookURL, format string, msg message) (*http.Request, error) {
	resolved := resolveFormat(format, webhookURL)
	if resolved == config.WebhookFormatNtfy {
		return newNtfyRequest(ctx, webhookURL, msg)
	}
	body, err := json.Marshal(jsonBody(resolved, msg))
	if err != nil {
		return nil, fmt.Errorf("marshal webhook payload: %w", err)
	}
	return newRequest(ctx, webhookURL, "application/json", bytes.NewReader(body))
}

func newRequest(ctx context.Context, webhookURL, contentType string, body io.Reader) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, webhookURL, body)
	if err != nil {
		// The parse error quotes the URL, which is a secret.
		return nil, errWebhookDeliveryFailed
	}
	req.Header.Set("Content-Type", contentType)
	return req, nil
}

func jsonBody(format string, msg message) any {
	switch format {
	case config.WebhookFormatSlack:
		return map[string]any{"text": escapeSlack(markdownText(msg))}
	case config.WebhookFormatMattermost, config.WebhookFormatRocketChat, config.WebhookFormatMatrix:
		return map[string]any{"text": markdownText(msg)}
	case config.WebhookFormatDiscord:
		return map[string]any{
			"content":          markdownText(msg),
			"allowed_mentions": map[string]any{"parse": []string{}},
		}
	case config.WebhookFormatTeams:
		return teamsBody(msg)
	default:
		return genericBody(msg)
	}
}

func genericBody(msg message) webhookPayload {
	certificates := make([]webhookCertificate, 0, len(msg.certificates))
	for _, certificate := range msg.certificates {
		certificates = append(certificates, webhookCertificate{ID: certificate.ID, CommonName: certificate.CommonName, ExpiresAt: certificate.ExpiresAt})
	}
	return webhookPayload{
		Text:          msg.summary,
		Tier:          msg.tier,
		WarningCount:  msg.warning,
		CriticalCount: msg.critical,
		Thresholds:    webhookThresholds{WarningDays: msg.thresholds.Warning, CriticalDays: msg.thresholds.Critical},
		Certificates:  certificates,
	}
}

// teamsBody wraps the message in an Adaptive Card. Text runs are used because
// they do not interpret Markdown, unlike text blocks.
func teamsBody(msg message) map[string]any {
	color := "default"
	switch msg.tier {
	case tierCritical.String():
		color = "attention"
	case tierWarning.String():
		color = "warning"
	}
	blocks := []any{textRun(map[string]any{"text": msg.summary, "weight": "bolder", "color": color})}
	for _, line := range certificateLines(msg, plainName) {
		blocks = append(blocks, textRun(map[string]any{"text": line}))
	}
	return map[string]any{
		"type": "message",
		"attachments": []any{map[string]any{
			"contentType": "application/vnd.microsoft.card.adaptive",
			"contentUrl":  nil,
			"content": map[string]any{
				"$schema": "http://adaptivecards.io/schemas/adaptive-card.json",
				"type":    "AdaptiveCard",
				"version": "1.2",
				"body":    blocks,
			},
		}},
	}
}

func textRun(run map[string]any) map[string]any {
	run["type"] = "TextRun"
	return map[string]any{"type": "RichTextBlock", "inlines": []any{run}}
}

// newNtfyRequest posts plain text to the topic URL: ntfy only reads JSON sent
// to its root URL.
func newNtfyRequest(ctx context.Context, webhookURL string, msg message) (*http.Request, error) {
	text := strings.Join(append([]string{msg.summary}, certificateLines(msg, plainName)...), "\n")
	req, err := newRequest(ctx, webhookURL, "text/plain; charset=utf-8", strings.NewReader(text))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Title", "VaultCertsViewer")
	switch msg.tier {
	case tierCritical.String():
		req.Header.Set("Priority", "high")
		req.Header.Set("Tags", "rotating_light")
	case tierWarning.String():
		req.Header.Set("Tags", "warning")
	}
	return req, nil
}

// markdownText is the message for chat services. The blank line makes the
// list render as a list in strict Markdown (Matrix, Mattermost).
func markdownText(msg message) string {
	lines := certificateLines(msg, codeName)
	if len(lines) == 0 {
		return msg.summary
	}
	return msg.summary + "\n\n" + strings.Join(lines, "\n")
}

// certificateLines lists the certificates, one per line, up to
// maxListedCertificates.
func certificateLines(msg message, format func(string) string) []string {
	listed := msg.certificates[:min(len(msg.certificates), maxListedCertificates)]
	lines := make([]string, 0, len(listed)+1)
	for _, certificate := range listed {
		name := certificate.CommonName
		if strings.TrimSpace(name) == "" {
			name = certificate.SerialNumber
		}
		line := "- " + format(name) + ", expires " + certificate.ExpiresAt.UTC().Format(time.DateOnly)
		if source := certificateSource(certificate.ID); source != "" {
			line += ", in " + format(source)
		}
		lines = append(lines, line)
	}
	if rest := len(msg.certificates) - len(listed); rest > 0 {
		lines = append(lines, fmt.Sprintf("- and %d more", rest))
	}
	return lines
}

// certificateSource turns a "vault|mount:serial" ID into "vault/mount".
func certificateSource(id string) string {
	vaultID, mountSerial, found := strings.Cut(id, "|")
	if !found {
		vaultID, mountSerial = "", id
	}
	mount, _, found := strings.Cut(mountSerial, ":")
	if !found {
		return vaultID
	}
	if vaultID == "" {
		return mount
	}
	return vaultID + "/" + mount
}

// plainName keeps a certificate-controlled value on one line and short.
func plainName(value string) string {
	runes := []rune(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, value))
	if len(runes) > maxFieldRunes {
		return string(runes[:maxFieldRunes-1]) + "…"
	}
	return string(runes)
}

// codeName shows a value as inline code, so a wildcard name is not read as
// Markdown and a crafted one cannot mention people.
func codeName(value string) string {
	return "`" + strings.ReplaceAll(plainName(value), "`", "'") + "`"
}

func escapeSlack(text string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(text)
}
