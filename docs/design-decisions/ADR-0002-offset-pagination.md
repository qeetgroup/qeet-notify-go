# ADR-0002: Offset pagination with a short-page EOF signal

**Status:** Accepted

## Context

The `qeet-id-go` SDK (the house reference) paginates with opaque cursors
(`next_cursor`). Qeet Notify's list endpoints don't — they accept `?limit=` and
`?offset=` and return a page plus a `total`. Worse, `total` is inconsistent: for
subscribers, notifications, and audit logs it's a global `COUNT(*)`, but for
templates and workflows the handler sets it to the length of the *current page*.
The SDK's `All(...)` iterators need one paging strategy that's correct across
all of them.

## Decision

Walk pages by offset, and stop when a page comes back **shorter than the
requested `limit`** — the standard offset-pagination end-of-collection signal.
Do **not** use the `total` field to decide when to stop.

`internal/pagination.Paginate(ctx, pageSize, startOffset, fetch)` implements
this; each resource's `List` still returns `total` to the caller (in its
`*Page.Total`) for callers driving pages by hand.

## Why

- **Correct for both `total` shapes.** A short page is an unambiguous EOF whether
  `total` is a global count or a per-page length. Relying on
  `offset >= total` would terminate early on templates/workflows (whose `total`
  equals the page length) the moment a full page came back.
- **Cost:** for a collection whose size is an exact multiple of the page size,
  one extra request returns an empty page before paging stops. That's the normal,
  accepted behavior of every offset paginator.

## Consequences

Each `List` decodes into a per-resource envelope struct (the JSON slice key
differs: `subscribers`, `workflows`, `dead_letters`, ...) rather than a single
generic `Envelope[T]`. That's a few extra lines per resource but keeps every
response typed to exactly what the backend sends.
