// Command verify runs an HTTP server that verifies inbound Qeet Notify webhook
// deliveries (HMAC-SHA256 over the raw body) before trusting the payload. Set
// QEETNOTIFY_WEBHOOK_SECRET to the subscription's signing secret.
package main

import (
	"log"
	"net/http"
	"os"

	qn "github.com/qeetgroup/qeet-notify-go"
)

func main() {
	secret := os.Getenv("QEETNOTIFY_WEBHOOK_SECRET")

	http.HandleFunc("/webhooks/qeet", func(w http.ResponseWriter, r *http.Request) {
		// Always verify against the RAW request body — ConstructEventFromRequest
		// reads and verifies it for you.
		event, err := qn.ConstructEventFromRequest(r, secret)
		if err != nil {
			http.Error(w, "bad signature", http.StatusBadRequest)
			return
		}

		var payload map[string]any
		if err := event.Data(&payload); err != nil {
			http.Error(w, "bad payload", http.StatusBadRequest)
			return
		}
		log.Printf("verified webhook (ts=%s): %v", event.Timestamp, payload)
		w.WriteHeader(http.StatusOK)
	})

	log.Println("listening on :8090")
	log.Fatal(http.ListenAndServe(":8090", nil))
}
