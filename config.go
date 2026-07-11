package qeetnotify

import (
	"net/http"
	"time"
)

// Config configures the client. APIKey is required (a server-side `qn_live_…`
// key).
type Config struct {
	APIKey string

	// BaseURL overrides the default https://notify.api.qeet.in — set it to
	// point at staging (https://notify-staging.api.qeet.in) or a local dev
	// server (http://localhost:8080).
	BaseURL string

	// HTTPClient overrides the transport entirely (custom proxying, TLS
	// config, etc.). If set, Timeout below is ignored — configure the timeout
	// on the client you provide.
	HTTPClient *http.Client

	// Timeout sets the per-request timeout when HTTPClient is nil (default
	// 10s). Ignored if HTTPClient is provided.
	Timeout time.Duration

	// MaxRetries is the retry budget for 429/5xx on idempotent requests
	// (default 2). A Trigger carrying an Idempotency-Key counts as idempotent.
	MaxRetries int

	// Headers are sent on every request — an escape hatch for tracing headers
	// or forward-compatible options. They cannot override the X-Qeet-Api-Key,
	// Accept, Content-Type, or User-Agent headers.
	Headers http.Header

	// UserAgent, if set, is prepended to the SDK's own User-Agent string (e.g.
	// "myapp/1.2.0") rather than replacing it — API-side observability can
	// still attribute traffic to this SDK version.
	UserAgent string

	// Logger is an optional per-request observability hook. Nil is a no-op.
	Logger Logger
}
