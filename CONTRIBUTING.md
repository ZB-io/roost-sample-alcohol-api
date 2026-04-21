# Contributing

## Code style

- `gofmt` + `go vet` pass before commit. CI blocks on `go vet`.
- No global mutable state in `internal/*` packages. Per-request state threads
  through `context.Context`.
- Public functions documented with doc comments. Private functions skip the
  comment unless the WHY is non-obvious.

## PRs

- One logical change per PR. A refactor + a bug fix = two PRs.
- Every PR that touches `internal/order/` or `internal/payment/` requires
  an explicit reviewer from `@finance-platform`.
- PRs that touch `internal/compliance/` require legal review. Age / state
  rules are regulatory; do not edit thresholds without a linked ticket.

## Tests

See `CLAUDE.md` for the testing conventions. Summary:

- testify assertions, table-driven, hand-written mocks.
- Run: `go test ./...`
- Coverage floor: 80% for `internal/compliance`, 70% for `internal/auth`,
  60% overall.
- Integration tests live under `tests/integration/` with the
  `//go:build integration` tag (not checked in yet — see roadmap).

## Commit messages

```
<area>: <imperative summary>

<optional body>
```

`<area>` is the package or `ci` / `docs`. Example: `auth: drop bcrypt-12 and
standardize on cost 14`.
