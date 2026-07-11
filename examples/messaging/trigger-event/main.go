// Command trigger-event fires a Qeet Notify event for a subscriber — the core
// send path. Run with QEETNOTIFY_API_KEY set (and optionally QEETNOTIFY_BASE_URL
// pointing at a dev/staging server).
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	qn "github.com/qeetgroup/qeet-notify-go"
)

func main() {
	client := qn.New(qn.Config{
		APIKey:  os.Getenv("QEETNOTIFY_API_KEY"),
		BaseURL: os.Getenv("QEETNOTIFY_BASE_URL"), // empty → production default
	})

	// The SDK auto-generates an Idempotency-Key and reuses it across its own
	// retries; pass qn.WithIdempotencyKey(...) to pin your own for end-to-end
	// safe retries.
	res, err := client.Events.Trigger(context.Background(), qn.TriggerEventInput{
		Event:        "user.welcome",
		SubscriberID: "usr_123",
		Payload:      map[string]any{"name": "Sai", "plan": "pro"},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("event", res.Status) // "accepted"
}
