# Changelog

All notable changes to the Qeet Notify Go SDK are documented here. The format
follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the
project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.1.0] — 2026-07-12

Initial release.

### Added

**Client**
- `qeetnotify.New(qeetnotify.Config{...})` — one client, every resource a
  `*XService` field directly on `Client` (comment-banner grouped in
  `client.go`: Messaging / Subscribers / Deliverability / Operations — no
  nesting).
- `Config`: `APIKey`, `BaseURL`, `HTTPClient`, `Timeout`, `MaxRetries`,
  `Headers` (`http.Header`), `UserAgent`, `Logger`.
- Authenticates with the `X-Qeet-Api-Key` header; default base URL
  `https://notify.api.qeet.in`.
- Zero third-party dependencies — standard library only.

**Messaging** — `Events` (idempotency-aware `Trigger` — an Idempotency-Key is
auto-generated and reused across retries, overridable with
`WithIdempotencyKey`), `Templates` (CRUD, publish, auto-pagination),
`Workflows` (CRUD, activate/pause, list runs, auto-pagination), `Notifications`
(read-only delivery log: list with subscriber/channel/status filters + get with
delivery-event history).

**Subscribers** — `Subscribers` (CRUD + auto-pagination, preferences
get/update, DPDP data export, push-device register/list/unregister, consent
ledger list/append).

**Deliverability** — `Providers` (CRUD), `Suppressions` (list/create/delete),
`DLT` (India TRAI DLT template register/list/update/delete), `NDNC` (national
DND list/check/register), `DLQ` (dead-letter list/get/redrive/discard). Plus
outbound-webhook HMAC-SHA256 verification via `VerifyWebhookSignature` /
`ConstructEvent` / `ConstructEventFromRequest` (keyed off `X-Qeet-Signature-256`).

**Operations** — `APIKeys` (create returns the raw key once, list, revoke),
`Analytics` (delivery funnel totals), `AuditLogs` (filterable, auto-pagination).

**Cross-cutting**
- Auto-pagination: every listable resource has an `All(...)` method returning
  an `iter.Seq2[T, error]` (Go 1.23+ range-over-func) over offset/limit pages.
- Automatic retry with exponential backoff + jitter on `429`/`5xx` (idempotent
  requests only for `5xx`; a `Trigger` with an Idempotency-Key counts as
  idempotent).
- Typed `*qeetnotify.Error` with `Status`/`Code`/`Message`/`RequestID`/
  `RetryAfterSeconds` and `Is*` predicate helpers, parsed from Qeet Notify's
  flat `{"error":...,"code":...}` envelope.
- Optional per-request `Logger` observability hook — no logging dependency
  baked into the core.

### Notes

Every resource, path, and field shape in this release was verified directly
against the live Qeet Notify backend's chi route table and HTTP handlers — not
assumed from the OpenAPI spec. See
[docs/architecture/ARCHITECTURE.md](docs/architecture/ARCHITECTURE.md) for the
internal package layout and [docs/design-decisions/](docs/design-decisions/) for
the API-shape trade-offs (single package, offset pagination, idempotency by
default, flat error envelope).

[0.1.0]: https://github.com/qeetgroup/qeet-notify-go/releases/tag/v0.1.0
