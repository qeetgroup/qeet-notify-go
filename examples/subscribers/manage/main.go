// Command manage creates a subscriber, sets channel preferences, and lists
// every subscriber via the auto-paginating All iterator.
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

	id, err := client.Subscribers.Create(ctx, qn.CreateSubscriberInput{
		ExternalID: "user-42",
		Email:      "ada@example.com",
		Locale:     "en",
		Timezone:   "Asia/Kolkata",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("created subscriber", id)

	if err := client.Subscribers.UpdatePreferences(ctx, id, []qn.Preference{
		{Channel: "email", Category: "product_updates", IsOptedIn: true},
		{Channel: "sms", Category: "promotional", IsOptedIn: false},
	}); err != nil {
		log.Fatal(err)
	}

	for sub, err := range client.Subscribers.All(ctx, qn.ListParams{}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(sub.ID, sub.ExternalID, sub.Locale)
	}
}
