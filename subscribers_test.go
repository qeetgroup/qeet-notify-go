package qeetnotify_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	qn "github.com/qeetgroup/qeet-notify-go"
)

func TestSubscribersCreateAndGet(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v1/subscribers":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			if body["external_id"] != "u1" {
				t.Errorf("external_id = %v, want u1", body["external_id"])
			}
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id":"s1"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/subscribers/s1":
			_, _ = w.Write([]byte(`{"id":"s1","external_id":"u1","locale":"en","timezone":"UTC","is_deleted":false,"created_at":"2026-07-01T00:00:00Z","updated_at":"2026-07-01T00:00:00Z"}`))
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	client := qn.New(qn.Config{APIKey: "qn_live_test", BaseURL: srv.URL})
	ctx := context.Background()

	id, err := client.Subscribers.Create(ctx, qn.CreateSubscriberInput{ExternalID: "u1", Email: "a@b.com"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if id != "s1" {
		t.Errorf("Create id = %q, want s1", id)
	}

	sub, err := client.Subscribers.Get(ctx, "s1")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if sub.ExternalID != "u1" || sub.Locale != "en" {
		t.Errorf("Get = %+v, want external_id=u1 locale=en", sub)
	}
}

func TestSubscribersAllPaginates(t *testing.T) {
	subs := []map[string]any{
		{"id": "s1", "external_id": "u1", "locale": "en", "timezone": "UTC", "is_deleted": false, "created_at": "2026-07-01T00:00:00Z", "updated_at": "2026-07-01T00:00:00Z"},
		{"id": "s2", "external_id": "u2", "locale": "en", "timezone": "UTC", "is_deleted": false, "created_at": "2026-07-01T00:00:00Z", "updated_at": "2026-07-01T00:00:00Z"},
		{"id": "s3", "external_id": "u3", "locale": "en", "timezone": "UTC", "is_deleted": false, "created_at": "2026-07-01T00:00:00Z", "updated_at": "2026-07-01T00:00:00Z"},
	}
	var pages int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pages++
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		if limit == 0 {
			limit = 50
		}
		offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
		start := offset
		if start > len(subs) {
			start = len(subs)
		}
		end := offset + limit
		if end > len(subs) {
			end = len(subs)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"subscribers": subs[start:end],
			"total":       len(subs),
		})
	}))
	defer srv.Close()

	client := qn.New(qn.Config{APIKey: "qn_live_test", BaseURL: srv.URL})

	var got []string
	for sub, err := range client.Subscribers.All(context.Background(), qn.ListParams{Limit: 2}) {
		if err != nil {
			t.Fatalf("All: %v", err)
		}
		got = append(got, sub.ID)
	}
	if len(got) != 3 || got[0] != "s1" || got[2] != "s3" {
		t.Errorf("All yielded %v, want [s1 s2 s3]", got)
	}
	// pageSize 2 over 3 items → page[0:2] (full), page[2:3] (short) → 2 pages.
	if pages != 2 {
		t.Errorf("pages = %d, want 2", pages)
	}
}
