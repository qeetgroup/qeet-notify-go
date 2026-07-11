package qeetnotify

import (
	"context"
	"iter"
	"net/url"
	"strconv"
	"time"

	"github.com/qeetgroup/qeet-notify-go/internal/pagination"
	"github.com/qeetgroup/qeet-notify-go/internal/transport"
)

// AuditLogsService reads the tenant's audit trail.
type AuditLogsService struct{ t *transport.Transport }

// AuditLog is one audit-trail entry.
type AuditLog struct {
	ID           string         `json:"id"`
	ActorType    string         `json:"actor_type"`
	ActorID      string         `json:"actor_id"`
	Action       string         `json:"action"`
	ResourceType string         `json:"resource_type"`
	ResourceID   *string        `json:"resource_id,omitempty"`
	OldValue     map[string]any `json:"old_value,omitempty"`
	NewValue     map[string]any `json:"new_value,omitempty"`
	IPAddress    *string        `json:"ip_address,omitempty"`
	OccurredAt   time.Time      `json:"occurred_at"`
}

// AuditLogListParams narrows an AuditLogs.List call. All fields optional; From
// and To are inclusive time bounds (zero values are omitted).
type AuditLogListParams struct {
	ListParams
	Action       string
	ResourceType string
	ActorID      string
	From         time.Time
	To           time.Time
}

// AuditLogPage is one page of an AuditLogs.List call.
type AuditLogPage struct {
	Data  []AuditLog
	Total int64
}

func (p AuditLogListParams) query() url.Values {
	q := url.Values{}
	if p.Limit > 0 {
		q.Set("limit", strconv.Itoa(p.Limit))
	}
	if p.Offset > 0 {
		q.Set("offset", strconv.Itoa(p.Offset))
	}
	if p.Action != "" {
		q.Set("action", p.Action)
	}
	if p.ResourceType != "" {
		q.Set("resource_type", p.ResourceType)
	}
	if p.ActorID != "" {
		q.Set("actor_id", p.ActorID)
	}
	if !p.From.IsZero() {
		q.Set("from", p.From.UTC().Format(time.RFC3339))
	}
	if !p.To.IsZero() {
		q.Set("to", p.To.UTC().Format(time.RFC3339))
	}
	return q
}

// List returns one page of audit-log entries, newest first.
func (s *AuditLogsService) List(ctx context.Context, params AuditLogListParams) (*AuditLogPage, error) {
	var env struct {
		Logs  []AuditLog `json:"logs"`
		Total int64      `json:"total"`
	}
	if err := s.t.Get(ctx, "/v1/audit-logs", transport.RequestOptions{Query: params.query()}, &env); err != nil {
		return nil, err
	}
	return &AuditLogPage{Data: env.Logs, Total: env.Total}, nil
}

// All iterates every matching audit-log entry across pages (Go 1.23+
// range-over-func).
func (s *AuditLogsService) All(ctx context.Context, params AuditLogListParams) iter.Seq2[AuditLog, error] {
	size := params.Limit
	if size <= 0 {
		size = defaultPageSize
	}
	return pagination.Paginate(ctx, size, params.Offset, func(ctx context.Context, limit, offset int) ([]AuditLog, error) {
		p := params
		p.Limit, p.Offset = limit, offset
		page, err := s.List(ctx, p)
		if err != nil {
			return nil, err
		}
		return page.Data, nil
	})
}
