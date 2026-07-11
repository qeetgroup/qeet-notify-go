package qeetnotify

import "time"

// Subscriber is a notification recipient. Email/phone are never returned by the
// standard read endpoints (they're encrypted at rest) — use
// Subscribers.ExportData for the decrypted DPDP view.
type Subscriber struct {
	ID         string         `json:"id"`
	ExternalID string         `json:"external_id"`
	Locale     string         `json:"locale"`
	Timezone   string         `json:"timezone"`
	Metadata   map[string]any `json:"metadata,omitempty"`
	IsDeleted  bool           `json:"is_deleted"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
}

// CreateSubscriberInput is the body of Subscribers.Create. ExternalID is
// required; Email/Phone are PGP-encrypted at rest. Locale defaults to "en" and
// Timezone to "UTC" on the backend when omitted.
type CreateSubscriberInput struct {
	ExternalID string         `json:"external_id"`
	Email      string         `json:"email,omitempty"`
	Phone      string         `json:"phone,omitempty"` // E.164
	WhatsAppID string         `json:"whatsapp_id,omitempty"`
	Locale     string         `json:"locale,omitempty"`
	Timezone   string         `json:"timezone,omitempty"`
	Metadata   map[string]any `json:"metadata,omitempty"`
}

// UpdateSubscriberInput is the body of Subscribers.Update. Nil pointers are
// left unchanged; Metadata is shallow-merged into the existing metadata.
type UpdateSubscriberInput struct {
	Locale   *string        `json:"locale,omitempty"`
	Timezone *string        `json:"timezone,omitempty"`
	Metadata map[string]any `json:"metadata,omitempty"`
}

// SubscriberPage is one page of a Subscribers.List call.
type SubscriberPage struct {
	Data  []Subscriber
	Total int64
}

// Preference is one channel+category opt-in row.
type Preference struct {
	Channel   string `json:"channel"`
	Category  string `json:"category"`
	IsOptedIn bool   `json:"is_opted_in"`
}

// Device is a registered push token on a subscriber.
type Device struct {
	Provider string `json:"provider,omitempty"` // fcm | apns | webpush
	Token    string `json:"token"`
	Platform string `json:"platform,omitempty"`
	P256DH   string `json:"p256dh,omitempty"`
	Auth     string `json:"auth,omitempty"`
}

// RegisterDeviceInput registers (or refreshes) a push token. Token is required.
// For provider "webpush", Token is the subscription endpoint URL and P256DH/Auth
// are the subscription's client keys (both required by the backend in that case).
type RegisterDeviceInput struct {
	Provider string `json:"provider,omitempty"`
	Token    string `json:"token"`
	Platform string `json:"platform,omitempty"`
	P256DH   string `json:"p256dh,omitempty"`
	Auth     string `json:"auth,omitempty"`
}

// Consent is one row in the append-only DPDP consent ledger.
type Consent struct {
	Channel   string    `json:"channel"`
	Category  string    `json:"category"`
	OptedIn   bool      `json:"opted_in"`
	Source    string    `json:"source"`
	Purpose   *string   `json:"purpose,omitempty"`
	Version   *string   `json:"version,omitempty"`
	Actor     *string   `json:"actor,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// RecordConsentInput appends a consent change and mirrors it into the mutable
// preference matrix. Channel and OptedIn are required.
type RecordConsentInput struct {
	Channel  string `json:"channel"`
	Category string `json:"category,omitempty"`
	OptedIn  *bool  `json:"opted_in"`
	Source   string `json:"source,omitempty"`
	Purpose  string `json:"purpose,omitempty"`
	Version  string `json:"version,omitempty"`
}

// SubscriberData is the full DPDP data-subject export for one subscriber.
type SubscriberData struct {
	Subscriber     SubscriberExport `json:"subscriber"`
	Preferences    []Preference     `json:"preferences"`
	ConsentHistory []Consent        `json:"consent_history"`
}

// SubscriberExport is the decrypted profile in a DPDP export — unlike the
// standard Subscriber read shape, Email/Phone/WhatsAppID are present (nil when
// unset or erased).
type SubscriberExport struct {
	ID         string         `json:"id"`
	ExternalID string         `json:"external_id"`
	Email      *string        `json:"email"`
	Phone      *string        `json:"phone"`
	WhatsAppID *string        `json:"whatsapp_id"`
	Locale     string         `json:"locale"`
	Timezone   string         `json:"timezone"`
	Metadata   map[string]any `json:"metadata"`
	IsDeleted  bool           `json:"is_deleted"`
	CreatedAt  time.Time      `json:"created_at"`
}
