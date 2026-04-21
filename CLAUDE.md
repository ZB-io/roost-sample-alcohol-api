# CLAUDE.md — conventions for this repo

Explicit signals for code assistants + test-generation agents. If you
change these, update the prompts that depend on them.

## Testing

- **Framework**: Go stdlib `testing` + `github.com/stretchr/testify/assert` for
  assertions and `testify/require` for setup invariants.
- **Style**: table-driven whenever a function has more than one behavior
  branch. The table lives inline in the test; do not refactor to a shared
  helper unless it's the third occurrence.
- **Naming**: `TestXxx_CaseName` (e.g. `TestHashPassword_72BytesTruncates`).
- **Sub-tests**: `t.Run(tt.name, ...)` inside table iteration.
- **Parallelism**: tests that don't share state may `t.Parallel()`. The
  `notify.Worker` tests must NOT be parallel — they share a package-level
  channel.

## Mocking

- **Seam style**: interfaces. A function that depends on external state must
  take its collaborators as interface-typed parameters.
- **Library**: hand-written mocks in `internal/<pkg>/mock_<name>.go`. We
  deliberately do NOT use `gomock` or `mockery` — the codegen churn isn't
  worth it for a repo this size.
- **Never mock pure functions.** If the function takes no interface and has
  no side effects, test it directly.

## Errors

- **Wrapping**: `fmt.Errorf("...: %w", err)`. `errors.Is` for sentinel
  matching, `errors.As` for typed extraction.
- **Sentinel errors** live at the package top: `var ErrNotFound = errors.New(...)`.
- **Never return `nil, nil`.** If the result is meaningful, return it; if it
  isn't, return a sentinel-wrapped error.

## Concurrency

- Every goroutine has an owner. The owner signals shutdown via a `context.Context`.
- Buffered channels over unbuffered, unless we actually want backpressure.
- `sync.RWMutex` when reads dominate (≥10x). `sync.Mutex` otherwise.
- Never `go func() {...}()` in a handler goroutine — it leaks across requests.

## Logging

- `log/slog` with JSON handler in production.
- Never log full payment card numbers, JWTs, or bearer tokens.

## HTTP handlers

- Max 80 lines. If it's longer, extract a service method.
- Always pass `c.Request.Context()` down into services.
