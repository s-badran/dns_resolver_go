# dns_resolver_go

## Starting point

The initial version is a useful beginner-level in-memory DNS exercise: it has
records, a zone, a TTL cache, validation, CNAME cycle detection, resolution,
and a transfer operation. The code shows good early instincts, including small
methods, returning errors, and injecting a clock into the cache.

It is a prototype rather than a DNS service today. The implementation and demo
are all in one file, there is no module or test suite, and several edge cases
need clearer behavior. For example, names are treated as case-sensitive map
keys, formatting always adds a trailing dot, expired cache entries still count
until replaced, and a failed transfer can remove an existing destination
record. Validation also does not check type-specific values or missing CNAME
targets.

The goal is to improve this in deliberate, reviewable steps—not to turn it
into an expert-grade or production system all at once.

## Improvement roadmap

Each level is a proposed, separately reviewable milestone. Work on a level
will begin only after approval.

### Level 1 — Make the existing behavior dependable

- Add focused Go tests for the current zone, validation, resolution, cache,
  CNAME-cycle, and transfer behavior.
- Fix correctness issues exposed by those tests, including transfer rollback
  preserving pre-existing destination records and cache expiration/count
  semantics.
- Make formatting and error behavior consistent and deterministic where
  callers or tests depend on it.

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

The initial implementation is committed as the baseline. No roadmap level has
been started; wait for explicit approval before implementing one.
