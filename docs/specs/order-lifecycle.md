# Order lifecycle (2023-11)

An order passes through these states:

```
draft → reserved → paid → fulfilled → delivered → completed
                 ↘      ↘             ↘
                  cancelled  payment_failed  delivery_failed
```

## Transitions

| From | To | Trigger | Handler |
|---|---|---|---|
| draft | reserved | `POST /orders` | `order.Handler.Place` |
| reserved | paid | `payment.Provider.Charge` succeeds | `order.Service.MarkPaid` |
| reserved | cancelled | user cancels within 30s | `order.Handler.Cancel` |
| paid | fulfilled | warehouse pick + pack | external, via webhook |
| fulfilled | delivered | carrier webhook | external |
| delivered | completed | user confirms in app | `order.Handler.Confirm` |

## Concurrent orders

Two users placing orders for the same SKU with last-one-in-stock:
inventory hold is `SELECT ... FOR UPDATE`. The loser gets `out_of_stock`
(maps to 409).

## Compliance checks applied at `draft → reserved`

1. Age gate via `compliance.AgeGate.Check(user.DOB, user.State)`. Must
   pass before inventory is reserved.
2. State-level rules: some states prohibit Sunday delivery, some prohibit
   shipping to restricted zip codes.

## E2E journey (BlackBox)

```
POST /auth/signup      → 201 with session token
POST /orders           → 201 with order_id, status: reserved
GET  /orders/{id}      → 200 (owner only; 403 for other user — BOLA gate)
POST /orders/{id}/cancel → 200, status: cancelled
```
