package qeetnotify

import (
	"context"
	"encoding/json"
	"net/url"
	"strconv"
	"time"

	"github.com/qeetgroup/qeet-notify-go/internal/transport"
	"github.com/qeetgroup/qeet-notify-go/internal/validation"
)

// DLQService inspects and manages the dead-letter queue — jobs that exhausted
// their retries on a channel worker.
type DLQService struct{ t *transport.Transport }

// DeadLetter is one dead-lettered job. Payload is the original, unparsed job
// body (decode it with the shape appropriate to Channel/Subject).
type DeadLetter struct {
	ID         string          `json:"id"`
	Channel    string          `json:"channel"`
	Subject    string          `json:"subject"`
	Payload    json.RawMessage `json:"payload"`
	Error      *string         `json:"error,omitempty"`
	Attempts   int             `json:"attempts"`
	Status     string          `json:"status"`
	CreatedAt  time.Time       `json:"created_at"`
	ResolvedAt *time.Time      `json:"resolved_at,omitempty"`
}

// DLQListParams narrows a DLQ.List call. All fields optional (limit defaults to
// 50 on the backend, max 200).
type DLQListParams struct {
	Status  string
	Channel string
	Limit   int
}

// List returns dead-lettered jobs, newest first.
func (s *DLQService) List(ctx context.Context, params DLQListParams) ([]DeadLetter, error) {
	q := url.Values{}
	if params.Status != "" {
		q.Set("status", params.Status)
	}
	if params.Channel != "" {
		q.Set("channel", params.Channel)
	}
	if params.Limit > 0 {
		q.Set("limit", strconv.Itoa(params.Limit))
	}
	var env struct {
		DeadLetters []DeadLetter `json:"dead_letters"`
	}
	err := s.t.Get(ctx, "/v1/dlq", transport.RequestOptions{Query: q}, &env)
	return env.DeadLetters, err
}

// Get returns a single dead-lettered job.
func (s *DLQService) Get(ctx context.Context, id string) (*DeadLetter, error) {
	if err := validation.Required("id", id); err != nil {
		return nil, err
	}
	var out DeadLetter
	err := s.t.Get(ctx, "/v1/dlq/"+url.PathEscape(id), transport.RequestOptions{}, &out)
	return &out, err
}

// Redrive republishes a pending dead-lettered job back onto its original
// channel subject.
func (s *DLQService) Redrive(ctx context.Context, id string) error {
	if err := validation.Required("id", id); err != nil {
		return err
	}
	return s.t.Post(ctx, "/v1/dlq/"+url.PathEscape(id)+"/redrive", nil, nil)
}

// Discard marks a pending dead-lettered job discarded without redriving it.
func (s *DLQService) Discard(ctx context.Context, id string) error {
	if err := validation.Required("id", id); err != nil {
		return err
	}
	return s.t.Delete(ctx, "/v1/dlq/"+url.PathEscape(id), nil)
}
