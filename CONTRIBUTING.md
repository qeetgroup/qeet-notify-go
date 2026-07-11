# Contributing

## Setup

```bash
git clone https://github.com/qeetgroup/qeet-notify-go
cd qeet-notify-go
make build test
```

Requires Go 1.23+ (the SDK uses `iter.Seq2` range-over-func iterators).

## Conventions

- **One package.** Every resource is a file at the repo root (`events.go`,
  `subscribers.go`, ...); a large resource splits its types into a `_models.go`
  companion (`subscribers_models.go`). See
  [docs/architecture/ARCHITECTURE.md](docs/architecture/ARCHITECTURE.md) for why
  this beats a package-per-resource split at this SDK's size.
- **Zero third-party dependencies.** Standard library only, in the public
  module. This is a deliberate constraint — see
  [docs/design-decisions/](docs/design-decisions/) before proposing a new
  dependency.
- **Every resource method takes `context.Context` first.**
- **Shared HTTP machinery lives in `internal/`** — never duplicate
  retry/backoff, error mapping, or pagination in a resource file; add to
  `internal/transport` or `internal/pagination` and call from there.
- **Match the backend, not the OpenAPI spec.** Qeet Notify's list envelopes
  differ per resource (`{"subscribers":[…],"total":N}`,
  `{"workflows":[…]}`, `{"dead_letters":[…]}`, …) and its error body is flat
  (`{"error":"…","code":"…"}`). Verify the real Go handler in the `qeet-notify`
  backend (`platform/api/handler/*.go`) before adding a typed response — the
  spec occasionally lags reality.

## Tests

Resource behavior is asserted against an `httptest.Server`, using the shared
helper in `internal/testutil`. Run:

```bash
make test          # go test -race ./...
```

## Adding a new resource

1. Add the file at the repo root, following an existing resource (e.g.
   `providers.go`) as a template: a `*XService struct{ t *transport.Transport }`,
   methods on it (each taking `ctx` first, validating path params with
   `validation.Required`), and request/response types.
2. Add the `*XService` field to `Client` in `client.go`, under the right
   comment banner (Messaging / Subscribers / Deliverability / Operations), and
   construct it in `New()`.
3. For list endpoints, decode into a per-resource envelope struct (the JSON key
   differs per resource) and add an `All(...)` iterator via
   `pagination.Paginate`.
4. Add a `_test.go` with method/path/body-shape assertions.
5. Update the resource table in `README.md` and the changelog.

## Reporting bugs

Open an issue with the exact method call, expected vs. actual behavior, and (if
applicable) the `RequestID` from the returned `*qeetnotify.Error`.
