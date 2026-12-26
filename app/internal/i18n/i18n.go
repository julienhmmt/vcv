package i18n

import (
	"net/http"
	"net/url"
	"strings"
	"vcv/internal/logger"
)

// Language represents a supported UI language.
type Language string

const (
	LanguageEnglish Language = "en"
	LanguageFrench  Language = "fr"
	LanguageGerman  Language = "de"
	LanguageItalian Language = "it"
	LanguageSpanish Language = "es"
)

// Messages contains all translatable UI strings used by the web interface.
type Messages struct {
	AppTitle                    string `json:"appTitle"`
	AppSubtitle                 string `json:"appSubtitle"`
	ButtonToggleTheme           string `json:"buttonToggleTheme"`
	ButtonClear                 string `json:"buttonClear"`
	ButtonClose                 string `json:"buttonClose"`
	ButtonCopyLink              string `json:"buttonCopyLink"`
	ButtonDensity               string `json:"buttonDensity"`
	SavedViewsApply             string `json:"savedViewsApply"`
	SavedViewsButton            string `json:"savedViewsButton"`
	SavedViewsDelete            string `json:"savedViewsDelete"`
	SavedViewsEmpty             string `json:"savedViewsEmpty"`
	SavedViewsEvicted           string `json:"savedViewsEvicted"`
	SavedViewsNamePlaceholder   string `json:"savedViewsNamePlaceholder"`
	SavedViewsSave              string `json:"savedViewsSave"`
	SavedViewsSaved             string `json:"savedViewsSaved"`
	SavedViewsTitle             string `json:"savedViewsTitle"`
	ButtonDetails               string `json:"buttonDetails"`
	ButtonDownloadPEM           string `json:"buttonDownloadPEM"`
	ButtonExport                string `json:"buttonExport"`
	ExportCSV                   string `json:"exportCSV"`
	ExportJSON                  string `json:"exportJSON"`
	ExportEmpty                 string `json:"exportEmpty"`
	ExportSuccess               string `json:"exportSuccess"`
	CommandPaletteTitle         string `json:"commandPaletteTitle"`
	CommandPaletteHint          string `json:"commandPaletteHint"`
	CommandPalettePlaceholder   string `json:"commandPalettePlaceholder"`
	CommandPaletteEmpty         string `json:"commandPaletteEmpty"`
	CommandPaletteCertsGroup    string `json:"commandPaletteCertsGroup"`
	CommandPaletteFiltersGroup  string `json:"commandPaletteFiltersGroup"`
	CommandPaletteActionsGroup  string `json:"commandPaletteActionsGroup"`
	CommandPaletteOpenAdmin     string `json:"commandPaletteOpenAdmin"`
	CommandPaletteSources       string `json:"commandPaletteSources"`
	ButtonRefresh               string `json:"buttonRefresh"`
	ButtonViewCA                string `json:"buttonViewCA"`
	CacheInvalidateFailed       string `json:"cacheInvalidateFailed"`
	CacheInvalidated            string `json:"cacheInvalidated"`
	CertificateInformationTitle string `json:"certificateInformationTitle"`
	ColumnCommonName            string `json:"columnCommonName"`
	ColumnCreatedAt             string `json:"columnCreatedAt"`
	ColumnExpiresAt             string `json:"columnExpiresAt"`
	ColumnSAN                   string `json:"columnSan"`
	ColumnStatus                string `json:"columnStatus"`
	DashboardCertsLabel         string `json:"dashboardCertsLabel"`
	DashboardOverviewLabel      string `json:"dashboardOverviewLabel"`
	DaysRemaining               string `json:"daysRemaining"`
	DaysRemainingShort          string `json:"daysRemainingShort"`
	DaysRemainingSingular       string `json:"daysRemainingSingular"`
	ExpiredDays                 string `json:"expiredDays"`
	ExpiredDaysSingular         string `json:"expiredDaysSingular"`
	ExpiringToday               string `json:"expiringToday"`
	ExpiryUnknown               string `json:"expiryUnknown"`
	DeselectAll                 string `json:"deselectAll"`
	DownloadPEMSuccess          string `json:"downloadPEMSuccess"`
	AdminDocsTitle              string `json:"adminDocsTitle"`
	AdminDocsError              string `json:"adminDocsError"`
	CaChainLabel                string `json:"caChainLabel"`
	CertUnnamed                 string `json:"certUnnamed"`
	CertTypeFilterAll           string `json:"certTypeFilterAll"`
	CertTypeFilterBoth          string `json:"certTypeFilterBoth"`
	CertTypeFilterMachine       string `json:"certTypeFilterMachine"`
	CertTypeFilterUnknown       string `json:"certTypeFilterUnknown"`
	CertTypeFilterUser          string `json:"certTypeFilterUser"`
	LabelCertificateType        string `json:"labelCertificateType"`
	FooterVaultSummary          string `json:"footerVaultSummary"`
	LabelFingerprintSHA1        string `json:"labelFingerprintSHA1"`
	LabelFingerprintSHA256      string `json:"labelFingerprintSHA256"`
	LabelIssuer                 string `json:"labelIssuer"`
	LabelKeyAlgorithm           string `json:"labelKeyAlgorithm"`
	LabelLanguage               string `json:"labelLanguage"`
	LabelLoading                string `json:"labelLoading"`
	LabelPEM                    string `json:"labelPem"`
	LabelRootCA                 string `json:"labelRootCA"`
	LabelIntermediateCA         string `json:"labelIntermediateCA"`
	LabelSerialNumber           string `json:"labelSerialNumber"`
	LabelSubject                string `json:"labelSubject"`
	LabelUsage                  string `json:"labelUsage"`
	LabelVault                  string `json:"labelVault"`
	LabelPKI                    string `json:"labelPki"`
	LoadDetailsNetworkError     string `json:"loadDetailsNetworkError"`
	LoadNetworkError            string `json:"loadNetworkError"`
	StatusLoadFailed            string `json:"statusLoadFailed"`
	ConfigLoadFailed            string `json:"configLoadFailed"`
	LoadSuccess                 string `json:"loadSuccess"`
	ModalVaultStatusTitle       string `json:"modalVaultStatusTitle"`
	MountSearchPlaceholder      string `json:"mountSearchPlaceholder"`
	MountSelectorTitle          string `json:"mountSelectorTitle"`
	MountSelectorTooltip        string `json:"mountSelectorTooltip"`
	MountStatsSelected          string `json:"mountStatsSelected"`
	MountStatsVaults            string `json:"mountStatsVaults"`
	NotificationCritical        string `json:"notificationCritical"`
	NotificationWarning         string `json:"notificationWarning"`
	PaginationInfo              string `json:"paginationInfo"`
	PaginationFirst             string `json:"paginationFirst"`
	PaginationJumpLabel         string `json:"paginationJumpLabel"`
	PaginationLast              string `json:"paginationLast"`
	PaginationNext              string `json:"paginationNext"`
	PaginationPageOf            string `json:"paginationPageOf"`
	PaginationPageSizeLabel     string `json:"paginationPageSizeLabel"`
	AutoRefreshLabel            string `json:"autoRefreshLabel"`
	AutoRefreshOff              string `json:"autoRefreshOff"`
	LastUpdatedLabel            string `json:"lastUpdatedLabel"`
	PaginationPrev              string `json:"paginationPrev"`
	SearchLabel                 string `json:"searchLabel"`
	TechnicalDetails            string `json:"technicalDetails"`
	ButtonBackToCertificate     string `json:"buttonBackToCertificate"`
	ButtonRetry                 string `json:"buttonRetry"`
	TableLoadFailed             string `json:"tableLoadFailed"`
	LabelSource                 string `json:"labelSource"`
	SortLabel                   string `json:"sortLabel"`
	SortDirectionToggle         string `json:"sortDirectionToggle"`
	SortByColumn                string `json:"sortByColumn"`
	DashboardResultCount        string `json:"dashboardResultCount"`
	ExpiryTimelineLabel         string `json:"expiryTimelineLabel"`
	TimelineWithinDays          string `json:"timelineWithinDays"`
	TimelineRangeDays           string `json:"timelineRangeDays"`
	TimelineBeyondDays          string `json:"timelineBeyondDays"`
	SearchPlaceholder           string `json:"searchPlaceholder"`
	SearchShortcutHint          string `json:"searchShortcutHint"`
	SelectAll                   string `json:"selectAll"`
	FilterChipSearch            string `json:"filterChipSearch"`
	FilterChipStatus            string `json:"filterChipStatus"`
	FilterChipCertType          string `json:"filterChipCertType"`
	FilterChipSources           string `json:"filterChipSources"`
	FilterChipExpiry            string `json:"filterChipExpiry"`
	FilterChipReset             string `json:"filterChipReset"`
	FilterIssuer                string `json:"filterIssuer"`
	FilterKeyAlgorithm          string `json:"filterKeyAlgorithm"`
	FilterKeySize               string `json:"filterKeySize"`
	FilterAll                   string `json:"filterAll"`
	FilterKeySizeBits           string `json:"filterKeySizeBits"`
	SourcesButtonAll            string `json:"sourcesButtonAll"`
	SourcesButtonPartial        string `json:"sourcesButtonPartial"`
	StatusLabelExpired          string `json:"statusLabelExpired"`
	StatusLabelRevoked          string `json:"statusLabelRevoked"`
	StatusLabelValid            string `json:"statusLabelValid"`
	VaultConnectionLost         string `json:"vaultConnectionLost"`
	VaultConnectionRestored     string `json:"vaultConnectionRestored"`
	AdminTitle                  string `json:"adminTitle"`
	AdminBackToVCV              string `json:"adminBackToVCV"`
	AdminSettingsSaved          string `json:"adminSettingsSaved"`
	AdminLogoutFailed           string `json:"adminLogoutFailed"`
	AdminLogout                 string `json:"adminLogout"`
	AdminLogin                  string `json:"adminLogin"`
	AdminPassword               string `json:"adminPassword"`
	AdminCriticalThreshold      string `json:"adminCriticalThreshold"`
	AdminWarningThreshold       string `json:"adminWarningThreshold"`
	AdminCORSOrigins            string `json:"adminCORSOrigins"`
	AdminVaults                 string `json:"adminVaults"`
	AdminVaultsHint             string `json:"adminVaultsHint"`
	AdminAddVault               string `json:"adminAddVault"`
	AdminSaveSettings           string `json:"adminSaveSettings"`
	AdminRestartNote            string `json:"adminRestartNote"`
	AdminRestartRequired        string `json:"adminRestartRequired"`
	AdminVaultID                string `json:"adminVaultID"`
	AdminVaultDisplayName       string `json:"adminVaultDisplayName"`
	AdminVaultAddress           string `json:"adminVaultAddress"`
	AdminVaultPKIMounts         string `json:"adminVaultPKIMounts"`
	AdminVaultToken             string `json:"adminVaultToken"`
	AdminVaultTokenReveal       string `json:"adminVaultTokenReveal"`
	AdminVaultTokenHide         string `json:"adminVaultTokenHide"`
	AdminVaultTLSCABase64       string `json:"adminVaultTLSCABase64"`
	AdminVaultTLSCAFile         string `json:"adminVaultTLSCAFile"`
	AdminVaultTLSCAPath         string `json:"adminVaultTLSCAPath"`
	AdminVaultTLSServerName     string `json:"adminVaultTLSServerName"`
	AdminVaultTLSInsecure       string `json:"adminVaultTLSInsecure"`
	AdminVaultNew               string `json:"adminVaultNew"`
	AdminVaultTLSInsecureWarn   string `json:"adminVaultTLSInsecureWarn"`
	AdminVaultEnabled           string `json:"adminVaultEnabled"`
	AdminVaultConnected         string `json:"adminVaultConnected"`
	AdminVaultDisconnected      string `json:"adminVaultDisconnected"`
	AdminVaultDisabled          string `json:"adminVaultDisabled"`
	AdminVaultRemove            string `json:"adminVaultRemove"`
	AdminVaultTLSTip            string `json:"adminVaultTLSTip"`
	AdminLoginHint              string `json:"adminLoginHint"`
	AdminVaultsEmpty            string `json:"adminVaultsEmpty"`
	AdminCORSOriginsHint        string `json:"adminCORSOriginsHint"`
	AdminVaultTokenHint         string `json:"adminVaultTokenHint"`
	AdminVaultTokenAddrChange   string `json:"adminTokenRequiredOnAddressChange"`
	AdminThresholdsHint         string `json:"adminThresholdsHint"`
	AdminMetrics                string `json:"adminMetrics"`
	AdminMetricsHint            string `json:"adminMetricsHint"`
	AdminMetricsPerCertificate  string `json:"adminMetricsPerCertificate"`
	AdminMetricsEnhanced        string `json:"adminMetricsEnhanced"`

	AdminNavThresholds             string `json:"adminNavThresholds"`
	AdminNavMetrics                string `json:"adminNavMetrics"`
	AdminNavCors                   string `json:"adminNavCors"`
	AdminNavVaults                 string `json:"adminNavVaults"`
	AdminMetricsPerCertificateDesc string `json:"adminMetricsPerCertificateDesc"`
	AdminMetricsEnhancedDesc       string `json:"adminMetricsEnhancedDesc"`
	AdminVaultCollapse             string `json:"adminVaultCollapse"`
	AdminVaultExpand               string `json:"adminVaultExpand"`
	AdminVaultPKIMountsHint        string `json:"adminVaultPKIMountsHint"`
	AdminVaultTLSOptions           string `json:"adminVaultTLSOptions"`

	CopyFailed string `json:"copyFailed"`

	// Added for the Svelte UI: status labels/descriptions, pagination,
	// banners, copy actions and admin strings the rewrite previously hardcoded.
	StatusLabelCritical              string `json:"statusLabelCritical"`
	StatusLabelWarning               string `json:"statusLabelWarning"`
	StatusDescValid                  string `json:"statusDescValid"`
	StatusDescWarning                string `json:"statusDescWarning"`
	StatusDescCritical               string `json:"statusDescCritical"`
	StatusDescExpired                string `json:"statusDescExpired"`
	StatusDescRevoked                string `json:"statusDescRevoked"`
	LabelValidity                    string `json:"labelValidity"`
	LabelCopy                        string `json:"labelCopy"`
	LabelCertificate                 string `json:"labelCertificate"`
	LabelCopied                      string `json:"labelCopied"`
	LabelCopyCommonName              string `json:"labelCopyCommonName"`
	LabelCopySerial                  string `json:"labelCopySerial"`
	LabelCopyPEM                     string `json:"labelCopyPem"`
	ButtonDone                       string `json:"buttonDone"`
	MountNoMatch                     string `json:"mountNoMatch"`
	CAIssuerCertificate              string `json:"caIssuerCertificate"`
	CAIssuerNotFound                 string `json:"caIssuerNotFound"`
	CAIssuerLoadError                string `json:"caIssuerLoadError"`
	AdminUsername                    string `json:"adminUsername"`
	AdminSigningIn                   string `json:"adminSigningIn"`
	AdminInvalidateCache             string `json:"adminInvalidateCache"`
	AdminThresholdsTitle             string `json:"adminThresholdsTitle"`
	AdminSaving                      string `json:"adminSaving"`
	HeaderSettings                   string `json:"headerSettings"`
	ShortcutsLine                    string `json:"shortcutsLine"`
	SavedViewsTooltip                string `json:"savedViewsTooltip"`
	OpensInNewTab                    string `json:"opensInNewTab"`
	AdminSessionExpired              string `json:"adminSessionExpired"`
	AdminErrThresholdRange           string `json:"adminErrThresholdRange"`
	AdminErrWebhookURL               string `json:"adminErrWebhookURL"`
	AdminErrVaultIDRequired          string `json:"adminErrVaultIDRequired"`
	AdminErrVaultIDDuplicate         string `json:"adminErrVaultIDDuplicate"`
	AdminErrVaultAddress             string `json:"adminErrVaultAddress"`
	AdminErrVaultTokenRequired       string `json:"adminErrVaultTokenRequired"`
	AdminFixErrors                   string `json:"adminFixErrors"`
	AdminThresholdOrder              string `json:"adminThresholdOrder"`
	AdminRoutedWebhookN              string `json:"adminRoutedWebhookN"`
	AdminVaultRemoved                string `json:"adminVaultRemoved"`
	AdminUndo                        string `json:"adminUndo"`
	AdminUnsavedChanges              string `json:"adminUnsavedChanges"`
	AdminDiscard                     string `json:"adminDiscard"`
	AdminVaultUnknown                string `json:"adminVaultUnknown"`
	NavAdmin                         string `json:"navAdmin"`
	ToastRefreshing                  string `json:"toastRefreshing"`
	ToastRefreshFailed               string `json:"toastRefreshFailed"`
	SkipToContent                    string `json:"skipToContent"`
	VaultsUnreachable                string `json:"vaultsUnreachable"`
	VaultsUnreachableHint            string `json:"vaultsUnreachableHint"`
	TableNoMatch                     string `json:"tableNoMatch"`
	TableCaption                     string `json:"tableCaption"`
	EmptyNoVaultsTitle               string `json:"emptyNoVaultsTitle"`
	EmptyNoVaultsHint                string `json:"emptyNoVaultsHint"`
	EmptyNoMountsTitle               string `json:"emptyNoMountsTitle"`
	EmptyNoMountsHint                string `json:"emptyNoMountsHint"`
	EmptyOpenAdmin                   string `json:"emptyOpenAdmin"`
	TableEmpty                       string `json:"tableEmpty"`
	TableEmptyHint                   string `json:"tableEmptyHint"`
	FooterMoreInfo                   string `json:"footerMoreInfo"`
	FooterLicense                    string `json:"footerLicense"`
	FooterLabel                      string `json:"footerLabel"`
	StatusConnecting                 string `json:"statusConnecting"`
	StatusNoVaults                   string `json:"statusNoVaults"`
	StatusNoVaultsConfigured         string `json:"statusNoVaultsConfigured"`
	PaginationRange                  string `json:"paginationRange"`
	PaginationResults                string `json:"paginationResults"`
	PaginationPageSizeAll            string `json:"paginationPageSizeAll"`
	AdminNavNotifications            string `json:"adminNavNotifications"`
	AdminWebhookURL                  string `json:"adminWebhookURL"`
	AdminWebhookURLHint              string `json:"adminWebhookURLHint"`
	AdminWebhookURLPlaceholder       string `json:"adminWebhookURLPlaceholder"`
	AdminWebhookStored               string `json:"adminWebhookStored"`
	AdminWebhookWillBeRemoved        string `json:"adminWebhookWillBeRemoved"`
	AdminRoutedWebhooks              string `json:"adminRoutedWebhooks"`
	AdminRoutedWebhooksHint          string `json:"adminRoutedWebhooksHint"`
	AdminRoutedWebhookURLPlaceholder string `json:"adminRoutedWebhookURLPlaceholder"`
	AdminAddWebhook                  string `json:"adminAddWebhook"`
	AdminRemoveWebhook               string `json:"adminRemoveWebhook"`
	AdminWebhookService              string `json:"adminWebhookService"`
	AdminWebhookServiceAuto          string `json:"adminWebhookServiceAuto"`
	AdminWebhookServiceJSON          string `json:"adminWebhookServiceJSON"`
	AdminWebhookTest                 string `json:"adminWebhookTest"`
	AdminWebhookTesting              string `json:"adminWebhookTesting"`
	AdminWebhookTestSent             string `json:"adminWebhookTestSent"`
	AdminWebhookTestRefused          string `json:"adminWebhookTestRefused"`
	AdminWebhookTestNoAnswer         string `json:"adminWebhookTestNoAnswer"`
	AdminWebhookTestFailed           string `json:"adminWebhookTestFailed"`
	AdminErrLogin                    string `json:"adminErrLogin"`
	AdminErrInvalidCredentials       string `json:"adminErrInvalidCredentials"`
	AdminErrTooManyAttempts          string `json:"adminErrTooManyAttempts"`
	AdminErrLoadSettings             string `json:"adminErrLoadSettings"`
	AdminErrSaveSettings             string `json:"adminErrSaveSettings"`
	AdminErrAddVault                 string `json:"adminErrAddVault"`
}

// Response is the payload returned by the /api/i18n endpoint.
type Response struct {
	Language Language `json:"language"`
	Messages Messages `json:"messages"`
}

// Shared literals reused verbatim across language bundles (fallbacks kept
// identical where no translation is needed).
const (
	msgAppSubtitle        = "Monitor Vault/OpenBao certificate expirations"
	msgSearchShortcutHint = "Press / to focus search"
	msgResetFilters       = "Reset filters"
	msgSourcesAll         = "Sources: {total}/{total}"
	msgSourcesPartial     = "Sources: {selected}/{total}"
	msgAdminTitle         = "VaultCertsViewer Admin"
	msgVaultsOK           = "Vaults: {{up}}/{{total}} OK"
	msgLangResolved       = "language resolved"
	msgWithinDaysEN       = "≤ {days} days"
	msgWithinDaysFR       = "≤ {days} jours"
	msgWithinDaysES       = "≤ {days} días"
	msgWithinDaysDE       = "≤ {days} Tage"
	msgWithinDaysIT       = "≤ {days} giorni"
)

var englishMessages = Messages{
	AppTitle:                       "VaultCertsViewer",
	AppSubtitle:                    msgAppSubtitle,
	SearchShortcutHint:             msgSearchShortcutHint,
	ButtonToggleTheme:              "Toggle theme",
	ButtonClear:                    "Clear",
	ButtonClose:                    "Close",
	ButtonCopyLink:                 "Copy link",
	ButtonDensity:                  "Row density",
	SavedViewsApply:                "Apply",
	SavedViewsButton:               "Views",
	SavedViewsDelete:               "Delete view",
	SavedViewsEmpty:                "No saved views yet. Save the current filters to reuse them later.",
	SavedViewsEvicted:              "Saved view limit reached: the oldest view was removed.",
	SavedViewsNamePlaceholder:      "View name",
	SavedViewsSave:                 "Save current view",
	SavedViewsSaved:                "View saved",
	SavedViewsTitle:                "Saved views",
	ButtonDetails:                  "Details",
	ButtonDownloadPEM:              "Download PEM",
	ButtonExport:                   "Export",
	ExportCSV:                      "Export CSV",
	ExportJSON:                     "Export JSON",
	ExportEmpty:                    "Nothing to export",
	ExportSuccess:                  "Exported {count} certificate(s)",
	CommandPaletteTitle:            "Command palette",
	CommandPaletteHint:             "Jump to a certificate or run a command",
	CommandPalettePlaceholder:      "Search certificates or commands…",
	CommandPaletteEmpty:            "No results found.",
	CommandPaletteCertsGroup:       "Certificates",
	CommandPaletteFiltersGroup:     "Filter by status",
	CommandPaletteActionsGroup:     "Actions",
	CommandPaletteOpenAdmin:        "Open admin panel",
	CommandPaletteSources:          "Certificate sources",
	ButtonRefresh:                  "Refresh",
	ButtonViewCA:                   "View intermediate CA",
	CacheInvalidateFailed:          "Failed to clear cache",
	CacheInvalidated:               "Cache cleared and data refreshed",
	CertificateInformationTitle:    "Certificate information",
	ColumnCommonName:               "Common name",
	ColumnCreatedAt:                "Created at",
	ColumnExpiresAt:                "Expires at",
	ColumnSAN:                      "SAN",
	ColumnStatus:                   "Status",
	DashboardCertsLabel:            "certs",
	DashboardOverviewLabel:         "Certificate status overview",
	DaysRemaining:                  "{{days}} days remaining",
	DaysRemainingShort:             "{{days}}d",
	DaysRemainingSingular:          "{{days}} day remaining",
	ExpiredDays:                    "Expired {{days}} days ago",
	ExpiredDaysSingular:            "Expired {{days}} day ago",
	ExpiringToday:                  "Expires today",
	ExpiryUnknown:                  "Unknown",
	DeselectAll:                    "Deselect all",
	DownloadPEMSuccess:             "Certificate PEM downloaded successfully",
	AdminDocsTitle:                 "Admin documentation",
	AdminDocsError:                 "Failed to load documentation",
	CertUnnamed:                    "Unnamed certificate",
	CertTypeFilterAll:              "All types",
	CertTypeFilterBoth:             "Machine + user",
	CertTypeFilterMachine:          "Machine",
	CertTypeFilterUnknown:          "Unknown type",
	CertTypeFilterUser:             "User",
	FooterVaultSummary:             "Vaults: {{up}}/{{total}} up",
	LabelFingerprintSHA1:           "SHA-1 Fingerprint",
	LabelFingerprintSHA256:         "SHA-256 Fingerprint",
	LabelIssuer:                    "Issuer",
	LabelKeyAlgorithm:              "Key Algorithm",
	LabelLanguage:                  "Language",
	LabelLoading:                   "Loading...",
	CaChainLabel:                   "Certificate chain",
	LabelCertificate:               "Certificate",
	LabelCertificateType:           "Certificate type",
	LabelPEM:                       "PEM Certificate",
	LabelRootCA:                    "Root CA",
	LabelIntermediateCA:            "Intermediate CA",
	LabelSerialNumber:              "Serial Number",
	LabelSubject:                   "Subject",
	LabelUsage:                     "Usage",
	LabelVault:                     "Vault",
	LabelPKI:                       "PKI",
	LoadDetailsNetworkError:        "Network error loading certificate details. Please try again.",
	LoadNetworkError:               "Network error loading certificates. Please try again.",
	StatusLoadFailed:               "Failed to fetch status",
	ConfigLoadFailed:               "Failed to fetch config",
	LoadSuccess:                    "Certificates loaded successfully",
	ModalVaultStatusTitle:          "Vault status",
	MountSearchPlaceholder:         "Search vaults or PKI engines...",
	MountSelectorTitle:             "Certificate sources",
	MountSelectorTooltip:           "Select which certificate sources to display",
	MountStatsSelected:             "Selected",
	MountStatsVaults:               "Vaults",
	NotificationCritical:           "{{count}} certificate(s) expiring within {{threshold}} days or less!",
	NotificationWarning:            "{{count}} certificate(s) expiring within {{threshold}} days or less",
	PaginationInfo:                 "Page {{current}} of {{total}}",
	PaginationFirst:                "First page",
	PaginationJumpLabel:            "Page",
	PaginationLast:                 "Last page",
	PaginationNext:                 "Next",
	PaginationPageOf:               "of {total}",
	PaginationPageSizeLabel:        "Results per page",
	AutoRefreshLabel:               "Auto-refresh",
	AutoRefreshOff:                 "Off",
	LastUpdatedLabel:               "Updated {time}",
	PaginationPrev:                 "Previous",
	SearchLabel:                    "Search certificates",
	TechnicalDetails:               "Technical details",
	ButtonBackToCertificate:        "Back to certificate",
	ButtonRetry:                    "Retry",
	TableLoadFailed:                "Couldn't load certificates.",
	LabelSource:                    "Source",
	SortLabel:                      "Sort",
	SortDirectionToggle:            "Toggle sort direction",
	SortByColumn:                   "Sort by {column}",
	DashboardResultCount:           "{count} certificates",
	ExpiryTimelineLabel:            "Upcoming expirations",
	TimelineWithinDays:             msgWithinDaysEN,
	TimelineRangeDays:              "{from}–{to} days",
	TimelineBeyondDays:             "> {days} days",
	SearchPlaceholder:              "Search by Serial Number, Common Name (CN) or SAN",
	SelectAll:                      "Select all",
	FilterChipSearch:               "Search",
	FilterChipStatus:               "Status",
	FilterChipCertType:             "Type",
	FilterChipSources:              "Sources",
	FilterChipExpiry:               "Expiry",
	FilterChipReset:                msgResetFilters,
	FilterIssuer:                   "Issuer",
	FilterKeyAlgorithm:             "Key algorithm",
	FilterKeySize:                  "Key size",
	FilterAll:                      "All",
	FilterKeySizeBits:              "{size} bits",
	SourcesButtonAll:               msgSourcesAll,
	SourcesButtonPartial:           msgSourcesPartial,
	StatusLabelExpired:             "Expired",
	StatusLabelRevoked:             "Revoked",
	StatusLabelValid:               "Valid",
	VaultConnectionLost:            "Vault connection lost",
	VaultConnectionRestored:        "Vault connection restored",
	AdminTitle:                     msgAdminTitle,
	AdminBackToVCV:                 "Back to VCV",
	AdminSettingsSaved:             "Settings saved",
	AdminLogoutFailed:              "Logout failed",
	AdminLogout:                    "Logout",
	AdminLogin:                     "Login",
	AdminPassword:                  "Password",
	AdminCriticalThreshold:         "Critical threshold (days)",
	AdminWarningThreshold:          "Warning threshold (days)",
	AdminCORSOrigins:               "Allowed origins",
	AdminVaults:                    "Vaults",
	AdminVaultsHint:                "Vault and OpenBao instances to read certificates from.",
	AdminAddVault:                  "Add vault",
	AdminSaveSettings:              "Save settings",
	AdminRestartNote:               "Changes are persisted to the settings file. A server restart may be required for all changes to take effect.",
	AdminRestartRequired:           "Restart vcv to apply these changes",
	AdminVaultID:                   "ID",
	AdminVaultDisplayName:          "Display name",
	AdminVaultAddress:              "Address",
	AdminVaultPKIMounts:            "PKI mounts",
	AdminVaultToken:                "Token",
	AdminVaultTokenReveal:          "Reveal",
	AdminVaultTokenHide:            "Hide",
	AdminVaultTLSCABase64:          "TLS CA cert (base64)",
	AdminVaultTLSCAFile:            "TLS CA cert (file path)",
	AdminVaultTLSCAPath:            "TLS CA path (directory)",
	AdminVaultTLSServerName:        "TLS server name (SNI)",
	AdminVaultTLSInsecure:          "Skip TLS verification",
	AdminVaultNew:                  "New vault",
	AdminVaultTLSInsecureWarn:      "The vault certificate is not checked. Use this in development only.",
	AdminVaultEnabled:              "Enabled",
	AdminVaultConnected:            "Connected",
	AdminVaultDisconnected:         "Disconnected",
	AdminVaultDisabled:             "Disabled",
	AdminVaultRemove:               "Remove",
	AdminVaultTLSTip:               "Provide the CA as base64 or as a file or directory path. Base64 takes precedence. To encode a PEM bundle: base64 < ca.pem | tr -d '\\n'",
	AdminLoginHint:                 "Use the bcrypt-hashed password configured in settings.json.",
	AdminVaultsEmpty:               "No Vault instances configured yet. Click \"Add vault\" to get started.",
	AdminCORSOriginsHint:           "Sites allowed to call the API from a browser, separated by commas.",
	AdminVaultTokenHint:            "Leave blank to keep the stored token.",
	AdminVaultTokenAddrChange:      "Enter the token again when you change the address or TLS settings.",
	AdminThresholdsHint:            "Certificates expiring within these thresholds are flagged in the dashboard.",
	AdminMetrics:                   "Metrics",
	AdminMetricsHint:               "Configure Prometheus metrics collection behavior.",
	AdminMetricsPerCertificate:     "Per-certificate metrics",
	AdminMetricsEnhanced:           "Enhanced metrics",
	AdminNavThresholds:             "Thresholds",
	AdminNavMetrics:                "Metrics",
	AdminNavCors:                   "CORS",
	AdminNavVaults:                 "Vaults",
	AdminMetricsPerCertificateDesc: "High cardinality. Enable only if Prometheus is configured for it.",
	AdminMetricsEnhancedDesc:       "Adds gauges and histograms that group certificates by time to expiry.",
	AdminVaultCollapse:             "Collapse",
	AdminVaultExpand:               "Expand",
	AdminVaultPKIMountsHint:        "Comma-separated. First mount is the default.",
	AdminVaultTLSOptions:           "TLS options",
	CopyFailed:                     "Copy failed: clipboard unavailable",

	StatusLabelCritical:              "Critical",
	StatusLabelWarning:               "Warning",
	StatusDescValid:                  "All good",
	StatusDescWarning:                msgWithinDaysEN,
	StatusDescCritical:               msgWithinDaysEN,
	StatusDescExpired:                "Past expiry",
	StatusDescRevoked:                "Revoked by CA",
	LabelValidity:                    "Validity",
	LabelCopy:                        "Copy",
	LabelCopied:                      "Copied!",
	LabelCopyCommonName:              "Copy common name",
	LabelCopySerial:                  "Copy serial number",
	LabelCopyPEM:                     "Copy PEM",
	ButtonDone:                       "Done",
	MountNoMatch:                     "No mount matches.",
	CAIssuerCertificate:              "Issuer certificate",
	CAIssuerNotFound:                 "The issuer of this certificate is not in Vault.",
	CAIssuerLoadError:                "Failed to load the issuer certificate",
	AdminUsername:                    "Username",
	AdminSigningIn:                   "Signing in…",
	AdminInvalidateCache:             "Invalidate cache",
	AdminThresholdsTitle:             "Expiration thresholds",
	AdminSaving:                      "Saving…",
	HeaderSettings:                   "Display and refresh settings",
	ShortcutsLine:                    "/ focuses search · Ctrl/⌘ K opens commands",
	SavedViewsTooltip:                "Save and reuse filter combinations",
	OpensInNewTab:                    "(opens in a new tab)",
	AdminSessionExpired:              "Your session expired. Sign in again.",
	AdminErrThresholdRange:           "Enter a whole number of days, 0 or more.",
	AdminErrWebhookURL:               "Enter a full http(s) URL.",
	AdminErrVaultIDRequired:          "ID is required.",
	AdminErrVaultIDDuplicate:         "Another vault already uses this ID.",
	AdminErrVaultAddress:             "Enter a full http(s) address.",
	AdminErrVaultTokenRequired:       "A token is required for a new vault.",
	AdminFixErrors:                   "Fix {count} highlighted fields to save.",
	AdminThresholdOrder:              "Critical must be lower than warning.",
	AdminRoutedWebhookN:              "Routed webhook {n}",
	AdminVaultRemoved:                "Removed {name}.",
	AdminUndo:                        "Undo",
	AdminUnsavedChanges:              "Unsaved changes",
	AdminDiscard:                     "Discard",
	AdminVaultUnknown:                "Unknown",
	NavAdmin:                         "Admin",
	ToastRefreshing:                  "Refreshing…",
	ToastRefreshFailed:               "Refresh failed",
	SkipToContent:                    "Skip to main content",
	VaultsUnreachable:                "{count} vault(s) unreachable",
	VaultsUnreachableHint:            "Showing partial results.",
	TableNoMatch:                     "No certificates match the current filters.",
	TableEmpty:                       "No certificates found.",
	TableEmptyHint:                   "No PKI mount returned any certificates yet.",
	TableCaption:                     "Certificates",
	EmptyNoVaultsTitle:               "No vaults configured yet",
	EmptyNoVaultsHint:                "Add a HashiCorp Vault or OpenBao instance in the admin panel, then enable its PKI mount.",
	EmptyNoMountsTitle:               "No PKI mounts configured yet",
	EmptyNoMountsHint:                "Enable at least one PKI mount for a configured vault in the admin panel.",
	EmptyOpenAdmin:                   "Open admin panel",
	FooterMoreInfo:                   "More info",
	FooterLicense:                    "License",
	FooterLabel:                      "Site information",
	StatusConnecting:                 "connecting…",
	StatusNoVaults:                   "no vaults",
	StatusNoVaultsConfigured:         "No vaults configured.",
	PaginationRange:                  "{start}–{end} of {total}",
	PaginationResults:                "{count} results",
	PaginationPageSizeAll:            "All",
	AdminNavNotifications:            "Notifications",
	AdminWebhookURL:                  "Webhook URL",
	AdminWebhookURLHint:              "Receives an alert when a certificate crosses the warning or critical threshold. Leave blank to keep the stored URL.",
	AdminWebhookURLPlaceholder:       "New webhook URL",
	AdminWebhookStored:               "A URL is stored.",
	AdminWebhookWillBeRemoved:        "The stored URL will be removed when you save.",
	AdminRoutedWebhooks:              "Routed webhooks",
	AdminRoutedWebhooksHint:          "Extra endpoints, each with its own warning/critical filter. URLs stay masked like the main one; blank keeps the stored URL.",
	AdminRoutedWebhookURLPlaceholder: "https://hooks.example.com/...",
	AdminAddWebhook:                  "Add webhook",
	AdminRemoveWebhook:               "Remove",
	AdminWebhookService:              "Service",
	AdminWebhookServiceAuto:          "Detect from the URL",
	AdminWebhookServiceJSON:          "Generic JSON",
	AdminWebhookTest:                 "Send a test",
	AdminWebhookTesting:              "Sending…",
	AdminWebhookTestSent:             "Test message sent.",
	AdminWebhookTestRefused:          "The service refused the message (status {status}).",
	AdminWebhookTestNoAnswer:         "No answer from this URL.",
	AdminWebhookTestFailed:           "The test could not be run.",
	AdminErrLogin:                    "Login failed",
	AdminErrInvalidCredentials:       "Wrong username or password.",
	AdminErrTooManyAttempts:          "Too many attempts. Try again in a few minutes.",
	AdminErrLoadSettings:             "Failed to load settings",
	AdminErrSaveSettings:             "Failed to save settings",
	AdminErrAddVault:                 "Failed to add vault",
}

var frenchMessages = Messages{
	AppTitle:                       "VaultCertsViewer",
	AppSubtitle:                    "Surveillez les expirations de certificats Vault/OpenBao",
	SearchShortcutHint:             "Appuyez sur / pour cibler la recherche",
	ButtonToggleTheme:              "Changer de thème",
	ButtonClear:                    "Effacer",
	ButtonClose:                    "Fermer",
	ButtonCopyLink:                 "Copier le lien",
	ButtonDensity:                  "Densité des lignes",
	SavedViewsApply:                "Appliquer",
	SavedViewsButton:               "Vues",
	SavedViewsDelete:               "Supprimer la vue",
	SavedViewsEmpty:                "Aucune vue enregistrée. Enregistrez les filtres actuels pour les réutiliser.",
	SavedViewsEvicted:              "Limite de vues atteinte : la vue la plus ancienne a été supprimée.",
	SavedViewsNamePlaceholder:      "Nom de la vue",
	SavedViewsSave:                 "Enregistrer la vue actuelle",
	SavedViewsSaved:                "Vue enregistrée",
	SavedViewsTitle:                "Vues enregistrées",
	ButtonDetails:                  "Détails",
	ButtonDownloadPEM:              "Télécharger PEM",
	ButtonExport:                   "Exporter",
	ExportCSV:                      "Exporter CSV",
	ExportJSON:                     "Exporter JSON",
	ExportEmpty:                    "Rien à exporter",
	ExportSuccess:                  "{count} certificat(s) exporté(s)",
	CommandPaletteTitle:            "Palette de commandes",
	CommandPaletteHint:             "Accéder à un certificat ou lancer une commande",
	CommandPalettePlaceholder:      "Rechercher des certificats ou des commandes…",
	CommandPaletteEmpty:            "Aucun résultat.",
	CommandPaletteCertsGroup:       "Certificats",
	CommandPaletteFiltersGroup:     "Filtrer par statut",
	CommandPaletteActionsGroup:     "Actions",
	CommandPaletteOpenAdmin:        "Ouvrir le panneau d'administration",
	CommandPaletteSources:          "Sources de certificats",
	ButtonRefresh:                  "Rafraîchir",
	ButtonViewCA:                   "Voir l'autorité intermédiaire",
	CacheInvalidateFailed:          "Échec du vidage du cache",
	CacheInvalidated:               "Cache vidé et données actualisées",
	CertificateInformationTitle:    "Informations du certificat",
	ColumnCommonName:               "Nom commun",
	ColumnCreatedAt:                "Créé le",
	ColumnExpiresAt:                "Expire le",
	ColumnSAN:                      "SAN",
	ColumnStatus:                   "Statut",
	DashboardCertsLabel:            "certs",
	DashboardOverviewLabel:         "Vue d'ensemble du statut des certificats",
	DaysRemaining:                  "{{days}} jours restants",
	DaysRemainingShort:             "{{days}}j",
	DaysRemainingSingular:          "{{days}} jour restant",
	ExpiredDays:                    "Expiré il y a {{days}} jours",
	ExpiredDaysSingular:            "Expiré il y a {{days}} jour",
	ExpiringToday:                  "Expire aujourd'hui",
	ExpiryUnknown:                  "Inconnu",
	DeselectAll:                    "Tout désélectionner",
	DownloadPEMSuccess:             "Certificat PEM téléchargé avec succès",
	AdminDocsTitle:                 "Documentation admin",
	AdminDocsError:                 "Échec du chargement de la documentation",
	CertUnnamed:                    "Certificat sans nom",
	CertTypeFilterAll:              "Tous les types",
	CertTypeFilterBoth:             "Machine + utilisateur",
	CertTypeFilterMachine:          "Machine",
	CertTypeFilterUnknown:          "Type inconnu",
	CertTypeFilterUser:             "Utilisateur",
	FooterVaultSummary:             "Vaults : {{up}}/{{total}} OK",
	LabelFingerprintSHA1:           "Empreinte SHA-1",
	LabelFingerprintSHA256:         "Empreinte SHA-256",
	LabelIssuer:                    "Émetteur",
	LabelKeyAlgorithm:              "Algorithme de clé",
	LabelLanguage:                  "Langue",
	LabelLoading:                   "Chargement...",
	CaChainLabel:                   "Chaîne de certificats",
	LabelCertificate:               "Certificat",
	LabelCertificateType:           "Type de certificat",
	LabelPEM:                       "Certificat PEM",
	LabelRootCA:                    "Autorité racine",
	LabelIntermediateCA:            "Autorité intermédiaire",
	LabelSerialNumber:              "Numéro de série",
	LabelSubject:                   "Sujet",
	LabelUsage:                     "Utilisation",
	LabelVault:                     "Vault",
	LabelPKI:                       "PKI",
	LoadDetailsNetworkError:        "Erreur réseau lors du chargement des détails du certificat. Veuillez réessayer.",
	LoadNetworkError:               "Erreur réseau lors du chargement des certificats. Veuillez réessayer.",
	StatusLoadFailed:               "Échec du chargement de l'état",
	ConfigLoadFailed:               "Échec du chargement de la configuration",
	LoadSuccess:                    "Certificats chargés avec succès",
	ModalVaultStatusTitle:          "Statut Vaults",
	MountSearchPlaceholder:         "Rechercher des vaults ou moteurs PKI...",
	MountSelectorTitle:             "Sources des certificats",
	MountSelectorTooltip:           "Choisir les sources de certificats à afficher",
	MountStatsSelected:             "Sélectionnés",
	MountStatsVaults:               "Vaults",
	NotificationCritical:           "{{count}} certificat(s) expirant dans {{threshold}} jours ou moins !",
	NotificationWarning:            "{{count}} certificat(s) expirant dans {{threshold}} jours ou moins",
	PaginationInfo:                 "Page {{current}} sur {{total}}",
	PaginationFirst:                "Première page",
	PaginationJumpLabel:            "Page",
	PaginationLast:                 "Dernière page",
	PaginationNext:                 "Suivant",
	PaginationPageOf:               "sur {total}",
	PaginationPageSizeLabel:        "Résultats par page",
	AutoRefreshLabel:               "Actualisation auto",
	AutoRefreshOff:                 "Désactivé",
	LastUpdatedLabel:               "Mis à jour {time}",
	PaginationPrev:                 "Précédent",
	SearchLabel:                    "Rechercher des certificats",
	TechnicalDetails:               "Détails techniques",
	ButtonBackToCertificate:        "Retour au certificat",
	ButtonRetry:                    "Réessayer",
	TableLoadFailed:                "Impossible de charger les certificats.",
	LabelSource:                    "Source",
	SortLabel:                      "Trier",
	SortDirectionToggle:            "Inverser le sens du tri",
	SortByColumn:                   "Trier par {column}",
	DashboardResultCount:           "{count} certificats",
	ExpiryTimelineLabel:            "Expirations à venir",
	TimelineWithinDays:             msgWithinDaysFR,
	TimelineRangeDays:              "{from}–{to} jours",
	TimelineBeyondDays:             "> {days} jours",
	SearchPlaceholder:              "Rechercher par numéro de série, nom commun (CN) ou SAN",
	SelectAll:                      "Tout sélectionner",
	FilterChipSearch:               "Recherche",
	FilterChipStatus:               "Statut",
	FilterChipCertType:             "Type",
	FilterChipSources:              "Sources",
	FilterChipExpiry:               "Expiration",
	FilterChipReset:                "Réinitialiser les filtres",
	FilterIssuer:                   "Émetteur",
	FilterKeyAlgorithm:             "Algorithme de clé",
	FilterKeySize:                  "Taille de clé",
	FilterAll:                      "Tous",
	FilterKeySizeBits:              "{size} bits",
	SourcesButtonAll:               "Sources : {total}/{total}",
	SourcesButtonPartial:           "Sources : {selected}/{total}",
	StatusLabelExpired:             "Expiré",
	StatusLabelRevoked:             "Révoqué",
	StatusLabelValid:               "Valide",
	VaultConnectionLost:            "Connexion à Vault perdue",
	VaultConnectionRestored:        "Connexion à Vault rétablie",
	AdminTitle:                     msgAdminTitle,
	AdminBackToVCV:                 "Retour à VCV",
	AdminSettingsSaved:             "Paramètres enregistrés",
	AdminLogoutFailed:              "Échec de la déconnexion",
	AdminLogout:                    "Déconnexion",
	AdminLogin:                     "Connexion",
	AdminPassword:                  "Mot de passe",
	AdminCriticalThreshold:         "Seuil critique (jours)",
	AdminWarningThreshold:          "Seuil d'avertissement (jours)",
	AdminCORSOrigins:               "Origines autorisées",
	AdminVaults:                    "Vaults",
	AdminVaultsHint:                "Instances Vault et OpenBao dont les certificats sont lus.",
	AdminAddVault:                  "Ajouter un vault",
	AdminSaveSettings:              "Enregistrer",
	AdminRestartNote:               "Les modifications sont enregistrées dans le fichier de paramètres. Un redémarrage du serveur peut être nécessaire pour que tous les changements prennent effet.",
	AdminRestartRequired:           "Redémarrez vcv pour appliquer ces modifications",
	AdminVaultID:                   "ID",
	AdminVaultDisplayName:          "Nom d'affichage",
	AdminVaultAddress:              "Adresse",
	AdminVaultPKIMounts:            "Montages PKI",
	AdminVaultToken:                "Jeton",
	AdminVaultTokenReveal:          "Révéler",
	AdminVaultTokenHide:            "Masquer",
	AdminVaultTLSCABase64:          "Certificat CA TLS (base64)",
	AdminVaultTLSCAFile:            "Certificat CA TLS (chemin du fichier)",
	AdminVaultTLSCAPath:            "Chemin CA TLS (répertoire)",
	AdminVaultTLSServerName:        "Nom du serveur TLS (SNI)",
	AdminVaultTLSInsecure:          "Ignorer la vérification TLS",
	AdminVaultNew:                  "Nouveau vault",
	AdminVaultTLSInsecureWarn:      "Le certificat du vault n'est pas vérifié. À réserver au développement.",
	AdminVaultEnabled:              "Activé",
	AdminVaultConnected:            "Connecté",
	AdminVaultDisconnected:         "Déconnecté",
	AdminVaultDisabled:             "Désactivé",
	AdminVaultRemove:               "Supprimer",
	AdminVaultTLSTip:               "Fournissez la CA en base64, ou via un chemin de fichier ou de répertoire. Le base64 est prioritaire. Pour encoder un bundle PEM : base64 < ca.pem | tr -d '\\n'",
	AdminLoginHint:                 "Utilisez le mot de passe haché en bcrypt configuré dans settings.json.",
	AdminVaultsEmpty:               "Aucune instance Vault configurée. Cliquez sur « Ajouter un vault » pour commencer.",
	AdminCORSOriginsHint:           "Sites autorisés à appeler l'API depuis un navigateur, séparés par des virgules.",
	AdminVaultTokenHint:            "Laissez vide pour conserver le jeton enregistré.",
	AdminVaultTokenAddrChange:      "Saisissez à nouveau le jeton si vous modifiez l'adresse ou les paramètres TLS.",
	AdminThresholdsHint:            "Les certificats expirant dans ces seuils sont signalés dans le tableau de bord.",
	AdminMetrics:                   "Métriques",
	AdminMetricsHint:               "Configurer le comportement de collecte des métriques Prometheus.",
	AdminMetricsPerCertificate:     "Métriques par certificat",
	AdminMetricsEnhanced:           "Métriques améliorées",
	AdminNavThresholds:             "Seuils",
	AdminNavMetrics:                "Métriques",
	AdminNavCors:                   "CORS",
	AdminNavVaults:                 "Vaults",
	AdminMetricsPerCertificateDesc: "Haute cardinalité. Activer uniquement si Prometheus est configuré pour cela.",
	AdminMetricsEnhancedDesc:       "Ajoute des jauges et histogrammes regroupant les certificats par délai d'expiration.",
	AdminVaultCollapse:             "Réduire",
	AdminVaultExpand:               "Développer",
	AdminVaultPKIMountsHint:        "Séparés par des virgules. Le premier montage est utilisé par défaut.",
	AdminVaultTLSOptions:           "Options TLS",
	CopyFailed:                     "Échec de la copie: presse-papiers indisponible",

	StatusLabelCritical:              "Critique",
	StatusLabelWarning:               "Avertissement",
	StatusDescValid:                  "Tout va bien",
	StatusDescWarning:                msgWithinDaysFR,
	StatusDescCritical:               msgWithinDaysFR,
	StatusDescExpired:                "Date dépassée",
	StatusDescRevoked:                "Révoqué par l'autorité",
	LabelValidity:                    "Validité",
	LabelCopy:                        "Copier",
	LabelCopied:                      "Copié !",
	LabelCopyCommonName:              "Copier le nom commun",
	LabelCopySerial:                  "Copier le numéro de série",
	LabelCopyPEM:                     "Copier le PEM",
	ButtonDone:                       "Terminé",
	MountNoMatch:                     "Aucun montage correspondant.",
	CAIssuerCertificate:              "Certificat émetteur",
	CAIssuerNotFound:                 "L'émetteur de ce certificat n'est pas dans Vault.",
	CAIssuerLoadError:                "Échec du chargement du certificat émetteur",
	AdminUsername:                    "Identifiant",
	AdminSigningIn:                   "Connexion…",
	AdminInvalidateCache:             "Vider le cache",
	AdminThresholdsTitle:             "Seuils d'expiration",
	AdminSaving:                      "Enregistrement…",
	HeaderSettings:                   "Affichage et actualisation",
	ShortcutsLine:                    "/ active la recherche · Ctrl/⌘ K ouvre les commandes",
	SavedViewsTooltip:                "Enregistrer et réutiliser des combinaisons de filtres",
	OpensInNewTab:                    "(s'ouvre dans un nouvel onglet)",
	AdminSessionExpired:              "Votre session a expiré. Reconnectez-vous.",
	AdminErrThresholdRange:           "Saisissez un nombre entier de jours, 0 ou plus.",
	AdminErrWebhookURL:               "Saisissez une URL http(s) complète.",
	AdminErrVaultIDRequired:          "L'identifiant est requis.",
	AdminErrVaultIDDuplicate:         "Un autre coffre utilise déjà cet identifiant.",
	AdminErrVaultAddress:             "Saisissez une adresse http(s) complète.",
	AdminErrVaultTokenRequired:       "Un jeton est requis pour un nouveau coffre.",
	AdminFixErrors:                   "Corrigez {count} champs signalés pour enregistrer.",
	AdminThresholdOrder:              "Le seuil critique doit être inférieur au seuil d'avertissement.",
	AdminRoutedWebhookN:              "Webhook routé {n}",
	AdminVaultRemoved:                "{name} supprimé.",
	AdminUndo:                        "Annuler",
	AdminUnsavedChanges:              "Modifications non enregistrées",
	AdminDiscard:                     "Abandonner",
	AdminVaultUnknown:                "Inconnu",
	NavAdmin:                         "Administration",
	ToastRefreshing:                  "Actualisation…",
	ToastRefreshFailed:               "Échec de l'actualisation",
	SkipToContent:                    "Aller au contenu principal",
	VaultsUnreachable:                "{count} vault(s) injoignable(s)",
	VaultsUnreachableHint:            "Résultats partiels affichés.",
	TableNoMatch:                     "Aucun certificat ne correspond aux filtres actuels.",
	TableEmpty:                       "Aucun certificat trouvé.",
	TableEmptyHint:                   "Aucun montage PKI n'a encore renvoyé de certificat.",
	TableCaption:                     "Certificats",
	EmptyNoVaultsTitle:               "Aucun coffre configuré",
	EmptyNoVaultsHint:                "Ajoutez une instance Vault ou OpenBao dans le panneau d'administration, puis activez son montage PKI.",
	EmptyNoMountsTitle:               "Aucun montage PKI configuré",
	EmptyNoMountsHint:                "Activez au moins un montage PKI pour un coffre configuré dans le panneau d'administration.",
	EmptyOpenAdmin:                   "Ouvrir l'administration",
	FooterMoreInfo:                   "En savoir plus",
	FooterLicense:                    "Licence",
	FooterLabel:                      "Informations sur le site",
	StatusConnecting:                 "connexion…",
	StatusNoVaults:                   "aucun vault",
	StatusNoVaultsConfigured:         "Aucun vault configuré.",
	PaginationRange:                  "{start}–{end} sur {total}",
	PaginationResults:                "{count} résultats",
	PaginationPageSizeAll:            "Tous",
	AdminNavNotifications:            "Notifications",
	AdminWebhookURL:                  "URL du webhook",
	AdminWebhookURLHint:              "Reçoit une alerte lorsqu'un certificat franchit le seuil d'avertissement ou critique. Laissez vide pour conserver l'URL enregistrée.",
	AdminWebhookURLPlaceholder:       "Nouvelle URL de webhook",
	AdminWebhookStored:               "Une URL est enregistrée.",
	AdminWebhookWillBeRemoved:        "L'URL enregistrée sera supprimée à l'enregistrement.",
	AdminRoutedWebhooks:              "Webhooks routés",
	AdminRoutedWebhooksHint:          "Points de terminaison supplémentaires, chacun avec son propre filtre d'avertissement/critique. Les URL restent masquées comme la principale ; vide conserve l'URL enregistrée.",
	AdminRoutedWebhookURLPlaceholder: "https://hooks.example.com/...",
	AdminAddWebhook:                  "Ajouter un webhook",
	AdminRemoveWebhook:               "Supprimer",
	AdminWebhookService:              "Service",
	AdminWebhookServiceAuto:          "Détecter depuis l'URL",
	AdminWebhookServiceJSON:          "JSON générique",
	AdminWebhookTest:                 "Tester",
	AdminWebhookTesting:              "Envoi…",
	AdminWebhookTestSent:             "Message de test envoyé.",
	AdminWebhookTestRefused:          "Le service a refusé le message (statut {status}).",
	AdminWebhookTestNoAnswer:         "Aucune réponse de cette URL.",
	AdminWebhookTestFailed:           "Le test n'a pas pu être lancé.",
	AdminErrLogin:                    "Échec de la connexion",
	AdminErrInvalidCredentials:       "Nom d'utilisateur ou mot de passe incorrect.",
	AdminErrTooManyAttempts:          "Trop de tentatives. Réessayez dans quelques minutes.",
	AdminErrLoadSettings:             "Échec du chargement des paramètres",
	AdminErrSaveSettings:             "Échec de l'enregistrement des paramètres",
	AdminErrAddVault:                 "Échec de l'ajout du coffre",
}

var spanishMessages = Messages{
	AppTitle:                       "VaultCertsViewer",
	AppSubtitle:                    msgAppSubtitle,
	SearchShortcutHint:             msgSearchShortcutHint,
	ButtonToggleTheme:              "Cambiar tema",
	ButtonClear:                    "Borrar",
	ButtonClose:                    "Cerrar",
	ButtonCopyLink:                 "Copiar enlace",
	ButtonDensity:                  "Densidad de filas",
	SavedViewsApply:                "Aplicar",
	SavedViewsButton:               "Vistas",
	SavedViewsDelete:               "Eliminar vista",
	SavedViewsEmpty:                "Aún no hay vistas guardadas. Guarda los filtros actuales para reutilizarlos.",
	SavedViewsEvicted:              "Límite de vistas guardadas alcanzado: se eliminó la vista más antigua.",
	SavedViewsNamePlaceholder:      "Nombre de la vista",
	SavedViewsSave:                 "Guardar vista actual",
	SavedViewsSaved:                "Vista guardada",
	SavedViewsTitle:                "Vistas guardadas",
	ButtonDetails:                  "Detalles",
	ButtonDownloadPEM:              "Descargar PEM",
	ButtonExport:                   "Exportar",
	ExportCSV:                      "Exportar CSV",
	ExportJSON:                     "Exportar JSON",
	ExportEmpty:                    "Nada que exportar",
	ExportSuccess:                  "{count} certificado(s) exportado(s)",
	CommandPaletteTitle:            "Paleta de comandos",
	CommandPaletteHint:             "Ir a un certificado o ejecutar un comando",
	CommandPalettePlaceholder:      "Buscar certificados o comandos…",
	CommandPaletteEmpty:            "No se encontraron resultados.",
	CommandPaletteCertsGroup:       "Certificados",
	CommandPaletteFiltersGroup:     "Filtrar por estado",
	CommandPaletteActionsGroup:     "Acciones",
	CommandPaletteOpenAdmin:        "Abrir el panel de administración",
	CommandPaletteSources:          "Orígenes de certificados",
	ButtonRefresh:                  "Actualizar",
	ButtonViewCA:                   "Ver CA intermedia",
	CacheInvalidateFailed:          "Error al borrar el caché",
	CacheInvalidated:               "Caché borrado y datos actualizados",
	CertificateInformationTitle:    "Información del certificado",
	ColumnCommonName:               "Nombre común",
	ColumnCreatedAt:                "Creado el",
	ColumnExpiresAt:                "Caduca el",
	ColumnSAN:                      "SAN",
	ColumnStatus:                   "Estado",
	DashboardCertsLabel:            "certs",
	DashboardOverviewLabel:         "Resumen del estado de los certificados",
	DaysRemaining:                  "{{days}} días restantes",
	DaysRemainingShort:             "{{days}}d",
	DaysRemainingSingular:          "{{days}} día restante",
	ExpiredDays:                    "Vencido hace {{days}} días",
	ExpiredDaysSingular:            "Vencido hace {{days}} día",
	ExpiringToday:                  "Vence hoy",
	ExpiryUnknown:                  "Desconocido",
	DeselectAll:                    "Deseleccionar todo",
	DownloadPEMSuccess:             "Certificado PEM descargado exitosamente",
	AdminDocsTitle:                 "Documentación admin",
	AdminDocsError:                 "Error al cargar la documentación",
	CertUnnamed:                    "Certificado sin nombre",
	CertTypeFilterAll:              "Todos los tipos",
	CertTypeFilterBoth:             "Máquina + usuario",
	CertTypeFilterMachine:          "Máquina",
	CertTypeFilterUnknown:          "Tipo desconocido",
	CertTypeFilterUser:             "Usuario",
	FooterVaultSummary:             msgVaultsOK,
	LabelFingerprintSHA1:           "Huella SHA-1",
	LabelFingerprintSHA256:         "Huella SHA-256",
	LabelIssuer:                    "Emisor",
	LabelKeyAlgorithm:              "Algoritmo de clave",
	LabelLanguage:                  "Idioma",
	LabelLoading:                   "Cargando...",
	CaChainLabel:                   "Cadena de certificados",
	LabelCertificate:               "Certificado",
	LabelCertificateType:           "Tipo de certificado",
	LabelPEM:                       "Certificado PEM",
	LabelRootCA:                    "CA raíz",
	LabelIntermediateCA:            "CA intermedia",
	LabelSerialNumber:              "Número de serie",
	LabelSubject:                   "Sujeto",
	LabelUsage:                     "Uso",
	LabelVault:                     "Vault",
	LabelPKI:                       "PKI",
	LoadDetailsNetworkError:        "Error de red al cargar los detalles del certificado. Por favor intente nuevamente.",
	LoadNetworkError:               "Error de red al cargar los certificados. Por favor intente nuevamente.",
	StatusLoadFailed:               "No se pudo cargar el estado",
	ConfigLoadFailed:               "No se pudo cargar la configuración",
	LoadSuccess:                    "Certificados cargados exitosamente",
	ModalVaultStatusTitle:          "Estado Vault",
	MountSearchPlaceholder:         "Buscar vaults o motores PKI...",
	MountSelectorTitle:             "Fuentes de certificados",
	MountSelectorTooltip:           "Seleccionar las fuentes de certificados a mostrar",
	MountStatsSelected:             "Seleccionados",
	MountStatsVaults:               "Vaults",
	NotificationCritical:           "{{count}} certificado(s) caducando en {{threshold}} días o menos!",
	NotificationWarning:            "{{count}} certificado(s) caducando en {{threshold}} días o menos",
	PaginationInfo:                 "Página {{current}} de {{total}}",
	PaginationFirst:                "Primera página",
	PaginationJumpLabel:            "Página",
	PaginationLast:                 "Última página",
	PaginationNext:                 "Siguiente",
	PaginationPageOf:               "de {total}",
	PaginationPageSizeLabel:        "Resultados por página",
	AutoRefreshLabel:               "Actualización automática",
	AutoRefreshOff:                 "Desactivado",
	LastUpdatedLabel:               "Actualizado {time}",
	PaginationPrev:                 "Anterior",
	SearchLabel:                    "Buscar certificados",
	TechnicalDetails:               "Detalles técnicos",
	ButtonBackToCertificate:        "Volver al certificado",
	ButtonRetry:                    "Reintentar",
	TableLoadFailed:                "No se pudieron cargar los certificados.",
	LabelSource:                    "Origen",
	SortLabel:                      "Ordenar",
	SortDirectionToggle:            "Invertir el sentido de orden",
	SortByColumn:                   "Ordenar por {column}",
	DashboardResultCount:           "{count} certificados",
	ExpiryTimelineLabel:            "Próximos vencimientos",
	TimelineWithinDays:             msgWithinDaysES,
	TimelineRangeDays:              "{from}–{to} días",
	TimelineBeyondDays:             "> {days} días",
	SearchPlaceholder:              "Buscar por Número de Serie, Nombre Común (CN) o SAN",
	SelectAll:                      "Seleccionar todo",
	FilterChipSearch:               "Search",
	FilterChipStatus:               "Status",
	FilterChipCertType:             "Type",
	FilterChipSources:              "Sources",
	FilterChipExpiry:               "Caducidad",
	FilterChipReset:                msgResetFilters,
	FilterIssuer:                   "Emisor",
	FilterKeyAlgorithm:             "Algoritmo de clave",
	FilterKeySize:                  "Tamaño de clave",
	FilterAll:                      "Todos",
	FilterKeySizeBits:              "{size} bits",
	SourcesButtonAll:               msgSourcesAll,
	SourcesButtonPartial:           msgSourcesPartial,
	StatusLabelExpired:             "Caducado",
	StatusLabelRevoked:             "Revocado",
	StatusLabelValid:               "Válido",
	VaultConnectionLost:            "Conexión a Vault perdida",
	VaultConnectionRestored:        "Conexión a Vault restablecida",
	AdminTitle:                     msgAdminTitle,
	AdminBackToVCV:                 "Volver a VCV",
	AdminSettingsSaved:             "Configuración guardada",
	AdminLogoutFailed:              "Error al cerrar sesión",
	AdminLogout:                    "Cerrar sesión",
	AdminLogin:                     "Iniciar sesión",
	AdminPassword:                  "Contraseña",
	AdminCriticalThreshold:         "Umbral crítico (días)",
	AdminWarningThreshold:          "Umbral de advertencia (días)",
	AdminCORSOrigins:               "Orígenes permitidos",
	AdminVaults:                    "Vaults",
	AdminVaultsHint:                "Instancias de Vault y OpenBao de las que se leen los certificados.",
	AdminAddVault:                  "Agregar vault",
	AdminSaveSettings:              "Guardar",
	AdminRestartNote:               "Los cambios se guardan en el archivo de configuración. Es posible que se requiera reiniciar el servidor para que todos los cambios surtan efecto.",
	AdminRestartRequired:           "Reinicia vcv para aplicar estos cambios",
	AdminVaultConnected:            "Conectado",
	AdminVaultDisconnected:         "Desconectado",
	AdminVaultDisabled:             "Deshabilitado",
	AdminVaultID:                   "ID",
	AdminVaultDisplayName:          "Nombre para mostrar",
	AdminVaultAddress:              "Dirección",
	AdminVaultPKIMounts:            "Montajes PKI",
	AdminVaultToken:                "Token",
	AdminVaultTokenReveal:          "Revelar",
	AdminVaultTokenHide:            "Ocultar",
	AdminVaultTLSCABase64:          "Certificado CA TLS (base64)",
	AdminVaultTLSCAFile:            "Certificado CA TLS (ruta del archivo)",
	AdminVaultTLSCAPath:            "Ruta CA TLS (directorio)",
	AdminVaultTLSServerName:        "Nombre del servidor TLS (SNI)",
	AdminVaultTLSInsecure:          "Omitir la verificación TLS",
	AdminVaultNew:                  "Nuevo vault",
	AdminVaultTLSInsecureWarn:      "No se comprueba el certificado del vault. Úselo solo en desarrollo.",
	AdminVaultEnabled:              "Habilitado",
	AdminVaultRemove:               "Eliminar",
	AdminVaultTLSTip:               "Proporcione la CA en base64 o mediante una ruta de archivo o directorio. El base64 tiene prioridad. Para codificar un paquete PEM: base64 < ca.pem | tr -d '\\n'",
	AdminLoginHint:                 "Use la contraseña hasheada con bcrypt configurada en settings.json.",
	AdminVaultsEmpty:               "No hay instancias de Vault configuradas. Haga clic en \"Agregar vault\" para comenzar.",
	AdminCORSOriginsHint:           "Sitios que pueden llamar a la API desde un navegador, separados por comas.",
	AdminVaultTokenHint:            "Déjelo en blanco para conservar el token guardado.",
	AdminVaultTokenAddrChange:      "Introduzca el token de nuevo si cambia la dirección o la configuración TLS.",
	AdminThresholdsHint:            "Los certificados que expiran dentro de estos umbrales se señalan en el panel.",
	AdminMetrics:                   "Métricas",
	AdminMetricsHint:               "Configurar el comportamiento de recolección de métricas de Prometheus.",
	AdminMetricsPerCertificate:     "Métricas por certificado",
	AdminMetricsEnhanced:           "Métricas mejoradas",
	AdminNavThresholds:             "Umbrales",
	AdminNavMetrics:                "Métricas",
	AdminNavCors:                   "CORS",
	AdminNavVaults:                 "Vaults",
	AdminMetricsPerCertificateDesc: "Alta cardinalidad. Habilítelo solo si Prometheus está configurado para ello.",
	AdminMetricsEnhancedDesc:       "Añade medidores e histogramas que agrupan los certificados por tiempo hasta la expiración.",
	AdminVaultCollapse:             "Contraer",
	AdminVaultExpand:               "Expandir",
	AdminVaultPKIMountsHint:        "Separados por comas. El primer mount es el predeterminado.",
	AdminVaultTLSOptions:           "Opciones TLS",
	CopyFailed:                     "Error al copiar: portapapeles no disponible",

	StatusLabelCritical:              "Crítico",
	StatusLabelWarning:               "Advertencia",
	StatusDescValid:                  "Todo correcto",
	StatusDescWarning:                msgWithinDaysES,
	StatusDescCritical:               msgWithinDaysES,
	StatusDescExpired:                "Fecha vencida",
	StatusDescRevoked:                "Revocado por la autoridad",
	LabelValidity:                    "Validez",
	LabelCopy:                        "Copiar",
	LabelCopied:                      "¡Copiado!",
	LabelCopyCommonName:              "Copiar nombre común",
	LabelCopySerial:                  "Copiar número de serie",
	LabelCopyPEM:                     "Copiar PEM",
	ButtonDone:                       "Hecho",
	MountNoMatch:                     "Ningún montaje coincide.",
	CAIssuerCertificate:              "Certificado emisor",
	CAIssuerNotFound:                 "El emisor de este certificado no está en Vault.",
	CAIssuerLoadError:                "Error al cargar el certificado emisor",
	AdminUsername:                    "Usuario",
	AdminSigningIn:                   "Iniciando sesión…",
	AdminInvalidateCache:             "Vaciar caché",
	AdminThresholdsTitle:             "Umbrales de expiración",
	AdminSaving:                      "Guardando…",
	HeaderSettings:                   "Pantalla y actualización",
	ShortcutsLine:                    "/ enfoca la búsqueda · Ctrl/⌘ K abre los comandos",
	SavedViewsTooltip:                "Guardar y reutilizar combinaciones de filtros",
	OpensInNewTab:                    "(se abre en una pestaña nueva)",
	AdminSessionExpired:              "Tu sesión expiró. Inicia sesión de nuevo.",
	AdminErrThresholdRange:           "Introduce un número entero de días, 0 o más.",
	AdminErrWebhookURL:               "Introduce una URL http(s) completa.",
	AdminErrVaultIDRequired:          "El ID es obligatorio.",
	AdminErrVaultIDDuplicate:         "Otro vault ya usa este ID.",
	AdminErrVaultAddress:             "Introduce una dirección http(s) completa.",
	AdminErrVaultTokenRequired:       "Un vault nuevo requiere un token.",
	AdminFixErrors:                   "Corrige {count} campos marcados para guardar.",
	AdminThresholdOrder:              "El umbral crítico debe ser menor que el de advertencia.",
	AdminRoutedWebhookN:              "Webhook enrutado {n}",
	AdminVaultRemoved:                "{name} eliminado.",
	AdminUndo:                        "Deshacer",
	AdminUnsavedChanges:              "Cambios sin guardar",
	AdminDiscard:                     "Descartar",
	AdminVaultUnknown:                "Desconocido",
	NavAdmin:                         "Administración",
	ToastRefreshing:                  "Actualizando…",
	ToastRefreshFailed:               "Error al actualizar",
	SkipToContent:                    "Ir al contenido principal",
	VaultsUnreachable:                "{count} vault(s) inaccesible(s)",
	VaultsUnreachableHint:            "Mostrando resultados parciales.",
	TableNoMatch:                     "Ningún certificado coincide con los filtros actuales.",
	TableEmpty:                       "No se encontraron certificados.",
	TableEmptyHint:                   "Ningún montaje PKI ha devuelto certificados todavía.",
	TableCaption:                     "Certificados",
	EmptyNoVaultsTitle:               "Ningún vault configurado",
	EmptyNoVaultsHint:                "Añade una instancia de Vault u OpenBao en el panel de administración y activa su montaje PKI.",
	EmptyNoMountsTitle:               "Ningún montaje PKI configurado",
	EmptyNoMountsHint:                "Activa al menos un montaje PKI para un vault configurado en el panel de administración.",
	EmptyOpenAdmin:                   "Abrir el panel de administración",
	FooterMoreInfo:                   "Más información",
	FooterLicense:                    "Licencia",
	FooterLabel:                      "Información del sitio",
	StatusConnecting:                 "conectando…",
	StatusNoVaults:                   "sin vaults",
	StatusNoVaultsConfigured:         "Ningún vault configurado.",
	PaginationRange:                  "{start}–{end} de {total}",
	PaginationResults:                "{count} resultados",
	PaginationPageSizeAll:            "Todos",
	AdminNavNotifications:            "Notificaciones",
	AdminWebhookURL:                  "URL del webhook",
	AdminWebhookURLHint:              "Recibe una alerta cuando un certificado cruza el umbral de advertencia o crítico. Déjelo en blanco para conservar la URL guardada.",
	AdminWebhookURLPlaceholder:       "Nueva URL de webhook",
	AdminWebhookStored:               "Hay una URL guardada.",
	AdminWebhookWillBeRemoved:        "La URL guardada se eliminará al guardar.",
	AdminRoutedWebhooks:              "Webhooks enrutados",
	AdminRoutedWebhooksHint:          "Endpoints adicionales, cada uno con su propio filtro de advertencia/crítico. Las URL permanecen enmascaradas como la principal; en blanco conserva la URL almacenada.",
	AdminRoutedWebhookURLPlaceholder: "https://hooks.example.com/...",
	AdminAddWebhook:                  "Añadir webhook",
	AdminRemoveWebhook:               "Eliminar",
	AdminWebhookService:              "Servicio",
	AdminWebhookServiceAuto:          "Detectar por la URL",
	AdminWebhookServiceJSON:          "JSON genérico",
	AdminWebhookTest:                 "Probar",
	AdminWebhookTesting:              "Enviando…",
	AdminWebhookTestSent:             "Mensaje de prueba enviado.",
	AdminWebhookTestRefused:          "El servicio rechazó el mensaje (estado {status}).",
	AdminWebhookTestNoAnswer:         "Esta URL no responde.",
	AdminWebhookTestFailed:           "No se pudo ejecutar la prueba.",
	AdminErrLogin:                    "Error al iniciar sesión",
	AdminErrInvalidCredentials:       "Usuario o contraseña incorrectos.",
	AdminErrTooManyAttempts:          "Demasiados intentos. Vuelva a intentarlo en unos minutos.",
	AdminErrLoadSettings:             "Error al cargar la configuración",
	AdminErrSaveSettings:             "Error al guardar la configuración",
	AdminErrAddVault:                 "Error al añadir el vault",
}

var germanMessages = Messages{
	AppTitle:                       "VaultCertsViewer",
	AppSubtitle:                    msgAppSubtitle,
	SearchShortcutHint:             msgSearchShortcutHint,
	ButtonToggleTheme:              "Design umschalten",
	ButtonClear:                    "Löschen",
	ButtonClose:                    "Schließen",
	ButtonCopyLink:                 "Link kopieren",
	ButtonDensity:                  "Zeilendichte",
	SavedViewsApply:                "Anwenden",
	SavedViewsButton:               "Ansichten",
	SavedViewsDelete:               "Ansicht löschen",
	SavedViewsEmpty:                "Noch keine Ansichten gespeichert. Speichere die aktuellen Filter zur Wiederverwendung.",
	SavedViewsEvicted:              "Limite gespeicherter Ansichten erreicht: Die älteste Ansicht wurde entfernt.",
	SavedViewsNamePlaceholder:      "Name der Ansicht",
	SavedViewsSave:                 "Aktuelle Ansicht speichern",
	SavedViewsSaved:                "Ansicht gespeichert",
	SavedViewsTitle:                "Gespeicherte Ansichten",
	ButtonDetails:                  "Details",
	ButtonDownloadPEM:              "PEM herunterladen",
	ButtonExport:                   "Exportieren",
	ExportCSV:                      "CSV exportieren",
	ExportJSON:                     "JSON exportieren",
	ExportEmpty:                    "Nichts zu exportieren",
	ExportSuccess:                  "{count} Zertifikat(e) exportiert",
	CommandPaletteTitle:            "Befehlspalette",
	CommandPaletteHint:             "Zu einem Zertifikat springen oder einen Befehl ausführen",
	CommandPalettePlaceholder:      "Zertifikate oder Befehle suchen…",
	CommandPaletteEmpty:            "Keine Ergebnisse gefunden.",
	CommandPaletteCertsGroup:       "Zertifikate",
	CommandPaletteFiltersGroup:     "Nach Status filtern",
	CommandPaletteActionsGroup:     "Aktionen",
	CommandPaletteOpenAdmin:        "Admin-Bereich öffnen",
	CommandPaletteSources:          "Zertifikatsquellen",
	ButtonRefresh:                  "Aktualisieren",
	ButtonViewCA:                   "Zwischen-CA anzeigen",
	CacheInvalidateFailed:          "Cache konnte nicht geleert werden",
	CacheInvalidated:               "Cache geleert und Daten aktualisiert",
	CertificateInformationTitle:    "Zertifikatsinformationen",
	ColumnCommonName:               "Allgemeiner Name",
	ColumnCreatedAt:                "Erstellt am",
	ColumnExpiresAt:                "Gültig bis",
	ColumnSAN:                      "SAN",
	ColumnStatus:                   "Status",
	DashboardCertsLabel:            "Zert.",
	DashboardOverviewLabel:         "Übersicht über den Zertifikatsstatus",
	DaysRemaining:                  "{{days}} verbleibende Tage",
	DaysRemainingShort:             "{{days}}T",
	DaysRemainingSingular:          "{{days}} verbleibender Tag",
	ExpiredDays:                    "Vor {{days}} Tagen abgelaufen",
	ExpiredDaysSingular:            "Vor {{days}} Tag abgelaufen",
	ExpiringToday:                  "Läuft heute ab",
	ExpiryUnknown:                  "Unbekannt",
	DeselectAll:                    "Alle abwählen",
	DownloadPEMSuccess:             "Zertifikat-PEM erfolgreich heruntergeladen",
	AdminDocsTitle:                 "Admin-dokumentation",
	AdminDocsError:                 "Dokumentation konnte nicht geladen werden",
	CertUnnamed:                    "Unbenanntes Zertifikat",
	CertTypeFilterAll:              "Alle Typen",
	CertTypeFilterBoth:             "Maschine + Benutzer",
	CertTypeFilterMachine:          "Maschine",
	CertTypeFilterUnknown:          "Unbekannter Typ",
	CertTypeFilterUser:             "Benutzer",
	FooterVaultSummary:             msgVaultsOK,
	LabelFingerprintSHA1:           "SHA-1-Fingerabdruck",
	LabelFingerprintSHA256:         "SHA-256-Fingerabdruck",
	LabelIssuer:                    "Aussteller",
	LabelKeyAlgorithm:              "Schlüsselalgorithmus",
	LabelLanguage:                  "Sprache",
	LabelLoading:                   "Wird geladen...",
	CaChainLabel:                   "Zertifikatskette",
	LabelCertificate:               "Zertifikat",
	LabelCertificateType:           "Zertifikatstyp",
	LabelPEM:                       "PEM-Zertifikat",
	LabelRootCA:                    "Stamm-CA",
	LabelIntermediateCA:            "Zwischen-CA",
	LabelSerialNumber:              "Seriennummer",
	LabelSubject:                   "Betreff",
	LabelUsage:                     "Verwendung",
	LabelVault:                     "Vault",
	LabelPKI:                       "PKI",
	LoadDetailsNetworkError:        "Netzwerkfehler beim Laden der Zertifikatsdetails. Bitte versuchen Sie es erneut.",
	LoadNetworkError:               "Netzwerkfehler beim Laden der Zertifikate. Bitte versuchen Sie es erneut.",
	StatusLoadFailed:               "Status konnte nicht geladen werden",
	ConfigLoadFailed:               "Konfiguration konnte nicht geladen werden",
	LoadSuccess:                    "Zertifikate erfolgreich geladen",
	ModalVaultStatusTitle:          "Vault-Status",
	MountSearchPlaceholder:         "Vaults oder PKI-Motoren suchen...",
	MountSelectorTitle:             "Zertifikatsquellen",
	MountSelectorTooltip:           "Zertifikatsquellen zur Anzeige auswählen",
	MountStatsSelected:             "Ausgewählt",
	MountStatsVaults:               "Vaults",
	NotificationCritical:           "{{count}} Zertifikat(e) laufen in {{threshold}} Tagen oder weniger ab!",
	NotificationWarning:            "{{count}} Zertifikat(e) laufen in {{threshold}} Tagen oder weniger ab",
	PaginationInfo:                 "Seite {{current}} von {{total}}",
	PaginationFirst:                "Erste Seite",
	PaginationJumpLabel:            "Seite",
	PaginationLast:                 "Letzte Seite",
	PaginationNext:                 "Weiter",
	PaginationPageOf:               "von {total}",
	PaginationPageSizeLabel:        "Ergebnisse pro Seite",
	AutoRefreshLabel:               "Auto-Aktualisierung",
	AutoRefreshOff:                 "Aus",
	LastUpdatedLabel:               "Aktualisiert {time}",
	PaginationPrev:                 "Zurück",
	SearchLabel:                    "Zertifikate suchen",
	TechnicalDetails:               "Technische Details",
	ButtonBackToCertificate:        "Zurück zum Zertifikat",
	ButtonRetry:                    "Erneut versuchen",
	TableLoadFailed:                "Zertifikate konnten nicht geladen werden.",
	LabelSource:                    "Quelle",
	SortLabel:                      "Sortieren",
	SortDirectionToggle:            "Sortierrichtung umschalten",
	SortByColumn:                   "Sortieren nach {column}",
	DashboardResultCount:           "{count} Zertifikate",
	ExpiryTimelineLabel:            "Bevorstehende Abläufe",
	TimelineWithinDays:             msgWithinDaysDE,
	TimelineRangeDays:              "{from}–{to} Tage",
	TimelineBeyondDays:             "> {days} Tage",
	SearchPlaceholder:              "Suche nach Seriennummer, Common Name (CN) oder SAN",
	SelectAll:                      "Alle auswählen",
	FilterChipSearch:               "Search",
	FilterChipStatus:               "Status",
	FilterChipCertType:             "Type",
	FilterChipSources:              "Sources",
	FilterChipExpiry:               "Ablauf",
	FilterChipReset:                msgResetFilters,
	FilterIssuer:                   "Aussteller",
	FilterKeyAlgorithm:             "Schlüsselalgorithmus",
	FilterKeySize:                  "Schlüsselgröße",
	FilterAll:                      "Alle",
	FilterKeySizeBits:              "{size} Bit",
	SourcesButtonAll:               msgSourcesAll,
	SourcesButtonPartial:           msgSourcesPartial,
	StatusLabelExpired:             "Abgelaufen",
	StatusLabelRevoked:             "Widerrufen",
	StatusLabelValid:               "Gültig",
	VaultConnectionLost:            "Verbindung zu Vault unterbrochen",
	VaultConnectionRestored:        "Verbindung zu Vault wiederhergestellt",
	AdminTitle:                     msgAdminTitle,
	AdminBackToVCV:                 "Zurück zu VCV",
	AdminSettingsSaved:             "Einstellungen gespeichert",
	AdminLogoutFailed:              "Abmelden fehlgeschlagen",
	AdminLogout:                    "Abmelden",
	AdminLogin:                     "Anmelden",
	AdminPassword:                  "Passwort",
	AdminCriticalThreshold:         "Kritischer Schwellenwert (Tage)",
	AdminWarningThreshold:          "Warnschwellenwert (Tage)",
	AdminCORSOrigins:               "Erlaubte Ursprünge",
	AdminVaults:                    "Vaults",
	AdminVaultsHint:                "Vault- und OpenBao-Instanzen, aus denen Zertifikate gelesen werden.",
	AdminAddVault:                  "Vault hinzufügen",
	AdminSaveSettings:              "Speichern",
	AdminRestartNote:               "Änderungen werden in der Einstellungsdatei gespeichert. Ein Neustart des Servers kann erforderlich sein, damit alle Änderungen wirksam werden.",
	AdminRestartRequired:           "vcv neu starten, um diese Änderungen anzuwenden",
	AdminVaultConnected:            "Verbindung hergestellt",
	AdminVaultDisconnected:         "Verbindung unterbrochen",
	AdminVaultDisabled:             "Deaktiviert",
	AdminVaultID:                   "ID",
	AdminVaultDisplayName:          "Anzeigename",
	AdminVaultAddress:              "Adresse",
	AdminVaultPKIMounts:            "PKI-Mounts",
	AdminVaultToken:                "Token",
	AdminVaultTokenReveal:          "Anzeigen",
	AdminVaultTokenHide:            "Verbergen",
	AdminVaultTLSCABase64:          "TLS-CA-Zertifikat (base64)",
	AdminVaultTLSCAFile:            "TLS-CA-Zertifikat (Dateipfad)",
	AdminVaultTLSCAPath:            "TLS-CA-Pfad (Verzeichnis)",
	AdminVaultTLSServerName:        "TLS-Servername (SNI)",
	AdminVaultTLSInsecure:          "TLS-Prüfung überspringen",
	AdminVaultNew:                  "Neuer Vault",
	AdminVaultTLSInsecureWarn:      "Das Zertifikat des Vaults wird nicht geprüft. Nur für die Entwicklung verwenden.",
	AdminVaultEnabled:              "Aktiviert",
	AdminVaultRemove:               "Entfernen",
	AdminVaultTLSTip:               "Geben Sie die CA als Base64 oder als Datei- oder Verzeichnispfad an. Base64 hat Vorrang. PEM-Bundle kodieren: base64 < ca.pem | tr -d '\\n'",
	AdminLoginHint:                 "Verwenden Sie das bcrypt-gehashte Passwort aus settings.json.",
	AdminVaultsEmpty:               "Noch keine Vault-Instanzen konfiguriert. Klicken Sie auf \"Vault hinzufügen\", um zu beginnen.",
	AdminCORSOriginsHint:           "Websites, die die API aus dem Browser aufrufen dürfen, durch Kommas getrennt.",
	AdminVaultTokenHint:            "Leer lassen, um das gespeicherte Token zu behalten.",
	AdminVaultTokenAddrChange:      "Geben Sie das Token erneut ein, wenn Sie die Adresse oder die TLS-Einstellungen ändern.",
	AdminThresholdsHint:            "Zertifikate, die innerhalb dieser Schwellenwerte ablaufen, werden im Dashboard markiert.",
	AdminMetrics:                   "Metriken",
	AdminMetricsHint:               "Prometheus-Metrikensammelverhalten konfigurieren.",
	AdminMetricsPerCertificate:     "Metriken pro Zertifikat",
	AdminMetricsEnhanced:           "Erweiterte Metriken",
	AdminNavThresholds:             "Schwellenwerte",
	AdminNavMetrics:                "Metriken",
	AdminNavCors:                   "CORS",
	AdminNavVaults:                 "Vaults",
	AdminMetricsPerCertificateDesc: "Hohe Kardinalität. Nur aktivieren, wenn Prometheus dafür konfiguriert ist.",
	AdminMetricsEnhancedDesc:       "Fügt Gauges und Histogramme hinzu, die Zertifikate nach Restlaufzeit gruppieren.",
	AdminVaultCollapse:             "Einklappen",
	AdminVaultExpand:               "Ausklappen",
	AdminVaultPKIMountsHint:        "Durch Kommas getrennt. Der erste Mount ist der Standard.",
	AdminVaultTLSOptions:           "TLS-Optionen",
	CopyFailed:                     "Kopieren fehlgeschlagen: Zwischenablage nicht verfügbar",

	StatusLabelCritical:              "Kritisch",
	StatusLabelWarning:               "Warnung",
	StatusDescValid:                  "Alles in Ordnung",
	StatusDescWarning:                msgWithinDaysDE,
	StatusDescCritical:               msgWithinDaysDE,
	StatusDescExpired:                "Abgelaufen",
	StatusDescRevoked:                "Von der CA widerrufen",
	LabelValidity:                    "Gültigkeit",
	LabelCopy:                        "Kopieren",
	LabelCopied:                      "Kopiert!",
	LabelCopyCommonName:              "Allgemeinen Namen kopieren",
	LabelCopySerial:                  "Seriennummer kopieren",
	LabelCopyPEM:                     "PEM kopieren",
	ButtonDone:                       "Fertig",
	MountNoMatch:                     "Kein Mount gefunden.",
	CAIssuerCertificate:              "Aussteller-Zertifikat",
	CAIssuerNotFound:                 "Der Aussteller dieses Zertifikats ist nicht in Vault.",
	CAIssuerLoadError:                "Aussteller-Zertifikat konnte nicht geladen werden",
	AdminUsername:                    "Benutzername",
	AdminSigningIn:                   "Anmeldung…",
	AdminInvalidateCache:             "Cache leeren",
	AdminThresholdsTitle:             "Ablaufschwellen",
	AdminSaving:                      "Speichern…",
	HeaderSettings:                   "Anzeige und Aktualisierung",
	ShortcutsLine:                    "/ fokussiert die Suche · Strg/⌘ K öffnet Befehle",
	SavedViewsTooltip:                "Filterkombinationen speichern und wiederverwenden",
	OpensInNewTab:                    "(öffnet in neuem Tab)",
	AdminSessionExpired:              "Ihre Sitzung ist abgelaufen. Bitte erneut anmelden.",
	AdminErrThresholdRange:           "Geben Sie eine ganze Zahl an Tagen ein, 0 oder mehr.",
	AdminErrWebhookURL:               "Geben Sie eine vollständige http(s)-URL ein.",
	AdminErrVaultIDRequired:          "Die ID ist erforderlich.",
	AdminErrVaultIDDuplicate:         "Ein anderer Vault verwendet diese ID bereits.",
	AdminErrVaultAddress:             "Geben Sie eine vollständige http(s)-Adresse ein.",
	AdminErrVaultTokenRequired:       "Für einen neuen Vault ist ein Token erforderlich.",
	AdminFixErrors:                   "Beheben Sie {count} markierte Felder zum Speichern.",
	AdminThresholdOrder:              "Der kritische Schwellenwert muss unter dem Warnwert liegen.",
	AdminRoutedWebhookN:              "Geroutetes Webhook {n}",
	AdminVaultRemoved:                "{name} entfernt.",
	AdminUndo:                        "Rückgängig",
	AdminUnsavedChanges:              "Ungespeicherte Änderungen",
	AdminDiscard:                     "Verwerfen",
	AdminVaultUnknown:                "Unbekannt",
	NavAdmin:                         "Verwaltung",
	ToastRefreshing:                  "Aktualisierung…",
	ToastRefreshFailed:               "Aktualisierung fehlgeschlagen",
	SkipToContent:                    "Zum Hauptinhalt springen",
	VaultsUnreachable:                "{count} Vault(s) nicht erreichbar",
	VaultsUnreachableHint:            "Teilergebnisse werden angezeigt.",
	TableEmpty:                       "Keine Zertifikate gefunden.",
	TableEmptyHint:                   "Noch hat kein PKI-Mount Zertifikate zurückgegeben.",
	TableCaption:                     "Zertifikate",
	EmptyNoVaultsTitle:               "Noch kein Vault konfiguriert",
	EmptyNoVaultsHint:                "Füge eine Vault- oder OpenBao-Instanz im Admin-Panel hinzu und aktiviere den PKI-Mount.",
	EmptyNoMountsTitle:               "Noch kein PKI-Mount konfiguriert",
	EmptyNoMountsHint:                "Aktiviere mindestens einen PKI-Mount für einen konfigurierten Vault im Admin-Panel.",
	EmptyOpenAdmin:                   "Admin-Panel öffnen",
	TableNoMatch:                     "Keine Zertifikate entsprechen den aktuellen Filtern.",
	FooterMoreInfo:                   "Mehr Infos",
	FooterLicense:                    "Lizenz",
	FooterLabel:                      "Seiteninformationen",
	StatusConnecting:                 "verbinde…",
	StatusNoVaults:                   "keine Vaults",
	StatusNoVaultsConfigured:         "Keine Vaults konfiguriert.",
	PaginationRange:                  "{start}–{end} von {total}",
	PaginationResults:                "{count} Ergebnisse",
	PaginationPageSizeAll:            "Alle",
	AdminNavNotifications:            "Benachrichtigungen",
	AdminWebhookURL:                  "Webhook-URL",
	AdminWebhookURLHint:              "Erhält einen Alarm, wenn ein Zertifikat die Warn- oder kritische Schwelle überschreitet. Leer lassen, um die gespeicherte URL zu behalten.",
	AdminWebhookURLPlaceholder:       "Neue Webhook-URL",
	AdminWebhookStored:               "Eine URL ist gespeichert.",
	AdminWebhookWillBeRemoved:        "Die gespeicherte URL wird beim Speichern entfernt.",
	AdminRoutedWebhooks:              "Geroutete Webhooks",
	AdminRoutedWebhooksHint:          "Zusätzliche Endpunkte mit eigenem Warn-/Kritisch-Filter. URLs bleiben wie die Haupt-URL maskiert; leer behält die gespeicherte URL.",
	AdminRoutedWebhookURLPlaceholder: "https://hooks.example.com/...",
	AdminAddWebhook:                  "Webhook hinzufügen",
	AdminRemoveWebhook:               "Entfernen",
	AdminWebhookService:              "Dienst",
	AdminWebhookServiceAuto:          "Anhand der URL erkennen",
	AdminWebhookServiceJSON:          "Generisches JSON",
	AdminWebhookTest:                 "Testen",
	AdminWebhookTesting:              "Wird gesendet…",
	AdminWebhookTestSent:             "Testnachricht gesendet.",
	AdminWebhookTestRefused:          "Der Dienst hat die Nachricht abgelehnt (Status {status}).",
	AdminWebhookTestNoAnswer:         "Keine Antwort von dieser URL.",
	AdminWebhookTestFailed:           "Der Test konnte nicht ausgeführt werden.",
	AdminErrLogin:                    "Anmeldung fehlgeschlagen",
	AdminErrInvalidCredentials:       "Benutzername oder Passwort ist falsch.",
	AdminErrTooManyAttempts:          "Zu viele Versuche. Versuchen Sie es in einigen Minuten erneut.",
	AdminErrLoadSettings:             "Einstellungen konnten nicht geladen werden",
	AdminErrSaveSettings:             "Einstellungen konnten nicht gespeichert werden",
	AdminErrAddVault:                 "Vault konnte nicht hinzugefügt werden",
}

var italianMessages = Messages{
	AppTitle:                       "VaultCertsViewer",
	AppSubtitle:                    msgAppSubtitle,
	SearchShortcutHint:             msgSearchShortcutHint,
	ButtonToggleTheme:              "Cambia tema",
	ButtonClear:                    "Cancella",
	ButtonClose:                    "Chiudi",
	ButtonCopyLink:                 "Copia link",
	ButtonDensity:                  "Densità righe",
	SavedViewsApply:                "Applica",
	SavedViewsButton:               "Viste",
	SavedViewsDelete:               "Elimina vista",
	SavedViewsEmpty:                "Nessuna vista salvata. Salva i filtri attuali per riutilizzarli.",
	SavedViewsEvicted:              "Limite di viste salvate raggiunto: la vista più vecchia è stata rimossa.",
	SavedViewsNamePlaceholder:      "Nome della vista",
	SavedViewsSave:                 "Salva vista attuale",
	SavedViewsSaved:                "Vista salvata",
	SavedViewsTitle:                "Viste salvate",
	ButtonDetails:                  "Dettagli",
	ButtonDownloadPEM:              "Scarica PEM",
	ButtonExport:                   "Esporta",
	ExportCSV:                      "Esporta CSV",
	ExportJSON:                     "Esporta JSON",
	ExportEmpty:                    "Niente da esportare",
	ExportSuccess:                  "{count} certificato/i esportato/i",
	CommandPaletteTitle:            "Palette comandi",
	CommandPaletteHint:             "Vai a un certificato o esegui un comando",
	CommandPalettePlaceholder:      "Cerca certificati o comandi…",
	CommandPaletteEmpty:            "Nessun risultato.",
	CommandPaletteCertsGroup:       "Certificati",
	CommandPaletteFiltersGroup:     "Filtra per stato",
	CommandPaletteActionsGroup:     "Azioni",
	CommandPaletteOpenAdmin:        "Apri il pannello di amministrazione",
	CommandPaletteSources:          "Origini dei certificati",
	ButtonRefresh:                  "Aggiorna",
	ButtonViewCA:                   "Visualizza CA intermedia",
	CacheInvalidateFailed:          "Impossibile cancellare la cache",
	CacheInvalidated:               "Cache cancellata e dati aggiornati",
	CertificateInformationTitle:    "Informazioni sul certificato",
	ColumnCommonName:               "Nome comune",
	ColumnCreatedAt:                "Creato il",
	ColumnExpiresAt:                "Scade il",
	ColumnSAN:                      "SAN",
	ColumnStatus:                   "Stato",
	DashboardCertsLabel:            "cert.",
	DashboardOverviewLabel:         "Panoramica dello stato dei certificati",
	DaysRemaining:                  "{{days}} giorni rimanenti",
	DaysRemainingShort:             "{{days}}g",
	DaysRemainingSingular:          "{{days}} giorno rimanente",
	ExpiredDays:                    "Scaduto {{days}} giorni fa",
	ExpiredDaysSingular:            "Scaduto {{days}} giorno fa",
	ExpiringToday:                  "Scade oggi",
	ExpiryUnknown:                  "Sconosciuto",
	DeselectAll:                    "Deseleziona tutto",
	DownloadPEMSuccess:             "Certificato PEM scaricato con successo",
	AdminDocsTitle:                 "Documentazione admin",
	AdminDocsError:                 "Impossibile caricare la documentazione",
	CertUnnamed:                    "Certificato senza nome",
	CertTypeFilterAll:              "Tutti i tipi",
	CertTypeFilterBoth:             "Macchina + utente",
	CertTypeFilterMachine:          "Macchina",
	CertTypeFilterUnknown:          "Tipo sconosciuto",
	CertTypeFilterUser:             "Utente",
	FooterVaultSummary:             msgVaultsOK,
	LabelFingerprintSHA1:           "Impronta SHA-1",
	LabelFingerprintSHA256:         "Impronta SHA-256",
	LabelIssuer:                    "Emittente",
	LabelKeyAlgorithm:              "Algoritmo della chiave",
	LabelLanguage:                  "Lingua",
	LabelLoading:                   "Caricamento...",
	CaChainLabel:                   "Catena di certificati",
	LabelCertificate:               "Certificato",
	LabelCertificateType:           "Tipo di certificato",
	LabelPEM:                       "Certificato PEM",
	LabelRootCA:                    "CA radice",
	LabelIntermediateCA:            "CA intermedia",
	LabelSerialNumber:              "Numero di serie",
	LabelSubject:                   "Soggetto",
	LabelUsage:                     "Utilizzo",
	LabelVault:                     "Vault",
	LabelPKI:                       "PKI",
	LoadDetailsNetworkError:        "Errore di rete durante il caricamento dei dettagli del certificato. Riprova.",
	LoadNetworkError:               "Errore di rete durante il caricamento dei certificati. Riprova.",
	StatusLoadFailed:               "Impossibile caricare lo stato",
	ConfigLoadFailed:               "Impossibile caricare la configurazione",
	LoadSuccess:                    "Certificati caricati correttamente",
	ModalVaultStatusTitle:          "Stato Vault",
	MountSearchPlaceholder:         "Cerca vaults o motori PKI...",
	MountSelectorTitle:             "Fonti dei certificati",
	MountSelectorTooltip:           "Seleziona le fonti di certificati da visualizzare",
	MountStatsSelected:             "Selezionati",
	MountStatsVaults:               "Vaults",
	NotificationCritical:           "{{count}} certificato/i in scadenza entro {{threshold}} giorni o meno!",
	NotificationWarning:            "{{count}} certificato/i in scadenza entro {{threshold}} giorni o meno",
	PaginationInfo:                 "Pagina {{current}} di {{total}}",
	PaginationFirst:                "Prima pagina",
	PaginationJumpLabel:            "Pagina",
	PaginationLast:                 "Ultima pagina",
	PaginationNext:                 "Successivo",
	PaginationPageOf:               "di {total}",
	PaginationPageSizeLabel:        "Risultati per pagina",
	AutoRefreshLabel:               "Aggiornamento automatico",
	AutoRefreshOff:                 "Disattivato",
	LastUpdatedLabel:               "Aggiornato {time}",
	PaginationPrev:                 "Precedente",
	SearchLabel:                    "Cerca certificati",
	TechnicalDetails:               "Dettagli tecnici",
	ButtonBackToCertificate:        "Torna al certificato",
	ButtonRetry:                    "Riprova",
	TableLoadFailed:                "Impossibile caricare i certificati.",
	LabelSource:                    "Origine",
	SortLabel:                      "Ordina",
	SortDirectionToggle:            "Inverti la direzione di ordinamento",
	SortByColumn:                   "Ordina per {column}",
	DashboardResultCount:           "{count} certificati",
	ExpiryTimelineLabel:            "Scadenze imminenti",
	TimelineWithinDays:             msgWithinDaysIT,
	TimelineRangeDays:              "{from}–{to} giorni",
	TimelineBeyondDays:             "> {days} giorni",
	SearchPlaceholder:              "Cerca per Numero di Serie, Nome Comune (CN) o SAN",
	SelectAll:                      "Seleziona tutto",
	FilterChipSearch:               "Search",
	FilterChipStatus:               "Status",
	FilterChipCertType:             "Type",
	FilterChipSources:              "Sources",
	FilterChipExpiry:               "Scadenza",
	FilterChipReset:                msgResetFilters,
	FilterIssuer:                   "Emittente",
	FilterKeyAlgorithm:             "Algoritmo della chiave",
	FilterKeySize:                  "Dimensione della chiave",
	FilterAll:                      "Tutti",
	FilterKeySizeBits:              "{size} bit",
	SourcesButtonAll:               msgSourcesAll,
	SourcesButtonPartial:           msgSourcesPartial,
	StatusLabelExpired:             "Scaduto",
	StatusLabelRevoked:             "Revocato",
	StatusLabelValid:               "Valido",
	VaultConnectionLost:            "Connessione al Vault interrotta",
	VaultConnectionRestored:        "Connessione al Vault ripristinata",
	AdminTitle:                     msgAdminTitle,
	AdminBackToVCV:                 "Torna a VCV",
	AdminSettingsSaved:             "Impostazioni salvate",
	AdminLogoutFailed:              "Disconnessione non riuscita",
	AdminLogout:                    "Disconnetti",
	AdminLogin:                     "Accedi",
	AdminPassword:                  "Password",
	AdminCriticalThreshold:         "Soglia critica (giorni)",
	AdminWarningThreshold:          "Soglia di avviso (giorni)",
	AdminCORSOrigins:               "Origini consentite",
	AdminVaults:                    "Vaults",
	AdminVaultsHint:                "Istanze Vault e OpenBao da cui leggere i certificati.",
	AdminAddVault:                  "Aggiungi vault",
	AdminSaveSettings:              "Salva",
	AdminRestartNote:               "Le modifiche vengono salvate nel file delle impostazioni. Potrebbe essere necessario riavviare il server affinché tutte le modifiche abbiano effetto.",
	AdminRestartRequired:           "Riavvia vcv per applicare queste modifiche",
	AdminVaultConnected:            "Connesso",
	AdminVaultDisconnected:         "Disconnesso",
	AdminVaultDisabled:             "Disabilitato",
	AdminVaultID:                   "ID",
	AdminVaultDisplayName:          "Nome visualizzato",
	AdminVaultAddress:              "Indirizzo",
	AdminVaultPKIMounts:            "Mount PKI",
	AdminVaultToken:                "Token",
	AdminVaultTokenReveal:          "Mostra",
	AdminVaultTokenHide:            "Nascondi",
	AdminVaultTLSCABase64:          "Certificato CA TLS (base64)",
	AdminVaultTLSCAFile:            "Certificato CA TLS (percorso file)",
	AdminVaultTLSCAPath:            "Percorso CA TLS (directory)",
	AdminVaultTLSServerName:        "Nome server TLS (SNI)",
	AdminVaultTLSInsecure:          "Ignora la verifica TLS",
	AdminVaultNew:                  "Nuovo vault",
	AdminVaultTLSInsecureWarn:      "Il certificato del vault non viene verificato. Da usare solo in sviluppo.",
	AdminVaultEnabled:              "Abilitato",
	AdminVaultRemove:               "Rimuovi",
	AdminVaultTLSTip:               "Fornisci la CA in base64 o come percorso di file o directory. Il base64 ha la precedenza. Per codificare un bundle PEM: base64 < ca.pem | tr -d '\\n'",
	AdminLoginHint:                 "Utilizzare la password hashata con bcrypt impostata in settings.json.",
	AdminVaultsEmpty:               "Nessuna istanza Vault configurata. Fai clic su \"Aggiungi vault\" per iniziare.",
	AdminCORSOriginsHint:           "Siti autorizzati a chiamare l'API da un browser, separati da virgole.",
	AdminVaultTokenHint:            "Lascia vuoto per mantenere il token salvato.",
	AdminVaultTokenAddrChange:      "Inserisci di nuovo il token se modifichi l'indirizzo o le impostazioni TLS.",
	AdminThresholdsHint:            "I certificati in scadenza entro queste soglie vengono segnalati nella dashboard.",
	AdminMetrics:                   "Metriche",
	AdminMetricsHint:               "Configura il comportamento di raccolta delle metriche di Prometheus.",
	AdminMetricsPerCertificate:     "Metriche per certificato",
	AdminMetricsEnhanced:           "Metriche avanzate",
	AdminNavThresholds:             "Soglie",
	AdminNavMetrics:                "Metriche",
	AdminNavCors:                   "CORS",
	AdminNavVaults:                 "Vaults",
	AdminMetricsPerCertificateDesc: "Alta cardinalità. Abilitare solo se Prometheus è configurato per questo.",
	AdminMetricsEnhancedDesc:       "Aggiunge gauge e istogrammi che raggruppano i certificati per tempo alla scadenza.",
	AdminVaultCollapse:             "Comprimi",
	AdminVaultExpand:               "Espandi",
	AdminVaultPKIMountsHint:        "Separati da virgole. Il primo mount è il predefinito.",
	AdminVaultTLSOptions:           "Opzioni TLS",
	CopyFailed:                     "Copia non riuscita: appunti non disponibili",

	StatusLabelCritical:              "Critico",
	StatusLabelWarning:               "Avviso",
	StatusDescValid:                  "Tutto a posto",
	StatusDescWarning:                msgWithinDaysIT,
	StatusDescCritical:               msgWithinDaysIT,
	StatusDescExpired:                "Data superata",
	StatusDescRevoked:                "Revocato dalla CA",
	LabelValidity:                    "Validità",
	LabelCopy:                        "Copia",
	LabelCopied:                      "Copiato!",
	LabelCopyCommonName:              "Copia nome comune",
	LabelCopySerial:                  "Copia numero di serie",
	LabelCopyPEM:                     "Copia PEM",
	ButtonDone:                       "Fatto",
	MountNoMatch:                     "Nessun mount corrispondente.",
	CAIssuerCertificate:              "Certificato emittente",
	CAIssuerNotFound:                 "L'emittente di questo certificato non è in Vault.",
	CAIssuerLoadError:                "Impossibile caricare il certificato emittente",
	AdminUsername:                    "Nome utente",
	AdminSigningIn:                   "Accesso…",
	AdminInvalidateCache:             "Svuota cache",
	AdminThresholdsTitle:             "Soglie di scadenza",
	AdminSaving:                      "Salvataggio…",
	HeaderSettings:                   "Visualizzazione e aggiornamento",
	ShortcutsLine:                    "/ attiva la ricerca · Ctrl/⌘ K apre i comandi",
	SavedViewsTooltip:                "Salva e riutilizza combinazioni di filtri",
	OpensInNewTab:                    "(si apre in una nuova scheda)",
	AdminSessionExpired:              "La sessione è scaduta. Accedi di nuovo.",
	AdminErrThresholdRange:           "Inserisci un numero intero di giorni, 0 o più.",
	AdminErrWebhookURL:               "Inserisci un URL http(s) completo.",
	AdminErrVaultIDRequired:          "L'ID è obbligatorio.",
	AdminErrVaultIDDuplicate:         "Un altro vault usa già questo ID.",
	AdminErrVaultAddress:             "Inserisci un indirizzo http(s) completo.",
	AdminErrVaultTokenRequired:       "Un nuovo vault richiede un token.",
	AdminFixErrors:                   "Correggi {count} campi evidenziati per salvare.",
	AdminThresholdOrder:              "La soglia critica deve essere inferiore a quella di avviso.",
	AdminRoutedWebhookN:              "Webhook instradato {n}",
	AdminVaultRemoved:                "{name} rimosso.",
	AdminUndo:                        "Annulla",
	AdminUnsavedChanges:              "Modifiche non salvate",
	AdminDiscard:                     "Scarta",
	AdminVaultUnknown:                "Sconosciuto",
	NavAdmin:                         "Amministrazione",
	ToastRefreshing:                  "Aggiornamento…",
	ToastRefreshFailed:               "Aggiornamento non riuscito",
	SkipToContent:                    "Vai al contenuto principale",
	VaultsUnreachable:                "{count} vault non raggiungibile/i",
	VaultsUnreachableHint:            "Risultati parziali mostrati.",
	TableNoMatch:                     "Nessun certificato corrisponde ai filtri attuali.",
	TableEmpty:                       "Nessun certificato trovato.",
	TableEmptyHint:                   "Nessun mount PKI ha ancora restituito certificati.",
	TableCaption:                     "Certificati",
	EmptyNoVaultsTitle:               "Nessun vault configurato",
	EmptyNoVaultsHint:                "Aggiungi un'istanza Vault o OpenBao nel pannello di amministrazione e abilita il relativo mount PKI.",
	EmptyNoMountsTitle:               "Nessun mount PKI configurato",
	EmptyNoMountsHint:                "Abilita almeno un mount PKI per un vault configurato nel pannello di amministrazione.",
	EmptyOpenAdmin:                   "Apri pannello di amministrazione",
	FooterMoreInfo:                   "Maggiori informazioni",
	FooterLicense:                    "Licenza",
	FooterLabel:                      "Informazioni sul sito",
	StatusConnecting:                 "connessione…",
	StatusNoVaults:                   "nessun vault",
	StatusNoVaultsConfigured:         "Nessun vault configurato.",
	PaginationRange:                  "{start}–{end} di {total}",
	PaginationResults:                "{count} risultati",
	PaginationPageSizeAll:            "Tutti",
	AdminNavNotifications:            "Notifiche",
	AdminWebhookURL:                  "URL webhook",
	AdminWebhookURLHint:              "Riceve un avviso quando un certificato supera la soglia di avviso o critica. Lascia vuoto per mantenere l'URL salvato.",
	AdminWebhookURLPlaceholder:       "Nuovo URL webhook",
	AdminWebhookStored:               "Un URL è salvato.",
	AdminWebhookWillBeRemoved:        "L'URL salvato verrà rimosso al salvataggio.",
	AdminRoutedWebhooks:              "Webhook instradati",
	AdminRoutedWebhooksHint:          "Endpoint aggiuntivi, ciascuno con il proprio filtro di avviso/critico. Gli URL restano mascherati come quello principale; vuoto mantiene l'URL memorizzato.",
	AdminRoutedWebhookURLPlaceholder: "https://hooks.example.com/...",
	AdminAddWebhook:                  "Aggiungi webhook",
	AdminRemoveWebhook:               "Rimuovi",
	AdminWebhookService:              "Servizio",
	AdminWebhookServiceAuto:          "Rileva dall'URL",
	AdminWebhookServiceJSON:          "JSON generico",
	AdminWebhookTest:                 "Prova",
	AdminWebhookTesting:              "Invio…",
	AdminWebhookTestSent:             "Messaggio di prova inviato.",
	AdminWebhookTestRefused:          "Il servizio ha rifiutato il messaggio (stato {status}).",
	AdminWebhookTestNoAnswer:         "Nessuna risposta da questo URL.",
	AdminWebhookTestFailed:           "Impossibile eseguire la prova.",
	AdminErrLogin:                    "Accesso non riuscito",
	AdminErrInvalidCredentials:       "Nome utente o password errati.",
	AdminErrTooManyAttempts:          "Troppi tentativi. Riprova tra qualche minuto.",
	AdminErrLoadSettings:             "Impossibile caricare le impostazioni",
	AdminErrSaveSettings:             "Impossibile salvare le impostazioni",
	AdminErrAddVault:                 "Impossibile aggiungere il vault",
}

// MessagesForLanguage returns the translations for a given language code.
func MessagesForLanguage(language Language) Messages {
	if language == LanguageFrench {
		return frenchMessages
	}
	if language == LanguageSpanish {
		return spanishMessages
	}
	if language == LanguageGerman {
		return germanMessages
	}
	if language == LanguageItalian {
		return italianMessages
	}
	return englishMessages
}

// GetLanguage returns the Language constant for a given code.
func GetLanguage(code string) (Language, bool) {
	code = strings.ToLower(strings.TrimSpace(code))
	switch code {
	case string(LanguageEnglish):
		return LanguageEnglish, true
	case string(LanguageFrench):
		return LanguageFrench, true
	case string(LanguageSpanish):
		return LanguageSpanish, true
	case string(LanguageGerman):
		return LanguageGerman, true
	case string(LanguageItalian):
		return LanguageItalian, true
	}
	return "", false
}

// FromAcceptLanguage parses the Accept-Language header and returns the best match.
func FromAcceptLanguage(headerValue string) Language {
	if headerValue == "" {
		return LanguageEnglish
	}

	// Split by comma: fr-FR,fr;q=0.9,en-US;q=0.8,en;q=0.7
	parts := strings.SplitSeq(headerValue, ",")
	for part := range parts {
		// Extract the language code before any semicolon
		langCode, _, _ := strings.Cut(strings.TrimSpace(part), ";")
		langCode = strings.ToLower(langCode)

		// Try exact match first
		if lang, ok := GetLanguage(langCode); ok {
			return lang
		}

		// Try primary language (e.g., "fr" from "fr-FR")
		if len(langCode) > 2 {
			primary := langCode[:2]
			if lang, ok := GetLanguage(primary); ok {
				return lang
			}
		}
	}

	return LanguageEnglish
}

// languageFromHXCurrentURL extracts a valid language from the legacy
// hx-current-url header, if present.
func languageFromHXCurrentURL(r *http.Request) (Language, bool) {
	currentURL := r.Header.Get("hx-current-url")
	if currentURL == "" {
		return LanguageEnglish, false
	}
	parsed, err := url.Parse(currentURL)
	if err != nil {
		return LanguageEnglish, false
	}
	headerLanguage := parsed.Query().Get("lang")
	if headerLanguage == "" {
		return LanguageEnglish, false
	}
	if language, ok := GetLanguage(headerLanguage); ok {
		logger.Get().Debug().Str("source", "hx_current_url").Str("lang", headerLanguage).Msg(msgLangResolved)
		return language, true
	}
	return LanguageEnglish, false
}

// ResolveLanguage resolves the language from the request using query param, cookie, or Accept-Language header.
func ResolveLanguage(r *http.Request) Language {
	// 1. Check query parameter
	if lang := r.URL.Query().Get("lang"); lang != "" {
		if l, ok := GetLanguage(lang); ok {
			logger.Get().Debug().Str("source", "query_param").Str("lang", lang).Msg(msgLangResolved)
			return l
		}
	}

	// 2. Check HX-Current-URL header
	if language, ok := languageFromHXCurrentURL(r); ok {
		return language
	}

	// 3. Check cookie
	if cookie, err := r.Cookie("lang"); err == nil {
		if l, ok := GetLanguage(cookie.Value); ok {
			logger.Get().Debug().Str("source", "cookie").Str("lang", cookie.Value).Msg(msgLangResolved)
			return l
		}
	}

	// 4. Use Accept-Language header
	acceptLang := r.Header.Get("Accept-Language")
	lang := FromAcceptLanguage(acceptLang)
	logger.Get().Debug().Str("source", "accept_language").Str("header", acceptLang).Str("lang", string(lang)).Msg(msgLangResolved)
	return lang
}
