# Future work

Surfaces the Qeet Notify backend exposes (or plans to) that this SDK doesn't
cover yet, plus SDK-side ergonomics on the roadmap. Tracked here so the gaps are
explicit rather than surprising.

## Not yet wrapped

- **In-app / SSE stream.** The real-time in-app inbox runs on a separate,
  currently unauthenticated server (`:8082`):
  `GET /v1/tenants/{tenantID}/subscribers/{subscriberID}/stream` (SSE),
  a last-50 notifications feed, and a mark-read `PATCH`. Streaming belongs more
  naturally in the browser/React SDK; a thin Go stream client could follow once
  the endpoint gains subscriber-token auth.
- **Inbound-only endpoints.** `GET /v1/unsubscribe` (one-click unsubscribe) and
  `POST /v1/webhooks/email/{provider}` (SES/Resend bounce callbacks) are received
  *by* the platform, not called by an API client — intentionally out of scope for
  a client SDK.

## Roadmap (SDK-side)

- **Sandbox / test mode.** A dedicated test key or `X-Qeet-Test` mode so
  integration tests can exercise `Trigger` without real sends, once the backend
  offers one.
- **Richer analytics.** `Analytics.Delivery` currently returns a single funnel
  total; expose channel/date-bucketed series when the backend's TimescaleDB
  queries are surfaced through the API.
- **Typed workflow steps.** `Workflow.Steps` is an opaque `[]map[string]any`
  today (the DAG schema is still evolving). Add typed step builders once the step
  contract stabilizes.

## Companion SDKs

- `qeet-notify-node` (`@qeet-notify/node`) — the TypeScript server SDK.
- `qeet-notify-react` (`@qeet-notify/react`) — hooks/components for the in-app
  inbox and SSE stream.

Both are separate repos under `qeet-sdks/`, following the same conventions as
their `qeet-id-*` counterparts.
