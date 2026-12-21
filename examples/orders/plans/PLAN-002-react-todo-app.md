# PLAN-002 A ReactJS todo app

This change adds a todo application as a ReactJS app: the professional adds a task with a description, sees the list with the state of each task, marks a task as done and removes it. The change request asks for a new app, so the Go library of PLAN-001 stays as it is. The day-based planner (UC-004, BR-005) belongs to PLAN-001 and is not changed. An earlier pass of this change rewrote the Go planner into a `TodoList`; this plan takes that rewrite back.

## Use cases

- UC-004 Plan the tasks of the day (unchanged; the Go planner of PLAN-001 is restored)
- UC-005 Remove a task from the todo list
- UC-006 Add a task to the todo list
- UC-007 Finish a task of the todo list
- UC-008 View the todo list

## Design

Module path of `app/go.mod`: `app` (exists, standard library only). This change adds no Go code.

Constraint from the change request: the app is built with ReactJS. The specs leave it out, so this plan carries it. The React app lives in `app/web/`, beside the Go module and outside its packages, so the Go module stays standard library only. It is a Vite and React project with plain JavaScript (JSX), tested with Vitest and Testing Library. The todo list lives in the browser memory; no storage and no server.

Go library (restore only):
- `app/tasks.go`: back to the `Planner` of PLAN-001 with `DayLayout`, `ErrNoDay`, `ErrEmptyTask` and a task list per day (UC-004, BR-005). Remove `TodoList`, `NewTodoList`, `ErrNoTask`, `Remove` and `List`.
- `app/tasks_test.go`: the tests of PLAN-001 for the `Planner`, without the `TodoList` tests.
- `app/acceptance/uc004_plan_tasks_of_the_day_test.go`: the acceptance test of UC-004 as PLAN-001 had it, under this name.
- The scenario files `app/acceptance/uc005_*_test.go` to `uc008_*_test.go` belong to the scenario step. This plan does not touch, empty or restore them.

React app:
- `app/web/package.json`: scripts `dev`, `build`, `test`; dependencies react, react-dom; dev dependencies vite, @vitejs/plugin-react, vitest, jsdom, @testing-library/react.
- `app/web/vite.config.js`: React plugin and the jsdom test environment.
- `app/web/index.html`: page with the root element.
- `app/web/src/todos.js`: pure functions `addTask(list, description)` (throws an error with the text "a task needs a description" for an empty or spaces-only description, BR-006), `markDone(list, id)`, `removeTask(list, id)`. Tasks are `{id, description, done}`; a task is open or done (BR-008); the functions return a new list and leave the other tasks unchanged (BR-007).
- `app/web/src/main.jsx`: renders `App` into the root.
- `app/web/src/App.jsx`: component `App` with the input, the add button, the list that shows each task with its description and its state (open or done), a done toggle and a remove button per task, a message "a task needs a description" and a message that the list is empty.

## Tasks

1. T1 Restore the Go planner of PLAN-001: `app/tasks.go`, `app/tasks_test.go`, `app/acceptance/uc004_plan_tasks_of_the_day_test.go`. Keeps UC-004 as it was.
2. T2 React project and todo logic: `app/web/package.json`, `app/web/vite.config.js`, `app/web/index.html`, `app/web/src/todos.js`, `app/web/src/todos.test.js`. Implements UC-005, UC-006 and UC-007.
3. T3 React todo screen: `app/web/src/main.jsx`, `app/web/src/App.jsx`, `app/web/src/App.test.jsx`. Implements UC-005, UC-006, UC-007 and UC-008.

## Tests

- UC-004: the tests of PLAN-001 pass again (a task listed under exactly one day, empty description gives `ErrEmptyTask`).
- UC-006 main flow: adding "write report" gives an open task at the end of the list. Logic (`todos.js`) and screen (type, click add).
- UC-006 alt 2a / BR-006: an empty description and one of only spaces give the message "a task needs a description" and the list stays as it was.
- UC-007 main flow: marking an open task as done shows it done and it stays in the list; the other tasks are unchanged (BR-007).
- UC-005 main flow: with three tasks, removing the second leaves the first and the third, in order, with their description and state; the removed one is no longer listed (BR-007).
- UC-008 main flow: the screen shows every task with its description and marks each as open or done (BR-008); a task is never both.
- UC-008 alt 2a: with no tasks the screen shows a message that the todo list is empty. The wording is open; a test must not require specific text. Its own scenario, separate from the main flow.
- UC-008 postcondition: viewing changes nothing; the tasks and their states are the same after the view as before.
- Open choices (tests must not depend on them): the markup of items (ids, aria-labels, class names), the names of the done and remove controls, and the place of the add control relative to the list.
