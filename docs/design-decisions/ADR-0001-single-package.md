# ADR-0001: Single package, file-per-resource

**Status:** Accepted

## Context

The SDK wraps ~13 resource groups across ~70 methods. Before the first release,
the folder structure came under review: should each resource be its own
importable Go package (`qeetnotify/subscribers`, `qeetnotify/events`, ...), or
should everything stay in one package?

## Decision

One package (`qeetnotify`), one file per resource — splitting a large resource's
types into a `_models.go` companion (as `subscribers.go` /
`subscribers_models.go` do) once it grows.

## Why

- **No import cycles.** A root `Client` aggregator needs to reference every
  resource. If each resource were its own package, the root package would import
  all of them — and none of them could import the root package back (for the
  `Config`/`Error` types) without a cycle. The workaround (push shared types into
  `internal/` and re-export via type aliases) is exactly the layering this SDK
  already does *within* one package for HTTP machinery — doing it *again* at the
  public-package boundary for zero additional benefit isn't worth the complexity.
- **Sibling precedent.** The `qeet-id-go` SDK covers a much larger surface (~40
  resources) in one flat package; matching that keeps the two SDKs' shapes
  learnable together.
- **No consumer benefit foregone.** Nothing about per-resource packages gives a
  caller anything they don't already get from `client.Subscribers.Get(...)`.

## Rejected alternative: package-per-resource

Splitting each resource into its own package (the Clerk-v2 Go style) with no
aggregate client lets callers import only what they use, at the cost of more
import statements for multi-resource code and the cycle-avoidance machinery
above. The trade-off doesn't pay off at this surface size.
