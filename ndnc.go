package qeetnotify

import (
	"context"
	"net/url"
	"strconv"
	"time"

	"github.com/qeetgroup/qeet-notify-go/internal/transport"
	"github.com/qeetgroup/qeet-notify-go/internal/validation"
)

// NDNCService queries and manages the national Do-Not-Call (DND) registry.
// Entries are national reference data (not tenant-scoped) — a listed number is
// suppressed for every sender. Only SHA-256 phone hashes are stored.
type NDNCService struct{ t *transport.Transport }

// NDNCEntry is one DND registry row (hash only).
type NDNCEntry struct {
	PhoneHash string    `json:"phone_hash"`
	Category  string    `json:"category"`
	Source    string    `json:"source"`
	CreatedAt time.Time `json:"created_at"`
}

// List returns registered DND entries, newest first (limit defaults to 100 on
// the backend, max 500; pass 0 to use the default).
func (s *NDNCService) List(ctx context.Context, limit int) ([]NDNCEntry, error) {
	q := url.Values{}
	if limit > 0 {
		q.Set("limit", strconv.Itoa(limit))
	}
	var env struct {
		NDNC []NDNCEntry `json:"ndnc"`
	}
	err := s.t.Get(ctx, "/v1/ndnc", transport.RequestOptions{Query: q}, &env)
	return env.NDNC, err
}

// Check reports whether phone is on the DND list for the given category (pass
// "" to check any category). Safe, read-only — useful before an SMS send.
func (s *NDNCService) Check(ctx context.Context, phone, category string) (bool, error) {
	if err := validation.Required("phone", phone); err != nil {
		return false, err
	}
	q := url.Values{"phone": {phone}}
	if category != "" {
		q.Set("category", category)
	}
	var out struct {
		Registered bool `json:"registered"`
	}
	err := s.t.Get(ctx, "/v1/ndnc/check", transport.RequestOptions{Query: q}, &out)
	return out.Registered, err
}

// Register adds a phone to the national DND list (category defaults to "all").
// Idempotent. Note: this is national data — it suppresses promotional SMS for
// every tenant, matching TRAI DND semantics.
func (s *NDNCService) Register(ctx context.Context, phone, category string) error {
	if err := validation.Required("phone", phone); err != nil {
		return err
	}
	body := map[string]any{"phone": phone}
	if category != "" {
		body["category"] = category
	}
	return s.t.Post(ctx, "/v1/ndnc", body, nil)
}
