package qeetnotify

import (
	"context"
	"net/url"
	"time"

	"github.com/qeetgroup/qeet-notify-go/internal/transport"
	"github.com/qeetgroup/qeet-notify-go/internal/validation"
)

// DLTService manages India TRAI DLT (Distributed Ledger Technology) template
// registrations — every outbound SMS body must match a registered template's
// regex.
type DLTService struct{ t *transport.Transport }

// DLTTemplate is a registered DLT template.
type DLTTemplate struct {
	ID            string         `json:"id"`
	Carrier       string         `json:"carrier"`
	Channel       string         `json:"channel"`
	TemplateIDExt string         `json:"template_id_ext"`
	TemplateName  string         `json:"template_name"`
	PeID          *string        `json:"pe_id,omitempty"`
	SenderID      *string        `json:"sender_id,omitempty"`
	Category      string         `json:"category"`
	BodyRegex     string         `json:"body_regex"`
	Status        string         `json:"status"`
	Metadata      map[string]any `json:"metadata,omitempty"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
}

// RegisterDLTTemplateInput is the body of DLT.Register. Carrier, TemplateIDExt,
// TemplateName, and BodyRegex are required. Channel defaults to "sms" and
// Category to "transactional".
type RegisterDLTTemplateInput struct {
	Carrier       string         `json:"carrier"`
	Channel       string         `json:"channel,omitempty"`
	TemplateIDExt string         `json:"template_id_ext"`
	TemplateName  string         `json:"template_name"`
	PeID          *string        `json:"pe_id,omitempty"`
	SenderID      *string        `json:"sender_id,omitempty"`
	Category      string         `json:"category,omitempty"`
	BodyRegex     string         `json:"body_regex"`
	Metadata      map[string]any `json:"metadata,omitempty"`
}

// UpdateDLTTemplateInput is the body of DLT.Update. Nil fields are left
// unchanged.
type UpdateDLTTemplateInput struct {
	Status   *string `json:"status,omitempty"`
	PeID     *string `json:"pe_id,omitempty"`
	SenderID *string `json:"sender_id,omitempty"`
}

// DLTListParams narrows a DLT.List call. All fields optional.
type DLTListParams struct {
	Channel string
	Carrier string
	Status  string
}

// List returns the tenant's registered DLT templates.
func (s *DLTService) List(ctx context.Context, params DLTListParams) ([]DLTTemplate, error) {
	q := url.Values{}
	if params.Channel != "" {
		q.Set("channel", params.Channel)
	}
	if params.Carrier != "" {
		q.Set("carrier", params.Carrier)
	}
	if params.Status != "" {
		q.Set("status", params.Status)
	}
	var env struct {
		DLTTemplates []DLTTemplate `json:"dlt_templates"`
	}
	err := s.t.Get(ctx, "/v1/dlt/templates", transport.RequestOptions{Query: q}, &env)
	return env.DLTTemplates, err
}

// Register creates a new DLT template registration (starts in status "pending")
// and returns its new ID.
func (s *DLTService) Register(ctx context.Context, in RegisterDLTTemplateInput) (string, error) {
	if err := validation.Required("carrier", in.Carrier); err != nil {
		return "", err
	}
	if err := validation.Required("template_id_ext", in.TemplateIDExt); err != nil {
		return "", err
	}
	if err := validation.Required("template_name", in.TemplateName); err != nil {
		return "", err
	}
	if err := validation.Required("body_regex", in.BodyRegex); err != nil {
		return "", err
	}
	var out struct {
		ID string `json:"id"`
	}
	err := s.t.Post(ctx, "/v1/dlt/templates", in, &out)
	return out.ID, err
}

// Update edits a DLT template's status, PE ID, or sender ID.
func (s *DLTService) Update(ctx context.Context, id string, in UpdateDLTTemplateInput) error {
	if err := validation.Required("id", id); err != nil {
		return err
	}
	return s.t.Put(ctx, "/v1/dlt/templates/"+url.PathEscape(id), in, nil)
}

// Delete removes a DLT template registration.
func (s *DLTService) Delete(ctx context.Context, id string) error {
	if err := validation.Required("id", id); err != nil {
		return err
	}
	return s.t.Delete(ctx, "/v1/dlt/templates/"+url.PathEscape(id), nil)
}
