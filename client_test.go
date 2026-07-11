package qeetnotify_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	qn "github.com/qeetgroup/qeet-notify-go"
)

func TestClientInjectsAPIKeyAndUserAgent(t *testing.T) {
	var gotKey, gotUA string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotKey = r.Header.Get("X-Qeet-Api-Key")
		gotUA = r.Header.Get("User-Agent")
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	client := qn.New(qn.Config{APIKey: "qn_live_abc", BaseURL: srv.URL, UserAgent: "myapp/1.0"})
	if _, err := client.Analytics.Delivery(context.Background()); err != nil {
		t.Fatalf("Delivery: %v", err)
	}
	if gotKey != "qn_live_abc" {
		t.Errorf("X-Qeet-Api-Key = %q, want qn_live_abc", gotKey)
	}
	if !strings.HasPrefix(gotUA, "myapp/1.0 qeet-notify-go/") {
		t.Errorf("User-Agent = %q, want prefix 'myapp/1.0 qeet-notify-go/'", gotUA)
	}
}

func TestClientTrimsBaseURLAndParsesFlatError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/subscribers/sub_1" {
			t.Errorf("path = %q, want /v1/subscribers/sub_1 (base URL should be trimmed of trailing slash)", r.URL.Path)
		}
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
	}))
	defer srv.Close()

	// A trailing slash on BaseURL must be trimmed so paths don't double up.
	client := qn.New(qn.Config{APIKey: "qn_live_abc", BaseURL: srv.URL + "/"})
	_, err := client.Subscribers.Get(context.Background(), "sub_1")
	if err == nil {
		t.Fatal("expected an error")
	}
	var e *qn.Error
	if !errors.As(err, &e) {
		t.Fatalf("want *qeetnotify.Error, got %T", err)
	}
	if !e.IsNotFound() {
		t.Errorf("IsNotFound() = false, status = %d", e.Status)
	}
	if e.Message != "not found" {
		t.Errorf("Message = %q, want 'not found'", e.Message)
	}
}
