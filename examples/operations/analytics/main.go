// Command analytics prints the tenant's delivery funnel and walks the audit
// trail with the auto-paginating All iterator.
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	qn "github.com/qeetgroup/qeet-notify-go"
)

func main() {
	client := qn.New(qn.Config{APIKey: os.Getenv("QEETNOTIFY_API_KEY"), BaseURL: os.Getenv("QEETNOTIFY_BASE_URL")})
	ctx := context.Background()

	totals, err := client.Analytics.Delivery(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("queued=%d sent=%d delivered=%d failed=%d opened=%d\n",
		totals.Queued, totals.Sent, totals.Delivered, totals.Failed, totals.Opened)

	for entry, err := range client.AuditLogs.All(ctx, qn.AuditLogListParams{ListParams: qn.ListParams{Limit: 100}}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(entry.OccurredAt.Format("2006-01-02 15:04"), entry.Action, entry.ResourceType)
	}
}
