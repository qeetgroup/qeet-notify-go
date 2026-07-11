# Architecture

## One package, many files

`qeet-notify-go` is a single Go package (`qeetnotify`) with one resource file
per bounded context at the repo root, each following the same shape:

```go
type SubscribersService struct{ t *transport.Transport }

func (s *SubscribersService) Get(ctx context.Context, id string) (*Subscriber, error) {
	if err := validation.Required("id", id); err != nil {
		return nil, err
	}
	var out Subscriber
	err := s.t.Get(ctx, "/v1/subscribers/"+url.PathEscape(id), transport.RequestOptions{}, &out)
	return &out, err
}
```

The largest resource splits its types into a companion (`subscribers.go` /
`subscribers_models.go`); the rest stay in one file. Every `*XService` is a
field directly on `Client` (`client.go`), grouped only by comment banners
(Messaging / Subscribers / Deliverability / Operations) — there's no nested
namespace type. `client.Events`, `client.Subscribers`, `client.DLT` are all one
field access away. See [ADR-0001](../design-decisions/ADR-0001-single-package.md).

## `internal/` layering

Even though the *public* API is one package, the *implementation* is split into
focused internal packages — each independently testable, none importable from
outside this module:

| Package | Owns |
|---|---|
| `internal/transport` | HTTP execution: `X-Qeet-Api-Key` header, retry/backoff, JSON (de)serialization, per-request headers, the concrete `Error` type |
| `internal/pagination` | The generic offset-walking `Paginate[T]` iterator every `All()` method calls |
| `internal/constants` | Default base URL/timeout/retries, header names |
| `internal/validation` | Fail-fast required-field/UUID checks |
| `internal/version` | The SDK version string |
| `internal/testutil` | Shared `httptest` server + request recorder for tests |

Root package files import these freely (one direction only — root → internal,
never the reverse), so there's no cycle risk despite the layering.

## The `Error` type alias

`errors.go` at the root is one line:

```go
type Error = transport.Error
```

This is a type *alias*, not a new type — `qeetnotify.Error` and
`transport.Error` are the same type at compile time. Every resource method
returns whatever `internal/transport` constructs, and callers write
`errors.As(err, &qeetnotify.Error{})` without ever knowing an `internal/`
package exists. See [ADR-0004](../design-decisions/ADR-0004-flat-error-envelope.md)
for how the flat Qeet Notify error body maps onto it.

## Offset pagination

Qeet Notify lists are offset/limit paginated (`?limit=&offset=`), not cursor
based. `internal/pagination.Paginate` walks pages until a page comes back
shorter than the requested size — the standard offset EOF signal, which is
robust whether the backend's `total` is a global count (subscribers,
notifications, audit logs) or just the current page length (templates,
workflows). Each `List` decodes into a per-resource envelope struct because the
JSON slice key differs by endpoint. See
[ADR-0002](../design-decisions/ADR-0002-offset-pagination.md).

## Idempotency-aware event sending

`Events.Trigger` is the one write path that retries on `5xx`. It's safe because
the SDK attaches an `Idempotency-Key` (auto-generated per call, or
caller-pinned via `WithIdempotencyKey`) and the backend de-duplicates on it for
24h — so a retried `POST /v1/events` can never double-send. The transport gained
a small per-request `Headers` field so the key rides along without touching
client-wide config. See
[ADR-0003](../design-decisions/ADR-0003-idempotency-by-default.md).

## Webhook verification bypasses the client

`VerifyWebhookSignature` / `ConstructEvent` / `ConstructEventFromRequest` are
package-level functions, not methods on a service — verifying an *inbound*
delivery has nothing to do with the outbound API-key transport. They recompute
HMAC-SHA256 over the raw body and compare in constant time against the
`X-Qeet-Signature-256` header.
