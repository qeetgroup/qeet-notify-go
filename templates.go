package qeetnotify

import (
	"context"
	"iter"
	"net/url"
	"strconv"
	"time"

	"github.com/qeetgroup/qeet-notify-go/internal/pagination"
	"github.com/qeetgroup/qeet-notify-go/internal/transport"
	"github.com/qeetgroup/qeet-notify-go/internal/validation"
)

// TemplatesService manages Handlebars notification templates (per channel and
// locale).
type TemplatesService struct{ t *transport.Transport }

// Template is a channel/locale-specific message template.
type Template struct {
	ID        string         `json:"id"`
	Name      string         `json:"name"`
	Channel   string         `json:"channel"`
	Locale    string         `json:"locale"`
	Subject   *string        `json:"subject,omitempty"`
	Body      string         `json:"body"`
	Metadata  map[string]any `json:"metadata,omitempty"`
	IsActive  bool           `json:"is_active"`
	Version   int            `json:"version"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}

// CreateTemplateInput is the body of Templates.Create. Name, Channel, and Body
// are required (Subject is required by the backend for the email channel).
type CreateTemplateInput struct {
	Name     string         `json:"name"`
	Channel  string         `json:"channel"`
	Locale   string         `json:"locale,omitempty"`
	Subject  *string        `json:"subject,omitempty"`
	Body     string         `json:"body"`
	Metadata map[string]any `json:"metadata,omitempty"`
}

// UpdateTemplateInput is the body of Templates.Update. Nil fields are left
// unchanged; any update bumps the template version.
type UpdateTemplateInput struct {
	Name     *string        `json:"name,omitempty"`
	Subject  *string        `json:"subject,omitempty"`
	Body     *string        `json:"body,omitempty"`
	Locale   *string        `json:"locale,omitempty"`
	Metadata map[string]any `json:"metadata,omitempty"`
	IsActive *bool          `json:"is_active,omitempty"`
}

// TemplateListParams narrows a Templates.List call. All fields optional.
type TemplateListParams struct {
	ListParams
	Channel string
}

// TemplatePage is one page of a Templates.List call.
type TemplatePage struct {
	Data  []Template
	Total int64
}

func (p TemplateListParams) query() url.Values {
	q := url.Values{}
	if p.Limit > 0 {
		q.Set("limit", strconv.Itoa(p.Limit))
	}
	if p.Offset > 0 {
		q.Set("offset", strconv.Itoa(p.Offset))
	}
	if p.Channel != "" {
		q.Set("channel", p.Channel)
	}
	return q
}

// List returns one page of templates.
func (s *TemplatesService) List(ctx context.Context, params TemplateListParams) (*TemplatePage, error) {
	var env struct {
		Templates []Template `json:"templates"`
		Total     int64      `json:"total"`
	}
	if err := s.t.Get(ctx, "/v1/templates", transport.RequestOptions{Query: params.query()}, &env); err != nil {
		return nil, err
	}
	return &TemplatePage{Data: env.Templates, Total: env.Total}, nil
}

// All iterates every template across pages (Go 1.23+ range-over-func).
func (s *TemplatesService) All(ctx context.Context, params TemplateListParams) iter.Seq2[Template, error] {
	size := params.Limit
	if size <= 0 {
		size = defaultPageSize
	}
	return pagination.Paginate(ctx, size, params.Offset, func(ctx context.Context, limit, offset int) ([]Template, error) {
		p := params
		p.Limit, p.Offset = limit, offset
		page, err := s.List(ctx, p)
		if err != nil {
			return nil, err
		}
		return page.Data, nil
	})
}

// Get returns a single template by ID.
func (s *TemplatesService) Get(ctx context.Context, id string) (*Template, error) {
	if err := validation.Required("id", id); err != nil {
		return nil, err
	}
	var out Template
	err := s.t.Get(ctx, "/v1/templates/"+url.PathEscape(id), transport.RequestOptions{}, &out)
	return &out, err
}

// Create adds a template and returns its new ID.
func (s *TemplatesService) Create(ctx context.Context, in CreateTemplateInput) (string, error) {
	var out struct {
		ID string `json:"id"`
	}
	err := s.t.Post(ctx, "/v1/templates", in, &out)
	return out.ID, err
}

// Update edits a template and returns the bumped version.
func (s *TemplatesService) Update(ctx context.Context, id string, in UpdateTemplateInput) (int, error) {
	if err := validation.Required("id", id); err != nil {
		return 0, err
	}
	var out struct {
		Version int `json:"version"`
	}
	err := s.t.Put(ctx, "/v1/templates/"+url.PathEscape(id), in, &out)
	return out.Version, err
}

// Delete soft-deletes a template (sets it inactive).
func (s *TemplatesService) Delete(ctx context.Context, id string) error {
	if err := validation.Required("id", id); err != nil {
		return err
	}
	return s.t.Delete(ctx, "/v1/templates/"+url.PathEscape(id), nil)
}

// Publish marks the current version published and returns that version number.
func (s *TemplatesService) Publish(ctx context.Context, id string) (int, error) {
	if err := validation.Required("id", id); err != nil {
		return 0, err
	}
	var out struct {
		PublishedVersion int `json:"published_version"`
	}
	err := s.t.Post(ctx, "/v1/templates/"+url.PathEscape(id)+"/publish", nil, &out)
	return out.PublishedVersion, err
}
