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

// NotificationsService reads the delivery log — a read-only record of every
// notification the platform has produced for the tenant.
type NotificationsService struct{ t *transport.Transport }

// Notification is one delivery-log entry.
type Notification struct {
	ID                string         `json:"id"`
	WorkflowRunID     *string        `json:"workflow_run_id,omitempty"`
	SubscriberID      string         `json:"subscriber_id"`
	Channel           string         `json:"channel"`
	TemplateID        *string        `json:"template_id,omitempty"`
	Status            string         `json:"status"`
	Provider          *string        `json:"provider,omitempty"`
	ProviderMessageID *string        `json:"provider_message_id,omitempty"`
	Content           map[string]any `json:"content,omitempty"`
	IsRead            bool           `json:"is_read"`
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
}

// DeliveryEvent is one provider-reported lifecycle event for a notification.
type DeliveryEvent struct {
	ID         string    `json:"id"`
	EventType  string    `json:"event_type"`
	Provider   string    `json:"provider"`
	OccurredAt time.Time `json:"occurred_at"`
}

// NotificationDetail is a notification plus its delivery-event history, as
// returned by Notifications.Get.
type NotificationDetail struct {
	Notification   Notification    `json:"notification"`
	DeliveryEvents []DeliveryEvent `json:"delivery_events"`
}

// NotificationListParams narrows a Notifications.List call. All fields optional.
type NotificationListParams struct {
	ListParams
	SubscriberID string
	Channel      string
	Status       string
}

// NotificationPage is one page of a Notifications.List call.
type NotificationPage struct {
	Data  []Notification
	Total int64
}

func (p NotificationListParams) query() url.Values {
	q := url.Values{}
	if p.Limit > 0 {
		q.Set("limit", strconv.Itoa(p.Limit))
	}
	if p.Offset > 0 {
		q.Set("offset", strconv.Itoa(p.Offset))
	}
	if p.SubscriberID != "" {
		q.Set("subscriber_id", p.SubscriberID)
	}
	if p.Channel != "" {
		q.Set("channel", p.Channel)
	}
	if p.Status != "" {
		q.Set("status", p.Status)
	}
	return q
}

// List returns one page of notifications.
func (s *NotificationsService) List(ctx context.Context, params NotificationListParams) (*NotificationPage, error) {
	var env struct {
		Notifications []Notification `json:"notifications"`
		Total         int64          `json:"total"`
	}
	if err := s.t.Get(ctx, "/v1/notifications", transport.RequestOptions{Query: params.query()}, &env); err != nil {
		return nil, err
	}
	return &NotificationPage{Data: env.Notifications, Total: env.Total}, nil
}

// All iterates every matching notification across pages (Go 1.23+
// range-over-func).
func (s *NotificationsService) All(ctx context.Context, params NotificationListParams) iter.Seq2[Notification, error] {
	size := params.Limit
	if size <= 0 {
		size = defaultPageSize
	}
	return pagination.Paginate(ctx, size, params.Offset, func(ctx context.Context, limit, offset int) ([]Notification, error) {
		p := params
		p.Limit, p.Offset = limit, offset
		page, err := s.List(ctx, p)
		if err != nil {
			return nil, err
		}
		return page.Data, nil
	})
}

// Get returns a single notification with its delivery-event history.
func (s *NotificationsService) Get(ctx context.Context, id string) (*NotificationDetail, error) {
	if err := validation.Required("id", id); err != nil {
		return nil, err
	}
	var out NotificationDetail
	err := s.t.Get(ctx, "/v1/notifications/"+url.PathEscape(id), transport.RequestOptions{}, &out)
	return &out, err
}
