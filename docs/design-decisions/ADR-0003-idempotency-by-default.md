# ADR-0003: Idempotency by default on Events.Trigger

**Status:** Accepted

## Context

`POST /v1/events` is the core send path and the one high-frequency write. The
backend supports an `Idempotency-Key` header: it claims the key in Redis
(`SETNX`, 24h TTL), so a duplicate request with the same (tenant, key) replays
the original response instead of re-queuing the event. The platform's own
requirements state that SDK retries **must** reuse the idempotency key.

The SDK's transport already retries `429` and — for idempotent requests — `5xx`
with backoff. A naive `Trigger` that retried a `POST` without a stable key would
risk double-sending.

## Decision

- `Events.Trigger` generates a random `Idempotency-Key` (via `crypto/rand`, zero
  dependencies) for every call and attaches it, then marks the request
  idempotent so the transport's retry loop is allowed to retry it — safely,
  because every retry carries the *same* key.
- Callers can override the key with `qeetnotify.WithIdempotencyKey(key)` to make
  an outer, cross-process retry idempotent too (e.g. keyed off the domain event
  that triggered the send).
- If `crypto/rand` ever fails (practically never), `Trigger` sends without a key
  and does **not** mark the request idempotent — correctness over a retry.

## Why

- Makes the safe thing the default: a transient network blip on a welcome email
  never sends two.
- Keeps zero third-party dependencies — no UUID library, just `crypto/rand` +
  `encoding/hex`.

## Implementation note

The transport's `RequestOptions` gained a per-request `Headers http.Header`
field (applied after client-wide `Config.Headers`, before the reserved
`X-Qeet-Api-Key`/`Accept`/`Content-Type`/`User-Agent` headers) so the key rides
along on a single call without touching global config.
