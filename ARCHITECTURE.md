# Architecture

## Services

Three binaries, one module:

- `cmd/api` — the HTTP + gRPC server (`:8080` for REST, `:9090` for gRPC).
  Serves the public API: signup, login, order placement, order lookup.
- `cmd/worker` — the background fan-out worker. Pulls events from an
  internal channel and dispatches to notification sinks (email, SMS stubs).
  Runs alongside the API in the same container in dev; separate deployment
  in prod.
- `cmd/cli` — the admin CLI. Dry-run inventory checks, force password resets.
  Not exposed to customers.

## Package layout (`internal/`)

```
internal/
  auth/        bcrypt + JWT + session store (RWMutex-protected)
  user/        user + signup + KYC (age + jurisdiction verification)
  order/       order placement, history, ownership gate
  payment/     PaymentProvider interface + Stripe/PayPal impls + PCI masker
  notify/      worker pool: fan-out goroutines, buffered channel, backpressure
  compliance/  age_gate + jurisdiction (regulatory rules, deliberately not LLM-driven)
  rate/        sliding-window rate limiter (per-user)
  db/          Postgres connection pool wrapper
pkg/
  errs/        sentinel errors + wrap helpers (public — clients depend on these)
```

## Concurrency model

- **Request path**: each HTTP request runs in one goroutine (gin's default).
  No request goroutine spawns child goroutines that outlive the request
  (rule: "every goroutine has an owner").
- **Notification worker**: one `cmd/worker` goroutine owns a buffered
  channel of size 256. When an order is placed, the handler enqueues an
  event; if the channel is full, the handler returns 503 rather than
  blocking. Worker fans out via `sync.WaitGroup` with `runtime.NumCPU()`
  worker goroutines consuming the channel.
- **Session store**: shared `sync.RWMutex` map. Reads dominate (every
  authenticated request reads); writes only on login/logout.

## Data flow — order placement

```
POST /orders
  └─ order.Handler.Place
      └─ user.Service.VerifyAge        (compliance.AgeGate reads jurisdiction)
      └─ order.Service.Reserve          (inventory hold)
      └─ payment.Provider.Charge        (interface — Stripe or PayPal)
      └─ order.Service.Commit
      └─ notify.Enqueue                 (non-blocking; worker picks it up)
      └─ 201 Created { order_id }
```

## External dependencies

- **PostgreSQL** via `database/sql` + `github.com/lib/pq` (stubbed in this
  sample; real pool in production).
- **Redis** for rate limiter persistence (stubbed here with in-memory).
- **Stripe / PayPal** via their respective HTTP SDKs (stubs here; real
  clients in production).

## Out of scope for this sample

- Real persistence — DB calls return fixed data.
- Real external HTTP — payment providers return canned responses.
- Observability (OpenTelemetry, metrics) — mentioned in code comments but
  not wired.
