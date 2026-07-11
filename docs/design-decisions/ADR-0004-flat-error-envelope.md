# ADR-0004: Parse Qeet Notify's flat error envelope

**Status:** Accepted

## Context

The `qeet-id-go` reference SDK parses a nested error body:
`{"error":{"code":"...","message":"..."}}`. Qeet Notify does not. Its handlers
return a **flat** shape — `{"error":"<message>","code":"<optional>"}` — and many
emit it via `http.Error`, which sets `Content-Type: text/plain` and appends a
trailing newline. Some failures (a proxy, a missing API key surfaced by
`http.Error` with a plain string) aren't JSON at all.

## Decision

`internal/transport.parseErrorBody` maps the response onto the same typed
`*qeetnotify.Error` (`Status`, `Code`, `Message`, `RequestID`,
`RetryAfterSeconds`) using Qeet Notify's flat shape:

- `error` → `Message`, `code` → `Code`.
- If the body isn't JSON (or has no `error` field), the trimmed raw body becomes
  the `Message`.
- If still empty, fall back to `request failed with status <n>`; a missing
  `code` falls back to `http_<status>`.

The public `Error` type, its `Is*` helpers, and the `RetryAfterSeconds` handling
are unchanged from the house design — only the body parsing differs.

## Why

- **Match the backend, not the reference SDK.** Copying qeet-id's nested parser
  would silently drop every Qeet Notify error message (the nested `error.message`
  path never matches), leaving callers with empty, useless errors.
- **Never lose a message.** Falling back to the raw bytes means even a
  non-JSON gateway error page produces a readable `*qeetnotify.Error` rather than
  a blank one.
