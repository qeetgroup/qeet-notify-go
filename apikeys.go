package qeetnotify

import (
	"context"
	"net/url"
	"time"

	"github.com/qeetgroup/qeet-notify-go/internal/transport"
	"github.com/qeetgroup/qeet-notify-go/internal/validation"
)

// APIKeysService manages the tenant's scoped API keys.
type APIKeysService struct{ t *transport.Transport }

// API-key scopes accepted by APIKeys.Create.
const (
	// ScopeFull grants access to every endpoint.
	ScopeFull = "full"
	// ScopeRead grants read-only (GET) access.
	ScopeRead = "read"
	// ScopeSend grants only POST /v1/events (event triggering).
	ScopeSend = "send"
)

// APIKey is an API-key record (the secret itself is never returned after
// creation).
type APIKey struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	Prefix    string     `json:"prefix"`
	Scope     string     `json:"scope"`
	CreatedAt time.Time  `json:"created_at"`
	RevokedAt *time.Time `json:"revoked_at,omitempty"`
}

// CreateAPIKeyInput is the body of APIKeys.Create. Name is required; Scope
// defaults to "full".
type CreateAPIKeyInput struct {
	Name  string `json:"name"`
	Scope string `json:"scope,omitempty"`
}

// CreatedAPIKey is the one-time result of APIKeys.Create — Key is the raw secret
// and is shown only here, never again.
type CreatedAPIKey struct {
	ID      string `json:"id"`
	Key     string `json:"key"`
	Prefix  string `json:"prefix"`
	Scope   string `json:"scope"`
	Warning string `json:"warning"`
}

// List returns all API keys for the tenant.
func (s *APIKeysService) List(ctx context.Context) ([]APIKey, error) {
	var env struct {
		APIKeys []APIKey `json:"api_keys"`
	}
	err := s.t.Get(ctx, "/v1/api-keys", transport.RequestOptions{}, &env)
	return env.APIKeys, err
}

// Create generates a new scoped API key. The raw key in the result is returned
// only once — store it securely.
func (s *APIKeysService) Create(ctx context.Context, in CreateAPIKeyInput) (*CreatedAPIKey, error) {
	if err := validation.Required("name", in.Name); err != nil {
		return nil, err
	}
	var out CreatedAPIKey
	err := s.t.Post(ctx, "/v1/api-keys", in, &out)
	return &out, err
}

// Revoke immediately revokes an API key.
func (s *APIKeysService) Revoke(ctx context.Context, id string) error {
	if err := validation.Required("id", id); err != nil {
		return err
	}
	return s.t.Delete(ctx, "/v1/api-keys/"+url.PathEscape(id), nil)
}
