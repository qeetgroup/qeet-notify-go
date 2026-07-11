package qeetnotify

import (
	"context"

	"github.com/qeetgroup/qeet-notify-go/internal/transport"
)

// AnalyticsService reads aggregate delivery metrics for the tenant.
type AnalyticsService struct{ t *transport.Transport }

// DeliveryTotals is the aggregate delivery funnel for the tenant.
type DeliveryTotals struct {
	Queued    int64 `json:"queued"`
	Sent      int64 `json:"sent"`
	Delivered int64 `json:"delivered"`
	Failed    int64 `json:"failed"`
	Opened    int64 `json:"opened"`
}

// Delivery returns the tenant's aggregate delivery funnel totals.
func (s *AnalyticsService) Delivery(ctx context.Context) (*DeliveryTotals, error) {
	var out DeliveryTotals
	err := s.t.Get(ctx, "/v1/analytics/delivery", transport.RequestOptions{}, &out)
	return &out, err
}
