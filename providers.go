package qeetnotify

import (
	"context"
	"net/url"
	"time"

	"github.com/qeetgroup/qeet-notify-go/internal/transport"
	"github.com/qeetgroup/qeet-notify-go/internal/validation"
)

// ProvidersService manages per-channel vendor configurations (e.g. SES/Resend
// for email, MSG91 for SMS). Credentials are encrypted at rest and never
// returned.
type ProvidersService struct{ t *transport.Transport }

// Provider is a channel→vendor configuration (credentials masked).
type Provider struct {
	ID        string    `json:"id"`
	Channel   string    `json:"channel"`
	Provider  string    `json:"provider"`
	Priority  int       `json:"priority"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// CreateProviderInput is the body of Providers.Create. Channel, Provider, and
// Config are required. Config holds the vendor credentials/settings and is
// stored encrypted.
type CreateProviderInput struct {
	Channel  string         `json:"channel"`
	Provider string         `json:"provider"`
	Priority int            `json:"priority,omitempty"`
	Config   map[string]any `json:"config"`
}

// UpdateProviderInput is the body of Providers.Update. Nil fields are left
// unchanged.
type UpdateProviderInput struct {
	Priority *int           `json:"priority,omitempty"`
	IsActive *bool          `json:"is_active,omitempty"`
	Config   map[string]any `json:"config,omitempty"`
}

// List returns all provider configs for the tenant.
func (s *ProvidersService) List(ctx context.Context) ([]Provider, error) {
	var env struct {
		Providers []Provider `json:"providers"`
	}
	err := s.t.Get(ctx, "/v1/providers", transport.RequestOptions{}, &env)
	return env.Providers, err
}

// Create stores a new provider config and returns its new ID.
func (s *ProvidersService) Create(ctx context.Context, in CreateProviderInput) (string, error) {
	if err := validation.Required("channel", in.Channel); err != nil {
		return "", err
	}
	if err := validation.Required("provider", in.Provider); err != nil {
		return "", err
	}
	if in.Config == nil {
		return "", validation.Required("config", "")
	}
	var out struct {
		ID string `json:"id"`
	}
	err := s.t.Post(ctx, "/v1/providers", in, &out)
	return out.ID, err
}

// Update edits a provider's priority, active state, or config.
func (s *ProvidersService) Update(ctx context.Context, id string, in UpdateProviderInput) error {
	if err := validation.Required("id", id); err != nil {
		return err
	}
	return s.t.Put(ctx, "/v1/providers/"+url.PathEscape(id), in, nil)
}

// Delete removes a provider config.
func (s *ProvidersService) Delete(ctx context.Context, id string) error {
	if err := validation.Required("id", id); err != nil {
		return err
	}
	return s.t.Delete(ctx, "/v1/providers/"+url.PathEscape(id), nil)
}
