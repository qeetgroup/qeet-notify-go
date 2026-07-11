package qeetnotify

import (
	"context"
	"iter"
	"net/url"
	"strconv"

	"github.com/qeetgroup/qeet-notify-go/internal/pagination"
	"github.com/qeetgroup/qeet-notify-go/internal/transport"
	"github.com/qeetgroup/qeet-notify-go/internal/validation"
)

// SubscribersService manages recipients — their profiles, channel preferences,
// push devices, and DPDP consent ledger.
type SubscribersService struct{ t *transport.Transport }

// List returns one page of (non-deleted) subscribers.
func (s *SubscribersService) List(ctx context.Context, params ListParams) (*SubscriberPage, error) {
	q := url.Values{}
	if params.Limit > 0 {
		q.Set("limit", strconv.Itoa(params.Limit))
	}
	if params.Offset > 0 {
		q.Set("offset", strconv.Itoa(params.Offset))
	}
	var env struct {
		Subscribers []Subscriber `json:"subscribers"`
		Total       int64        `json:"total"`
	}
	if err := s.t.Get(ctx, "/v1/subscribers", transport.RequestOptions{Query: q}, &env); err != nil {
		return nil, err
	}
	return &SubscriberPage{Data: env.Subscribers, Total: env.Total}, nil
}

// All iterates every subscriber across pages (Go 1.23+ range-over-func).
func (s *SubscribersService) All(ctx context.Context, params ListParams) iter.Seq2[Subscriber, error] {
	size := params.Limit
	if size <= 0 {
		size = defaultPageSize
	}
	return pagination.Paginate(ctx, size, params.Offset, func(ctx context.Context, limit, offset int) ([]Subscriber, error) {
		page, err := s.List(ctx, ListParams{Limit: limit, Offset: offset})
		if err != nil {
			return nil, err
		}
		return page.Data, nil
	})
}

// Create adds a subscriber and returns its new ID.
func (s *SubscribersService) Create(ctx context.Context, in CreateSubscriberInput) (string, error) {
	if err := validation.Required("external_id", in.ExternalID); err != nil {
		return "", err
	}
	var out struct {
		ID string `json:"id"`
	}
	err := s.t.Post(ctx, "/v1/subscribers", in, &out)
	return out.ID, err
}

// Get returns a single subscriber by ID.
func (s *SubscribersService) Get(ctx context.Context, id string) (*Subscriber, error) {
	if err := validation.Required("id", id); err != nil {
		return nil, err
	}
	var out Subscriber
	err := s.t.Get(ctx, "/v1/subscribers/"+url.PathEscape(id), transport.RequestOptions{}, &out)
	return &out, err
}

// Update edits a subscriber's locale, timezone, or metadata.
func (s *SubscribersService) Update(ctx context.Context, id string, in UpdateSubscriberInput) error {
	if err := validation.Required("id", id); err != nil {
		return err
	}
	return s.t.Put(ctx, "/v1/subscribers/"+url.PathEscape(id), in, nil)
}

// Delete performs a DPDP right-to-erasure: PII is hard-deleted and the record
// is tombstoned. Irreversible.
func (s *SubscribersService) Delete(ctx context.Context, id string) error {
	if err := validation.Required("id", id); err != nil {
		return err
	}
	return s.t.Delete(ctx, "/v1/subscribers/"+url.PathEscape(id), nil)
}

// GetPreferences returns a subscriber's channel+category opt-in matrix.
func (s *SubscribersService) GetPreferences(ctx context.Context, id string) ([]Preference, error) {
	if err := validation.Required("id", id); err != nil {
		return nil, err
	}
	var env struct {
		Preferences []Preference `json:"preferences"`
	}
	err := s.t.Get(ctx, "/v1/subscribers/"+url.PathEscape(id)+"/preferences", transport.RequestOptions{}, &env)
	return env.Preferences, err
}

// UpdatePreferences sets opt-in/out for one or more channel+category pairs. Each
// change is also appended to the consent ledger by the backend.
func (s *SubscribersService) UpdatePreferences(ctx context.Context, id string, prefs []Preference) error {
	if err := validation.Required("id", id); err != nil {
		return err
	}
	body := map[string]any{"preferences": prefs}
	return s.t.Put(ctx, "/v1/subscribers/"+url.PathEscape(id)+"/preferences", body, nil)
}

// ExportData serves a DPDP data-subject access/export request: the decrypted
// profile, current preference matrix, and full consent history.
func (s *SubscribersService) ExportData(ctx context.Context, id string) (*SubscriberData, error) {
	if err := validation.Required("id", id); err != nil {
		return nil, err
	}
	var out SubscriberData
	err := s.t.Get(ctx, "/v1/subscribers/"+url.PathEscape(id)+"/data", transport.RequestOptions{}, &out)
	return &out, err
}

// ListDevices returns a subscriber's registered push tokens.
func (s *SubscribersService) ListDevices(ctx context.Context, id string) ([]Device, error) {
	if err := validation.Required("id", id); err != nil {
		return nil, err
	}
	var env struct {
		Devices []Device `json:"devices"`
	}
	err := s.t.Get(ctx, "/v1/subscribers/"+url.PathEscape(id)+"/devices", transport.RequestOptions{}, &env)
	return env.Devices, err
}

// RegisterDevice adds or refreshes a push token on a subscriber (de-duplicated
// by token value).
func (s *SubscribersService) RegisterDevice(ctx context.Context, id string, in RegisterDeviceInput) error {
	if err := validation.Required("id", id); err != nil {
		return err
	}
	if err := validation.Required("token", in.Token); err != nil {
		return err
	}
	return s.t.Post(ctx, "/v1/subscribers/"+url.PathEscape(id)+"/devices", in, nil)
}

// UnregisterDevice removes a push token (by token value) from a subscriber.
func (s *SubscribersService) UnregisterDevice(ctx context.Context, id, token string) error {
	if err := validation.Required("id", id); err != nil {
		return err
	}
	if err := validation.Required("token", token); err != nil {
		return err
	}
	return s.t.Delete(ctx, "/v1/subscribers/"+url.PathEscape(id)+"/devices/"+url.PathEscape(token), nil)
}

// ListConsent returns a subscriber's append-only consent trail, newest first.
func (s *SubscribersService) ListConsent(ctx context.Context, id string) ([]Consent, error) {
	if err := validation.Required("id", id); err != nil {
		return nil, err
	}
	var env struct {
		Consent []Consent `json:"consent"`
	}
	err := s.t.Get(ctx, "/v1/subscribers/"+url.PathEscape(id)+"/consent", transport.RequestOptions{}, &env)
	return env.Consent, err
}

// RecordConsent appends a consent change to the ledger and mirrors it into the
// preference matrix. Channel and OptedIn are required.
func (s *SubscribersService) RecordConsent(ctx context.Context, id string, in RecordConsentInput) error {
	if err := validation.Required("id", id); err != nil {
		return err
	}
	if err := validation.Required("channel", in.Channel); err != nil {
		return err
	}
	if in.OptedIn == nil {
		return validation.Required("opted_in", "")
	}
	return s.t.Post(ctx, "/v1/subscribers/"+url.PathEscape(id)+"/consent", in, nil)
}
