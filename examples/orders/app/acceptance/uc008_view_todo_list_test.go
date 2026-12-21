package acceptance_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// uc008Vitest runs a Vitest spec against the screen of the React app (app/web/src/App.jsx).
// The body is the code of one test; it can use App, render, screen, fireEvent and expect,
// and these helpers:
//   - add(text) types a description in the only text box and clicks the button outside the
//     list items, wherever it sits;
//   - findDone() finds which control inside a list item marks the task as done, by trying the
//     controls of a throw-away task, and leaves the list empty again;
//   - toggle(item) uses that control on a list item;
//   - state(item) returns what the item shows about open or done: checkbox, aria-pressed,
//     aria-checked, class names, and its text without the descriptions.
//
// Controls are found by role and behaviour, not by wording, ids or place, because the specs
// leave them open.
func uc008Vitest(t *testing.T, body string) {
	t.Helper()
	web, err := filepath.Abs("../web")
	if err != nil {
		t.Fatalf("path: %v", err)
	}
	dir, err := os.MkdirTemp(web, "uc008-")
	if err != nil {
		t.Fatalf("temp dir: %v", err)
	}
	defer os.RemoveAll(dir)
	spec := `import { it, expect, afterEach } from 'vitest'
import { render, screen, fireEvent, cleanup } from '@testing-library/react'
import App from '` + filepath.ToSlash(filepath.Join(web, "src", "App.jsx")) + `'

afterEach(cleanup)

function add(text) {
  const box = screen.getByRole('textbox')
  fireEvent.change(box, { target: { value: text } })
  const outside = screen.getAllByRole('button').filter((b) => !b.closest('li'))
  const form = box.closest('form')
  const own = form ? outside.filter((b) => form.contains(b)) : []
  fireEvent.click((own.length ? own : outside)[0])
}

function controls(item) {
  return Array.from(item.querySelectorAll('input[type=checkbox],button,[role=checkbox],[role=button]'))
}

function state(item) {
  const parts = controls(item).map((c) => [c.checked, c.getAttribute('aria-pressed'), c.getAttribute('aria-checked'), c.className].join(','))
  // what the item shows about open or done: its controls, its class and its words other than the description
  const words = item.textContent.replace(/first|second|third|probe/g, '').replace(/[^A-Za-z]+/g, ' ').trim()
  return JSON.stringify({ parts, cls: item.className, words })
}

function byText(items, text) {
  return items.filter((li) => li.textContent.includes(text))[0]
}

let doneIndex = -1

function findDone() {
  add('probe')
  for (let i = 0; i < 6; i++) {
    const items = screen.getAllByRole('listitem')
    const item = items[0]
    const cs = controls(item)
    expect(i).toBeLessThan(cs.length)
    const before = state(item)
    fireEvent.click(cs[i])
    const now = screen.queryAllByRole('listitem')
    if (now.length === 0) { add('probe'); continue } // that control removed the task
    if (state(now[0]) !== before) { doneIndex = i; break }
  }
  expect(doneIndex).toBeGreaterThanOrEqual(0)
  // remove the throw-away task with any of its other controls
  for (let j = 0; j < 6 && screen.queryAllByRole('listitem').length > 0; j++) {
    const cs = controls(screen.getAllByRole('listitem')[0])
    if (j !== doneIndex && j < cs.length) fireEvent.click(cs[j])
  }
  expect(screen.queryAllByRole('listitem').length).toBe(0)
}

function toggle(item) {
  fireEvent.click(controls(item)[doneIndex])
}

it('scenario', () => {
` + body + `
})
`
	if err := os.WriteFile(filepath.Join(dir, "scenario.test.jsx"), []byte(spec), 0o644); err != nil {
		t.Fatalf("write spec: %v", err)
	}
	cmd := exec.Command("npx", "vitest", "run", "--root", web, filepath.Base(dir))
	cmd.Dir = web
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("the screen does not show what the flow says: %v\n%s", err, strings.TrimSpace(string(out)))
	}
}

// Main flow: the professional sees every task with its description, each marked as open or done, and the list is unchanged.
func TestUC008_Main(t *testing.T) {
	uc008Vitest(t, `
  render(<App />)
  findDone()
  add('first')
  add('second')
  add('third')
  toggle(byText(screen.getAllByRole('listitem'), 'second'))
  // the professional looks at the list (the order is left open)
  const items = screen.getAllByRole('listitem')
  expect(items.length).toBe(3)
  const first = byText(items, 'first')
  const second = byText(items, 'second')
  const third = byText(items, 'third')
  expect(first).toBeTruthy()
  expect(second).toBeTruthy()
  expect(third).toBeTruthy()
  // the open tasks are marked alike and the done task is marked differently (BR-008)
  expect(state(first)).toBe(state(third))
  expect(state(second)).not.toBe(state(first))
  // looking at the list leaves every task and its state as they were set up
  expect(state(byText(screen.getAllByRole('listitem'), 'first'))).toBe(state(first))
  expect(state(byText(screen.getAllByRole('listitem'), 'second'))).toBe(state(second))
  expect(state(byText(screen.getAllByRole('listitem'), 'third'))).toBe(state(third))
  expect(screen.getAllByRole('listitem').length).toBe(3)
`)
}

// Alternative flow 2a: the todo list has no tasks, and the professional is told that the list is empty.
func TestUC008_Alt2a(t *testing.T) {
	uc008Vitest(t, `
  render(<App />)
  findDone()
  expect(screen.queryAllByRole('listitem').length).toBe(0)
  // the screen says something about the empty list that it stops saying once a task exists
  // text outside the controls and the list items, letters only; the wording is left open
  const words = (s) => new Set(s.toLowerCase().split(/[^a-z]+/).filter(Boolean))
  const shown = () => {
    const clone = document.body.cloneNode(true)
    clone.querySelectorAll('button,input,textarea,label,li,[role=button]').forEach((e) => e.remove())
    return clone.textContent
  }
  const empty = words(shown())
  expect(empty.size).toBeGreaterThan(0)
  add('first')
  expect(screen.getAllByRole('listitem').length).toBe(1)
  const filled = words(shown())
  const message = [...empty].filter((w) => !filled.has(w))
  expect(message.length).toBeGreaterThan(0)
  // when the list is empty again, the message is back
  for (let j = 0; j < 6 && screen.queryAllByRole('listitem').length > 0; j++) {
    const cs = controls(screen.getAllByRole('listitem')[0])
    if (j !== doneIndex && j < cs.length) fireEvent.click(cs[j])
  }
  expect(screen.queryAllByRole('listitem').length).toBe(0)
  const again = words(shown())
  expect(message.every((w) => again.has(w))).toBe(true)
`)
}
