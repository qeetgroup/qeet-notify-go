// Package constants holds default configuration values and wire-protocol
// constants shared across internal/transport and the root package. Kept
// dependency-free (stdlib only) so it can sit at the bottom of the internal
// import graph without risk of a cycle.
package constants

import "time"

const (
	// DefaultBaseURL is used when Config.BaseURL is empty (production).
	DefaultBaseURL = "https://notify.api.qeet.in"
	// DefaultTimeout is the per-request timeout when no HTTPClient is supplied.
	DefaultTimeout = 10 * time.Second
	// DefaultMaxRetries is the retry budget for 429/5xx on idempotent requests.
	DefaultMaxRetries = 2
	// MaxResponseBytes caps how much of a response body is read into memory.
	MaxResponseBytes = 1 << 20 // 1 MiB
)

// HTTP header names used on every request/response. Qeet Notify authenticates
// with the X-Qeet-Api-Key header (not an Authorization bearer/scheme).
const (
	HeaderAPIKey         = "X-Qeet-Api-Key"
	HeaderAccept         = "Accept"
	HeaderContentType    = "Content-Type"
	HeaderUserAgent      = "User-Agent"
	HeaderRequestID      = "X-Request-Id"
	HeaderRetryAfter     = "Retry-After"
	HeaderIdempotencyKey = "Idempotency-Key"
)

// Webhook delivery headers set by the Qeet Notify outbound-webhook worker.
const (
	// HeaderWebhookSignature carries "sha256=<hex>" — HMAC-SHA256 of the raw
	// delivered body keyed by the subscription's signing secret.
	HeaderWebhookSignature = "X-Qeet-Signature-256"
	// HeaderWebhookTimestamp carries the Unix timestamp of the delivery.
	HeaderWebhookTimestamp = "X-Qeet-Timestamp"
)
