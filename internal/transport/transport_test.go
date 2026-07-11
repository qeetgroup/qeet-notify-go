package transport

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestDoRetriesOn429(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&calls, 1) == 1 {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"error":"slow down"}`))
			return
		}
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	tr := New(Options{APIKey: "qn_live_test", BaseURL: srv.URL})
	var out struct {
		OK bool `json:"ok"`
	}
	if err := tr.Get(context.Background(), "/v1/ping", RequestOptions{}, &out); err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got := atomic.LoadInt32(&calls); got != 2 {
		t.Errorf("calls = %d, want 2 (one retry)", got)
	}
	if !out.OK {
		t.Error("out.OK = false, want true")
	}
}

func TestDoDoesNotRetryNonIdempotent5xx(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte(`{"error":"upstream down"}`))
	}))
	defer srv.Close()

	tr := New(Options{APIKey: "qn_live_test", BaseURL: srv.URL})
	// A plain POST (not idempotent) must not be retried on a 5xx.
	err := tr.Post(context.Background(), "/v1/events", map[string]any{"event": "x"}, nil)
	if err == nil {
		t.Fatal("want error")
	}
	if got := atomic.LoadInt32(&calls); got != 1 {
		t.Errorf("calls = %d, want 1 (no retry on non-idempotent 5xx)", got)
	}
}

func TestDoParsesFlatErrorEnvelope(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"error":"scope read cannot POST","code":"forbidden_scope"}`))
	}))
	defer srv.Close()

	tr := New(Options{APIKey: "qn_live_test", BaseURL: srv.URL})
	err := tr.Post(context.Background(), "/v1/events", map[string]any{"event": "x"}, nil)
	if err == nil {
		t.Fatal("want error")
	}
	e, ok := err.(*Error)
	if !ok {
		t.Fatalf("want *Error, got %T", err)
	}
	if e.Status != 403 || e.Code != "forbidden_scope" || e.Message != "scope read cannot POST" {
		t.Errorf("got %+v, want {403 forbidden_scope 'scope read cannot POST'}", e)
	}
	if !e.IsForbidden() {
		t.Error("IsForbidden() = false")
	}
}

func TestDoParsesNonJSONErrorBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "missing X-Qeet-Api-Key", http.StatusUnauthorized) // text/plain body
	}))
	defer srv.Close()

	tr := New(Options{APIKey: "", BaseURL: srv.URL})
	err := tr.Get(context.Background(), "/v1/subscribers", RequestOptions{}, nil)
	e, ok := err.(*Error)
	if !ok {
		t.Fatalf("want *Error, got %T: %v", err, err)
	}
	if e.Status != 401 || e.Message != "missing X-Qeet-Api-Key" {
		t.Errorf("got %+v, want a 401 with the raw text as message", e)
	}
}

func TestHeadersReservedWinAndPerRequestApplied(t *testing.T) {
	var h http.Header
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h = r.Header.Clone()
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	tr := New(Options{
		APIKey:  "qn_live_secret",
		BaseURL: srv.URL,
		// A caller-supplied Accept must NOT override the reserved header.
		Headers: http.Header{"X-Trace-Id": {"trace-1"}, "Accept": {"text/plain"}},
	})
	err := tr.Do(context.Background(), http.MethodPost, "/v1/events", RequestOptions{
		Body:    map[string]any{"event": "x"},
		Headers: http.Header{"Idempotency-Key": {"idem-1"}},
	}, nil)
	if err != nil {
		t.Fatalf("Do: %v", err)
	}
	if got := h.Get("X-Qeet-Api-Key"); got != "qn_live_secret" {
		t.Errorf("X-Qeet-Api-Key = %q, want qn_live_secret", got)
	}
	if got := h.Get("X-Trace-Id"); got != "trace-1" {
		t.Errorf("X-Trace-Id = %q, want trace-1", got)
	}
	if got := h.Get("Idempotency-Key"); got != "idem-1" {
		t.Errorf("Idempotency-Key = %q, want idem-1", got)
	}
	if got := h.Get("Accept"); got != "application/json" {
		t.Errorf("Accept = %q, want application/json (reserved header must win)", got)
	}
}
