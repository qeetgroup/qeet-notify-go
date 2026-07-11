// Package qeetnotify is the server-side Go SDK for Qeet Notify: trigger
// notification events, and manage subscribers, templates, workflows,
// providers, and every other management resource of the transactional
// notification platform.
//
// Authenticate with a secret API key (`qn_live_…`); never embed it in client
// code. The package has no third-party dependencies — only the standard
// library.
//
//	client := qeetnotify.New(qeetnotify.Config{APIKey: os.Getenv("QEETNOTIFY_API_KEY")})
//	_, err := client.Events.Trigger(ctx, qeetnotify.TriggerEventInput{
//		Event:        "user.welcome",
//		SubscriberID: "usr_123",
//		Payload:      map[string]any{"name": "Sai"},
//	})
//
// Every resource sits directly on Client as a *XService field — comment
// banners below group them (Messaging / Subscribers / Deliverability /
// Operations) for documentation only; there is no nesting, so every resource
// is one field access away: client.Events, client.Subscribers, client.DLT.
package qeetnotify

import "github.com/qeetgroup/qeet-notify-go/internal/transport"

// Client is the Qeet Notify API client. Construct once with New and reuse it;
// it is safe for concurrent use.
type Client struct {
	// Messaging — sending notifications and the assets that shape them.
	Events        *EventsService
	Templates     *TemplatesService
	Workflows     *WorkflowsService
	Notifications *NotificationsService

	// Subscribers — recipients, their preferences, devices, and consent.
	Subscribers *SubscribersService

	// Deliverability — how messages actually get out: provider configs,
	// suppression, and India DLT/DND compliance, plus the dead-letter queue.
	Providers    *ProvidersService
	Suppressions *SuppressionsService
	DLT          *DLTService
	NDNC         *NDNCService
	DLQ          *DLQService

	// Operations — tenant developer tooling: API keys, analytics, audit trail.
	APIKeys   *APIKeysService
	Analytics *AnalyticsService
	AuditLogs *AuditLogsService

	transport *transport.Transport
}

// New builds a client. APIKey is required.
func New(cfg Config) *Client {
	t := transport.New(transport.Options{
		APIKey:     cfg.APIKey,
		BaseURL:    cfg.BaseURL,
		HTTPClient: cfg.HTTPClient,
		Timeout:    cfg.Timeout,
		MaxRetries: cfg.MaxRetries,
		Headers:    cfg.Headers,
		UserAgent:  cfg.UserAgent,
		Logger:     cfg.Logger,
	})
	return &Client{
		transport: t,

		Events:        &EventsService{t: t},
		Templates:     &TemplatesService{t: t},
		Workflows:     &WorkflowsService{t: t},
		Notifications: &NotificationsService{t: t},

		Subscribers: &SubscribersService{t: t},

		Providers:    &ProvidersService{t: t},
		Suppressions: &SuppressionsService{t: t},
		DLT:          &DLTService{t: t},
		NDNC:         &NDNCService{t: t},
		DLQ:          &DLQService{t: t},

		APIKeys:   &APIKeysService{t: t},
		Analytics: &AnalyticsService{t: t},
		AuditLogs: &AuditLogsService{t: t},
	}
}
