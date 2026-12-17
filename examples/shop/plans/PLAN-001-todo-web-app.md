# PLAN-001 To-do list web application

This change adds a to-do list as a Go library (package `app`) with a small HTTP layer on top, plus a main program that serves it. A user can add a task, mark it done and see all tasks on one HTML page. Tasks are kept in memory; the specification does not ask for persistence.

## Use cases

- UC-001 Add a task
- UC-002 Mark a task as done
- UC-003 See all tasks

## Design

Module `app/go.mod` (module `todo`, standard library only).

- `app/list.go`: package `app`.
  - `type Task struct { ID int; Description string; Done bool }`
  - `type List struct` with a mutex and a slice of tasks in the order added; `func NewList() *List`.
  - `var ErrEmptyDescription`, `var ErrTaskNotFound`: errors with the messages shown to the user (BR-001, UC-002 1a).
  - `func (l *List) Add(description string) (Task, error)`: rejects blank descriptions, trims nothing stored beyond what is given, adds an open task (BR-001, BR-002).
  - `func (l *List) MarkDone(id int) error`: sets Done; already done is a no-op success; unknown id returns `ErrTaskNotFound` (BR-003).
  - `func (l *List) Tasks() []Task`: a copy, oldest first (BR-004).
- `app/http.go`: package `app`.
  - `func NewHandler(l *List) http.Handler`: routes `GET /` (page with all tasks, or an "empty" message), `POST /tasks` (form field `description`; redirects to `/` on success, answers 400 with the page and the message on an empty description), `POST /tasks/{id}/done` (redirects to `/`; 404 with a "task not found" message for an unknown or non-numeric id).
  - Page rendered with `html/template` (escapes descriptions): one `<ul>`, each task shows its description and "open" or "done", and a "done" button only for open tasks.
- `app/cmd/todo/main.go`: package `main`. Builds a `List`, calls `NewHandler`, listens on the address from the `-addr` flag (default `:8080`).

## Tasks

1. Create `app/go.mod` and `app/list.go` with `Task`, `List`, `NewList`, the two errors and `Add`. Implements UC-001.
2. Add `MarkDone` to `app/list.go`. Implements UC-002.
3. Add `Tasks` to `app/list.go`. Implements UC-003.
4. Create `app/http.go` with `NewHandler`, the page template and `GET /`. Implements UC-003.
5. Add `POST /tasks` to `app/http.go`. Implements UC-001.
6. Add `POST /tasks/{id}/done` to `app/http.go`. Implements UC-002.
7. Create `app/cmd/todo/main.go` that serves the handler. Supports UC-001, UC-002, UC-003.

Each task has its tests in `app/list_test.go` or `app/http_test.go` (using `net/http/httptest`), written before the code.

## Tests

UC-001 Add a task
- Main flow: adding "Buy milk" returns a task with that description, open, and `Tasks()` contains it; via HTTP, `POST /tasks` redirects to `/` and the page shows the task.
- Alternative 2a: empty and whitespace-only descriptions return `ErrEmptyDescription`, add nothing; via HTTP the response is 400, contains the message that a task needs a description, and the list is unchanged.
- BR-001: a description with at least one non-blank character is accepted.
- BR-002: a newly added task has `Done == false`; the page shows it as open.

UC-002 Mark a task as done
- Main flow: after `MarkDone(id)` the task has `Done == true`; via HTTP, `POST /tasks/{id}/done` redirects to `/` and the page shows the task as done.
- Alternative 1a: an unknown id returns `ErrTaskNotFound` and changes nothing; via HTTP the response is 404 with the "task not found" message; a non-numeric id gives the same.
- Alternative 1b: marking an already done task succeeds and it stays done.
- BR-002: only the marked task changes; other tasks stay open.
- BR-003: a done task is still returned by `Tasks()` and still on the page, shown as done.

UC-003 See all tasks
- Main flow: with several tasks (open and done) `GET /` returns 200 HTML with every description and each state.
- Alternative 2a: with no tasks the page says the list is empty.
- Postcondition: `GET /` does not change the list.
- BR-003: done tasks appear with state "done".
- BR-004: tasks appear in the order added, oldest first, in `Tasks()` and in the page.
- Descriptions containing HTML (e.g. `<b>x</b>`) are escaped in the page.
