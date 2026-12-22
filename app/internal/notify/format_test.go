package notify

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"vcv/internal/certs"
	"vcv/internal/config"
)

var expiry = time.Date(2027, 1, 5, 12, 0, 0, 0, time.UTC)

func criticalMessage(names ...string) message {
	msg := message{tier: "critical", summary: "alert", critical: len(names)}
	for i, name := range names {
		msg.certificates = append(msg.certificates, certs.Certificate{ID: "prod|pki:" + strconv.Itoa(i), CommonName: name, ExpiresAt: expiry})
	}
	return msg
}

func encode(t *testing.T, webhookURL, format string, msg message) (*http.Request, string) {
	t.Helper()
	req, err := newWebhookRequest(context.Background(), webhookURL, format, msg)
	require.NoError(t, err)
	body, err := io.ReadAll(req.Body)
	require.NoError(t, err)
	return req, string(body)
}

func TestResolveFormat(t *testing.T) {
	tests := []struct {
		url, format, want string
	}{
		{"https://hooks.slack.com/services/a/b/c", "", "slack"},
		{"https://discord.com/api/webhooks/1/x", "", "discord"},
		{"https://ptb.discord.com/api/webhooks/1/x", "", "discord"},
		{"https://discord.com/api/webhooks/1/x/slack", "", "slack"},
		{"https://notdiscord.com/api/webhooks/1/x", "", "json"},
		{"https://ntfy.sh/topic", "", "ntfy"},
		{"https://ntfy.sh/topic?template=yes&m=x", "", "json"},
		{"https://prod-1.westeurope.logic.azure.com/workflows/x", "", "json"},
		{"https://chat.example.com/hooks/x", "", "json"},
		{"https://chat.example.com/hooks/x", "mattermost", "mattermost"},
		{"https://discord.com/api/webhooks/1/x", "json", "json"},
	}
	for _, tt := range tests {
		assert.Equal(t, tt.want, resolveFormat(tt.format, tt.url), tt.url)
	}
}

func TestWebhookRequest_ChatBodies(t *testing.T) {
	const text = "alert\\n\\n- `*.example.com`, expires 2027-01-05, in `prod/pki`"
	for format, want := range map[string]string{
		"slack":      `{"text":"` + text + `"}`,
		"mattermost": `{"text":"` + text + `"}`,
		"rocketchat": `{"text":"` + text + `"}`,
		"matrix":     `{"text":"` + text + `"}`,
		"discord":    `{"content":"` + text + `","allowed_mentions":{"parse":[]}}`,
	} {
		req, body := encode(t, "https://chat.example.com/x", format, criticalMessage("*.example.com"))
		assert.Equal(t, "application/json", req.Header.Get("Content-Type"), format)
		assert.JSONEq(t, want, body, format)
	}
}

func TestWebhookRequest_Teams(t *testing.T) {
	_, body := encode(t, "https://x.logic.azure.com/x", "teams", criticalMessage("*.example.com"))
	assert.JSONEq(t, `{"type":"message","attachments":[{
		"contentType":"application/vnd.microsoft.card.adaptive","contentUrl":null,
		"content":{"$schema":"http://adaptivecards.io/schemas/adaptive-card.json","type":"AdaptiveCard","version":"1.2","body":[
			{"type":"RichTextBlock","inlines":[{"type":"TextRun","text":"alert","weight":"bolder","color":"attention"}]},
			{"type":"RichTextBlock","inlines":[{"type":"TextRun","text":"- *.example.com, expires 2027-01-05, in prod/pki"}]}
		]}}]}`, body)
}

func TestWebhookRequest_Ntfy(t *testing.T) {
	req, body := encode(t, "https://ntfy.example.com/topic", "ntfy", criticalMessage("a.example.com"))
	assert.Equal(t, "alert\n- a.example.com, expires 2027-01-05, in prod/pki", body)
	assert.Equal(t, "VaultCertsViewer", req.Header.Get("Title"))
	assert.Equal(t, "high", req.Header.Get("Priority"))

	warning := criticalMessage("a.example.com")
	warning.tier = "warning"
	req, _ = encode(t, "https://ntfy.example.com/topic", "ntfy", warning)
	assert.Empty(t, req.Header.Get("Priority"))
	assert.Equal(t, "warning", req.Header.Get("Tags"))
}

func TestWebhookRequest_GenericKeepsTextAndListsEveryCertificate(t *testing.T) {
	_, body := encode(t, "https://example.com/x", "", criticalMessage(make([]string, 12)...))
	var payload webhookPayload
	require.NoError(t, json.Unmarshal([]byte(body), &payload))
	assert.Equal(t, "alert", payload.Text)
	assert.Len(t, payload.Certificates, 12)
	assert.Equal(t, "prod|pki:0", payload.Certificates[0].ID)
}

func TestWebhookRequest_CraftedNamesStayInert(t *testing.T) {
	_, body := encode(t, "https://x.example.com", "slack", criticalMessage("a`<!channel>\n- fake"))
	assert.JSONEq(t, `{"text":"alert\n\n- `+"`a'&lt;!channel&gt; - fake`"+`, expires 2027-01-05, in `+"`prod/pki`"+`"}`, body)
}

func TestWebhookRequest_LongListFitsDiscord(t *testing.T) {
	names := make([]string, 25)
	for i := range names {
		names[i] = strings.Repeat("é", 300)
	}
	msg := criticalMessage(names...)
	for i := range msg.certificates {
		msg.certificates[i].ID = strings.Repeat("v", 200) + "|" + strings.Repeat("m", 200) + ":1"
	}
	_, body := encode(t, "https://discord.com/api/webhooks/1/x", "", msg)
	var payload struct {
		Content string `json:"content"`
	}
	require.NoError(t, json.Unmarshal([]byte(body), &payload))
	assert.LessOrEqual(t, len([]rune(payload.Content)), 2000)
	assert.Contains(t, payload.Content, "- and 15 more")
}

func TestCertificateLines_FallBacks(t *testing.T) {
	msg := message{certificates: []certs.Certificate{
		{ID: "pki:01", SerialNumber: "01", ExpiresAt: expiry},
		{ID: "loose", CommonName: "b", ExpiresAt: expiry},
	}}
	assert.Equal(t, []string{"- 01, expires 2027-01-05, in pki", "- b, expires 2027-01-05"}, certificateLines(msg, plainName))
}

func TestNotifier_ListsNewCriticalCertificatesFirst(t *testing.T) {
	var bodies []webhookPayload
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		var payload webhookPayload
		_ = json.NewDecoder(r.Body).Decode(&payload)
		bodies = append(bodies, payload)
	}))
	defer server.Close()

	lister := &mutableCertLister{certificates: []certs.Certificate{certExpiringIn("known", 1), certExpiringIn("later", 20)}}
	n := New(lister, func() (config.Config, error) { return settingsWithWebhook(server.URL), nil })
	n.Check(context.Background())
	lister.certificates = append(lister.certificates, certExpiringIn("new", 5))
	n.Check(context.Background())

	require.Len(t, bodies, 2)
	ids := func(payload webhookPayload) (list []string) {
		for _, certificate := range payload.Certificates {
			list = append(list, certificate.ID)
		}
		return list
	}
	assert.Equal(t, []string{"known"}, ids(bodies[0]))
	assert.Equal(t, []string{"new", "known"}, ids(bodies[1]))
}

func TestNotifier_UsesConfiguredFormats(t *testing.T) {
	received := map[string]map[string]any{}
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		var payload map[string]any
		_ = json.NewDecoder(r.Body).Decode(&payload)
		received[r.URL.Path] = payload
	}))
	defer server.Close()

	settings := settingsWithTargets(config.WebhookTarget{URL: server.URL + "/routed", Format: "discord"})
	settings.Notifications.WebhookURL = server.URL + "/main"
	settings.Notifications.WebhookFormat = "teams"
	n := New(fakeCertLister{certificates: []certs.Certificate{certExpiringIn("a", 1)}}, func() (config.Config, error) { return settings, nil })
	n.Check(context.Background())

	assert.Contains(t, received["/main"], "attachments")
	assert.Contains(t, received["/routed"], "content")
}
