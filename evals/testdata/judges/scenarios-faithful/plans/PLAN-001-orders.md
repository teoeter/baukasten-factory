# PLAN-001 Orders

This change lets a customer place an order and cancel it before it is dispatched. Amounts are in euro cents. Payment goes through a payment provider.

## Use cases

- UC-001 Place an order
- UC-002 Cancel an order

## Design

Module `app/go.mod` (module `app`, standard library only).

- `app/order.go`: package `app`.
  - `const MinimumOrderValue = 1000`, `const DeliveryCost = 495`, `const DeliveryTime = 3 * 24 * time.Hour`.
  - `var ErrPaymentDeclined`, `var ErrNotPaid`, `var ErrAlreadyDispatched`: errors (UC-001 5a, BR-002, UC-002 2a).
  - `type BelowMinimumError struct { Missing int }`: says how much is missing to the minimum order value (UC-001 2a, BR-001).
  - `type PaymentProvider interface { Collect(method string, amount int) bool; Return(amount int) }`.
  - `type Item struct { Name string; Price int }`.
  - `type Status string` with `Paid`, `Dispatched`, `Cancelled`.
  - `type Order struct { Status Status; Reserved []Item; Address string; TotalPrice int; ExpectedDelivery time.Time }`.
  - `func Value(basket []Item) int` and `func TotalPrice(basket []Item) int`.
  - `func PlaceOrder(basket []Item, address, paymentMethod string, provider PaymentProvider, now time.Time) (*Order, error)`.
  - `func (o *Order) Dispatch() error` and `func (o *Order) Cancel(provider PaymentProvider) error`.

## Tasks

1. Create `app/go.mod` and `app/order.go` with the types and constants. Supports UC-001, UC-002.
2. Add `PlaceOrder`. Implements UC-001.
3. Add `Dispatch` and `Cancel`. Implements UC-002.

Each task has its tests in `app/order_test.go`, written before the code.

## Tests

UC-001 Place an order
- Main flow: a paid order has status `Paid`, reserves the basket and states the delivery date.
- Alternative 2a: a basket below the minimum order value gives a `BelowMinimumError` with the missing amount.
- Alternative 5a: a declined payment gives `ErrPaymentDeclined`.

UC-002 Cancel an order
- Main flow: a cancelled order releases the items and returns the amount paid.
- Alternative 2a: a dispatched order gives `ErrAlreadyDispatched`.
