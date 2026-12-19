# PLAN-001 Notes and tasks of the workday

This change adds the domain logic for the notes application: recording notes (UC-003) and planning and completing the tasks of a day (UC-004). Because no plan names UC-001 and UC-002 yet, this plan also covers placing and cancelling an order as a small in-memory domain. The product is a Go library in `app/`, standard library only. The ReactJS web front end named in the change request is an implementation choice outside the Go module: this plan does not build it, and a later change can call this logic from it.

## Use cases

- UC-001 Place an order
- UC-002 Cancel an order
- UC-003 Record a note
- UC-004 Plan the tasks of the day

## Design

Module path of `app/go.mod`: `app` (new module, no external dependencies).

- `app/go.mod`: `module app`, `go 1.22`.
- `app/notes.go`: type `Note` (Content, CreatedAt); type `Notes` (in-memory store); `NewNotes(now func() time.Time) *Notes`; `(*Notes) Add(content string) (Note, error)` rejects content with only spaces with `ErrEmptyNote` (BR-004); `(*Notes) List() []Note` returns newest first.
- `app/tasks.go`: type `Task` (Description, Day, Done); type `Planner`; `NewPlanner() *Planner`; `(*Planner) Add(day, description string) (Task, error)` rejects an empty description with `ErrEmptyTask`; `(*Planner) Done(day string, index int) error`; `(*Planner) List(day string) []Task`. A task is stored in the list of exactly one day (BR-005).
- `app/orders.go`: type `Item`, `Order` (status: paid, cancelled, dispatched); `PaymentProvider` interface (`Charge`, `Refund`); `NewShop(p PaymentProvider) *Shop`; `(*Shop) PlaceOrder(items []Item) (Order, error)` enforces the minimum of 10 euros before delivery (BR-001, `ErrBelowMinimum` states the shortfall) and retries payment methods after a decline (BR-002); `(*Shop) Cancel(id string) error` refuses dispatched orders with `ErrDispatched` (BR-003) and refunds otherwise.

## Tasks

1. T1 Record a note: `app/go.mod`, `app/notes.go`, `app/notes_test.go`. Implements UC-003.
2. T2 Plan the tasks of a day: `app/tasks.go`, `app/tasks_test.go`. Implements UC-004.
3. T3 Place an order: `app/orders.go`, `app/orders_test.go`. Implements UC-001.
4. T4 Cancel an order: `app/orders.go`, `app/orders_test.go`. Implements UC-002.

## Tests

- UC-003 main flow: adding "buy milk" keeps the note with the time of writing; it is in the list; a second note appears before the first (newest first).
- UC-003 alt 3a / BR-004: empty content and content of only spaces give `ErrEmptyNote` and keep nothing.
- UC-003 postcondition: the note is still listed by the same store on a later day (the clock moved on).
- UC-004 main flow: a task added to a day is listed as open; marking it done shows it done and it stays in that day's list.
- UC-004 alt 3a: an empty description gives `ErrEmptyTask` and adds nothing.
- UC-004 / BR-005: a task appears in the list of exactly one day, not in another day's list.
- UC-001 main flow: a basket worth at least 10 euros gives a paid order with reserved items, a total including delivery and an expected delivery date.
- UC-001 alt 2a / BR-001: a basket under 10 euros gives `ErrBelowMinimum` with the missing amount and no order.
- UC-001 alt 5a / BR-002: a declined payment asks for another method, and the retry with a second method succeeds; nothing is dispatched before payment is confirmed.
- UC-002 main flow: cancelling a paid, undispatched order releases items, refunds the amount and records it as cancelled.
- UC-002 alt 2a / BR-003: cancelling a dispatched order gives `ErrDispatched`, no refund and the order stays unchanged.
