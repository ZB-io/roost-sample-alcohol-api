# roost-sample-alcohol-api

A deliberately-realistic Go sample repo used to smoke-test [roost-trd](https://github.com/ZB-io/roost-trd) end-to-end.

It pretends to be an **age-gated alcohol delivery API** — a regulated ecommerce
domain with enough compliance surface, concurrency, and interface-crossing
logic to exercise every one of the roost-trd analyzers:

- **ContextAgent** should identify the project as `alcohol-delivery`
  (industry: ecommerce / regulated), detect `gin`, `testify`, and `jwt/v5`,
  and surface testing conventions declared in `CLAUDE.md`.
- **ComplianceAgent** should resolve the **age-of-purchase** conflict to
  **21 years** (regulatory floor in `compliance/state-regulations.pdf` wins
  over the 18 and 20 mentioned in `docs/specs/signup-v1.md` and
  `docs/specs/signup-v2.md`), and log all three as `conflicts[]`.
- **RequirementsAgent** should prefer `signup-v2.md` over `signup-v1.md` via
  chronology (newer mtime), and link requirements to the handler Cards.
- **RepoMapper (unit)** should emit panic-path scenarios for `payment.Stripe`,
  concurrency tests for `notify.Worker`, and bcrypt-72-byte-edge tests for
  `auth.HashPassword`.
- **IntegrationAnalyzer** should find the `POST /orders` flow through
  `handler → service → PaymentProvider → notify`.
- **BlackBoxAnalyzer** should find the HTTP exposures on `:8080`, the gRPC
  surface in `proto/order.proto`, and set up runtime via `docker-compose.yml`.
- **APIContractAnalyzer** should flag the deliberate drift between
  `api/openapi.yaml` (declares `409 Conflict`) and the handler in
  `internal/order/handler.go` (which actually returns `403 Forbidden`).
- **SecurityAnalyzer** should emit BOLA scenarios on `GET /orders/{id}`
  (ownership gate reads `userID` from JWT), brute-force scenarios on
  `POST /login`, and flag the bcrypt 72-byte truncation risk.

## What this repo is NOT

- Not production code. The code compiles, but things like the PostgreSQL
  integration are stubs. Do not run real payments against this.
- Not a tutorial. The point is that the code is *plausibly realistic* —
  realistic enough to exercise the analyzers, not polished for teaching.

## Domain

Users age-verify and place orders for alcohol. Orders route through a
pluggable `PaymentProvider` (Stripe / PayPal / Mock), notifications fan out
via a goroutine worker pool, and a rate limiter protects the login and OTP
endpoints. State-level jurisdiction tweaks apply on top of the federal 21+
floor.

## Quickstart (for humans)

```bash
go mod tidy
go build ./...
go test ./...
```

To run against it with roost-trd:

```bash
roost-trd understand .
roost-trd plan-tests .
```

## License

Internal sample. Do not redistribute.
