import { describe, it, expect, afterEach } from 'vitest'
import { render, screen, fireEvent, cleanup } from '@testing-library/react'
import App from './App.jsx'

afterEach(cleanup)

function add(text) {
  fireEvent.change(screen.getByLabelText('New task'), { target: { value: text } })
  fireEvent.click(screen.getByText('Add'))
}

describe('App', () => {
  // UC-006 and UC-007: the professional adds a task, sees it open, marks it done, and it stays in the list.
  it('adds a task and marks it done', () => {
    render(<App />)
    add('write the report')
    expect(screen.getByText('write the report')).toBeTruthy()
    expect(screen.getByText('(open)')).toBeTruthy()
    fireEvent.click(screen.getByText('Done write the report'))
    expect(screen.getByText('(done)')).toBeTruthy()
    expect(screen.getByText('write the report')).toBeTruthy()
  })

  // UC-006: alternative flow 2a, an empty description is refused with a message and adds no task (BR-006).
  it('refuses an empty description', () => {
    render(<App />)
    add('')
    expect(screen.getByRole('alert').textContent).toBe('a task needs a description')
    expect(screen.queryAllByRole('listitem').length).toBe(0)
  })

  // UC-005: removing the second of three tasks leaves the other two in order.
  it('removes a task and keeps the others', () => {
    render(<App />)
    add('one')
    add('two')
    add('three')
    fireEvent.click(screen.getByText('Remove two'))
    const items = screen.getAllByRole('listitem')
    expect(items.length).toBe(2)
    expect(items[0].textContent).toContain('one')
    expect(items[1].textContent).toContain('three')
  })

  // UC-008: the screen shows every task with its description and marks it open or done (BR-008).
  it('shows each task as open or done', () => {
    render(<App />)
    add('one')
    add('two')
    fireEvent.click(screen.getByText('Done two'))
    const items = screen.getAllByRole('listitem')
    expect(items.length).toBe(2)
    expect(items[0].textContent).toContain('(open)')
    expect(items[1].textContent).toContain('(done)')
  })

  // UC-008: alternative flow 2a, with no tasks the screen says that the todo list is empty.
  it('tells that the list is empty', () => {
    render(<App />)
    expect(screen.queryAllByRole('listitem').length).toBe(0)
    expect(screen.getByText(/empty/i)).toBeTruthy()
    add('one')
    expect(screen.queryByText(/empty/i)).toBeNull()
  })
})
