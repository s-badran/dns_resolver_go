# dns_resolver_go

## Starting point

The initial version is a useful beginner-level in-memory DNS exercise: it has
records, a zone, a TTL cache, validation, CNAME cycle detection, resolution,
and a transfer operation. It shows good early instincts, including small
methods, returning errors, and injecting a clock into the cache.

Level 1 has since added focused tests and fixed the most immediate correctness
issues. This remains a prototype rather than a DNS service: the implementation
and demo are in one file, names are still case-sensitive map keys, and
validation does not check type-specific values or missing CNAME targets.

The goal is to improve this in deliberate, reviewable steps—not to turn it
into an expert-grade or production system all at once.

## Running the program and tests

Open a terminal in the project folder (the folder containing this README), then
run:

```sh
# Run all tests
GO111MODULE=off go test ./cmd/resolver

# Run tests with Go's race detector
GO111MODULE=off go test -race ./cmd/resolver

# Run static checks
GO111MODULE=off go vet ./cmd/resolver

# Run the example resolver
go run ./cmd/resolver/main.go
```

`GO111MODULE=off` is needed for the test and vet commands because this project
does not have a `go.mod` file yet. The tests are in
[`cmd/resolver/main_test.go`](cmd/resolver/main_test.go). To run one test, add
`-run` followed by its test name, for example:

```sh
GO111MODULE=off go test ./cmd/resolver -run TestCacheLookupEvictsExpiredEntry
```

## Improvement roadmap

Levels 2–4 are proposed, separately reviewable milestones; work on each will
begin only after approval.

### Level 1 — Make the existing behavior dependable (completed)

- Added focused Go tests for the current zone, validation, resolution, cache,
  CNAME-cycle, and transfer behavior.
- Fixed transfer failures so they leave the destination unchanged, made cache
  lookups and counts remove expired entries, and guarded expiration arithmetic
  against integer overflow.
- Made record formatting avoid duplicate trailing dots and validation errors
  deterministic; added explicit errors for nil zones in validation,
  resolution, and transfers.

**Lessons:** table-driven tests, testing edge cases, Go formatting and error
handling, and fixing behavior before adding features.

### Level 2 — Model DNS data more faithfully

- Define and consistently apply DNS-name normalization (case and trailing
  dots).
- Allow multiple records at one owner name, distinguished by record type,
  rather than limiting the zone to one record per name.
- Validate record values according to their type and define how CNAME targets
  are handled.

**Lessons:** domain modeling, choosing map keys from the domain, input
normalization, and separating general validation from type-specific rules.

### Level 3 — Make the code easier to grow

- Add a Go module and split the model/resolution logic from the executable
  entry point, keeping the package structure small and purposeful.
- Define clear ownership and mutation rules for records returned from or
  stored in a zone/cache.
- Keep behavior covered by package-level tests and document the public API.

**Lessons:** Go modules and packages, API boundaries, avoiding accidental
shared mutation, and refactoring while preserving behavior.

### Level 4 — Turn the model into a real DNS service

- Add DNS wire-protocol request/response handling and serve requests over UDP
  and TCP.
- Add minimal configuration, startup/shutdown behavior, and integration tests
  that exercise real DNS queries.
- Keep the implementation focused on the supported record types and clearly
  report unsupported behavior rather than implying full DNS compatibility.

**Lessons:** protocol libraries and wire formats, network service lifecycle,
integration testing, and making support boundaries explicit.

## Working agreement

The initial implementation is committed as the baseline. Level 1 is complete;
wait for explicit approval before implementing Levels 2–4.
