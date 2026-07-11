package qeetnotify

import (
	"context"
	"net/url"
	"time"

	"github.com/qeetgroup/qeet-notify-go/internal/transport"
	"github.com/qeetgroup/qeet-notify-go/internal/validation"
)

// SuppressionsService manages the tenant's suppression list — addresses that
// must never be sent to. Only a SHA-256 hash of each address is stored.
type SuppressionsService struct{ t *transport.Transport }

// Suppression reasons accepted by Suppressions.Create.
const (
	SuppressionHardBounce    = "hard_bounce"
	SuppressionSpamComplaint = "spam_complaint"
	SuppressionManual        = "manual"
	SuppressionUnsubscribe   = "unsubscribe"
	SuppressionNDNC          = "ndnc"
)

// Suppression is one suppression-list entry (hash only; plaintext is never
// stored).
type Suppression struct {
	ID        string    `json:"id"`
	Channel   string    `json:"channel"`
	ValueHash string    `json:"value_hash"`
	Reason    string    `json:"reason"`
	CreatedAt time.Time `json:"created_at"`
}

// CreateSuppressionInput is the body of Suppressions.Create. Channel and Value
// are required; Value is the plaintext address (hashed server-side). Reason
// defaults to "manual".
type CreateSuppressionInput struct {
	Channel string `json:"channel"`
	Value   string `json:"value"`
	Reason  string `json:"reason,omitempty"`
}

// List returns the suppression list, optionally filtered by channel (pass ""
// for all channels).
func (s *SuppressionsService) List(ctx context.Context, channel string) ([]Suppression, error) {
	q := url.Values{}
	if channel != "" {
		q.Set("channel", channel)
	}
	var env struct {
		Suppressions []Suppression `json:"suppressions"`
	}
	err := s.t.Get(ctx, "/v1/suppressions", transport.RequestOptions{Query: q}, &env)
	return env.Suppressions, err
}

// Create adds an address to the suppression list and returns the new entry ID.
// Idempotent — re-adding the same (channel, value) updates the reason.
func (s *SuppressionsService) Create(ctx context.Context, in CreateSuppressionInput) (string, error) {
	if err := validation.Required("channel", in.Channel); err != nil {
		return "", err
	}
	if err := validation.Required("value", in.Value); err != nil {
		return "", err
	}
	var out struct {
		ID string `json:"id"`
	}
	err := s.t.Post(ctx, "/v1/suppressions", in, &out)
	return out.ID, err
}

// Delete removes an address from the suppression list, re-enabling sends.
func (s *SuppressionsService) Delete(ctx context.Context, id string) error {
	if err := validation.Required("id", id); err != nil {
		return err
	}
	return s.t.Delete(ctx, "/v1/suppressions/"+url.PathEscape(id), nil)
}
