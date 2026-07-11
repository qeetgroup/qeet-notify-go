package qeetnotify

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"

	"github.com/qeetgroup/qeet-notify-go/internal/constants"
	"github.com/qeetgroup/qeet-notify-go/internal/transport"
	"github.com/qeetgroup/qeet-notify-go/internal/validation"
)

// EventsService triggers notification events — the core send path.
type EventsService struct{ t *transport.Transport }

// TriggerEventInput is the body of Events.Trigger.
type TriggerEventInput struct {
	// Event is the named trigger, e.g. "user.welcome". Required.
	Event string `json:"event"`
	// SubscriberID is the recipient's external ID. Required.
	SubscriberID string `json:"subscriber_id"`
	// Payload is the free-form template data merged into the notification.
	Payload map[string]any `json:"payload,omitempty"`
}

// TriggerResult is the accepted-event acknowledgement (HTTP 202).
type TriggerResult struct {
	Status string `json:"status"`
}

// TriggerOption customizes a single Trigger call.
type TriggerOption func(*triggerConfig)

type triggerConfig struct {
	idempotencyKey string
}

// WithIdempotencyKey pins the Idempotency-Key sent with a Trigger call. The
// backend de-duplicates events by (tenant, key) for 24h, so reusing a key makes
// a client-side retry safe. If unset, the SDK generates a random key per call
// (and reuses it across the transport's own automatic retries).
func WithIdempotencyKey(key string) TriggerOption {
	return func(c *triggerConfig) { c.idempotencyKey = key }
}

// Trigger fires a named event for a subscriber, fanning out to every workflow
// that matches. It returns once the event is accepted (HTTP 202); delivery
// happens asynchronously. The call is idempotency-aware — see WithIdempotencyKey.
func (s *EventsService) Trigger(ctx context.Context, in TriggerEventInput, opts ...TriggerOption) (*TriggerResult, error) {
	if err := validation.Required("event", in.Event); err != nil {
		return nil, err
	}
	if err := validation.Required("subscriber_id", in.SubscriberID); err != nil {
		return nil, err
	}

	cfg := triggerConfig{}
	for _, o := range opts {
		o(&cfg)
	}
	if cfg.idempotencyKey == "" {
		cfg.idempotencyKey = newIdempotencyKey()
	}

	reqOpts := transport.RequestOptions{Body: in}
	// Only mark the POST idempotent (retry-safe) when we actually have a key
	// for the backend to de-duplicate on.
	if cfg.idempotencyKey != "" {
		reqOpts.Idempotent = true
		reqOpts.Headers = http.Header{constants.HeaderIdempotencyKey: {cfg.idempotencyKey}}
	}

	var out TriggerResult
	err := s.t.Do(ctx, http.MethodPost, "/v1/events", reqOpts, &out)
	return &out, err
}

// newIdempotencyKey returns a random 128-bit hex key. Uses crypto/rand; on the
// vanishingly rare read failure it returns "" (the request is then sent without
// an Idempotency-Key rather than panicking).
func newIdempotencyKey() string {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return ""
	}
	return "idem_" + hex.EncodeToString(buf)
}
