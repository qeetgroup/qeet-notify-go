package qeetnotify_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	qn "github.com/qeetgroup/qeet-notify-go"
)

func TestEventsTriggerBodyAndAutoIdempotency(t *testing.T) {
	var body map[string]any
	var idemKey string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&body)
		idemKey = r.Header.Get("Idempotency-Key")
		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte(`{"status":"accepted"}`))
	}))
	defer srv.Close()

	client := qn.New(qn.Config{APIKey: "qn_live_test", BaseURL: srv.URL})
	res, err := client.Events.Trigger(context.Background(), qn.TriggerEventInput{
		Event:        "user.welcome",
		SubscriberID: "usr_1",
		Payload:      map[string]any{"name": "Sai"},
	})
	if err != nil {
		t.Fatalf("Trigger: %v", err)
	}
	if res.Status != "accepted" {
		t.Errorf("Status = %q, want accepted", res.Status)
	}
	if body["event"] != "user.welcome" || body["subscriber_id"] != "usr_1" {
		t.Errorf("body = %v, want event/subscriber_id set", body)
	}
	payload, _ := body["payload"].(map[string]any)
	if payload["name"] != "Sai" {
		t.Errorf("payload.name = %v, want Sai", payload["name"])
	}
	if idemKey == "" {
		t.Error("Idempotency-Key header was empty, want an auto-generated key")
	}
}

func TestEventsTriggerRequiresEventAndSubscriber(t *testing.T) {
	client := qn.New(qn.Config{APIKey: "qn_live_test", BaseURL: "http://example.invalid"})
	if _, err := client.Events.Trigger(context.Background(), qn.TriggerEventInput{SubscriberID: "usr_1"}); err == nil {
		t.Error("want error for missing event")
	}
	if _, err := client.Events.Trigger(context.Background(), qn.TriggerEventInput{Event: "x"}); err == nil {
		t.Error("want error for missing subscriber_id")
	}
}

func TestEventsTriggerReusesIdempotencyKeyAcrossRetries(t *testing.T) {
	var mu sync.Mutex
	var keys []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		n := len(keys)
		keys = append(keys, r.Header.Get("Idempotency-Key"))
		mu.Unlock()
		if n == 0 {
			// First attempt fails with a retryable 5xx.
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"error":"try again"}`))
			return
		}
		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte(`{"status":"accepted"}`))
	}))
	defer srv.Close()

	client := qn.New(qn.Config{APIKey: "qn_live_test", BaseURL: srv.URL})
	if _, err := client.Events.Trigger(context.Background(), qn.TriggerEventInput{
		Event: "user.welcome", SubscriberID: "usr_1",
	}, qn.WithIdempotencyKey("fixed-key")); err != nil {
		t.Fatalf("Trigger: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(keys) != 2 {
		t.Fatalf("got %d attempts, want 2 (one retry): %v", len(keys), keys)
	}
	if keys[0] != "fixed-key" || keys[1] != "fixed-key" {
		t.Errorf("keys = %v, want both 'fixed-key' (idempotency key must be reused on retry)", keys)
	}
}
