package transport

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/qeetgroup/qeet-notify-go/internal/constants"
)

// RequestOptions configures a single Do call.
type RequestOptions struct {
	Query url.Values
	Body  any

	// Headers are extra per-request headers (e.g. Idempotency-Key). They
	// override the client-wide Config.Headers but never the reserved
	// X-Qeet-Api-Key/Accept/Content-Type/User-Agent headers.
	Headers http.Header

	// RawBody, if non-nil, is sent verbatim with RawContentType instead of
	// JSON-marshaling Body. When set, Body is ignored.
	RawBody        []byte
	RawContentType string

	// Idempotent governs whether a 5xx is retried (GET/DELETE are; POST/PATCH
	// generally aren't, since the server may have already applied a mutation
	// before failing). 429 is always retried regardless of this flag. A POST
	// carrying an Idempotency-Key sets this true — the backend de-duplicates
	// the retry, so it's safe.
	Idempotent bool
}

// buildPayload resolves opts into the raw bytes to send and the Content-Type
// to send them with. RawBody takes precedence over Body.
func buildPayload(opts RequestOptions) (payload []byte, contentType string, err error) {
	if opts.RawBody != nil {
		return opts.RawBody, opts.RawContentType, nil
	}
	if opts.Body == nil {
		return nil, "", nil
	}
	b, err := json.Marshal(opts.Body)
	if err != nil {
		return nil, "", fmt.Errorf("qeetnotify: marshal request body: %w", err)
	}
	return b, "application/json", nil
}

// newRequest builds one attempt's *http.Request: URL with query, auth/UA/
// custom headers, and body if present. Client-wide headers are applied first,
// then per-request headers, then the reserved headers below always win.
func (t *Transport) newRequest(ctx context.Context, method, path string, opts RequestOptions, payload []byte, contentType string) (*http.Request, error) {
	u := t.baseURL + path
	if len(opts.Query) > 0 {
		u += "?" + opts.Query.Encode()
	}

	var body io.Reader
	if payload != nil {
		body = bytes.NewReader(payload)
	}
	req, err := http.NewRequestWithContext(ctx, method, u, body)
	if err != nil {
		return nil, fmt.Errorf("qeetnotify: build request: %w", err)
	}

	for k, vv := range t.headers {
		for _, v := range vv {
			req.Header.Add(k, v)
		}
	}
	for k, vv := range opts.Headers {
		req.Header.Del(k)
		for _, v := range vv {
			req.Header.Add(k, v)
		}
	}
	req.Header.Set(constants.HeaderAPIKey, t.apiKey)
	req.Header.Set(constants.HeaderAccept, "application/json")
	req.Header.Set(constants.HeaderUserAgent, t.userAgent)
	if contentType != "" {
		req.Header.Set(constants.HeaderContentType, contentType)
	}
	return req, nil
}
