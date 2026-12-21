import { describe, expect, it } from 'vitest'
import { addTask, markDone, removeTask } from './todos.js'

describe('todos', () => {
  // UC-006 and UC-007: adding a task gives an open task in the list; marking it done keeps it listed.
  it('adds a task and marks it done', () => {
    let list = addTask([], 'write report')
    expect(list).toHaveLength(1)
    expect(list[0].description).toBe('write report')
    expect(list[0].done).toBe(false)

    list = markDone(list, list[0].id)
    expect(list).toHaveLength(1)
    expect(list[0].done).toBe(true)
  })

  // UC-006 alt 2a / BR-006: an empty or spaces-only description is refused and the list stays.
  it('refuses an empty description', () => {
    const list = addTask([], 'a')
    expect(() => addTask(list, '')).toThrow('a task needs a description')
    expect(() => addTask(list, '   ')).toThrow('a task needs a description')
    expect(list).toHaveLength(1)
  })

  // UC-006: tasks stay in the order added, with distinct ids.
  it('keeps the tasks in the order added', () => {
    let list = addTask([], 'one')
    list = addTask(list, 'two')
    list = addTask(list, 'three')
    expect(list.map((t) => t.description)).toEqual(['one', 'two', 'three'])
    expect(new Set(list.map((t) => t.id)).size).toBe(3)
  })

  // UC-005: removing the second of three tasks leaves the others in order with their state.
  it('removes a task and keeps the others', () => {
    let list = addTask([], 'one')
    list = addTask(list, 'two')
    list = addTask(list, 'three')
    list = markDone(list, list[2].id)
    const removed = list[1]

    const after = removeTask(list, removed.id)
    expect(after.map((t) => t.description)).toEqual(['one', 'three'])
    expect(after.map((t) => t.done)).toEqual([false, true])
    expect(after.find((t) => t.id === removed.id)).toBeUndefined()
  })

  // UC-005: a new task after a removal does not reuse the id of a task still in the list.
  it('gives a new task an id that is not in use', () => {
    let list = addTask([], 'one')
    list = addTask(list, 'two')
    list = removeTask(list, list[0].id)
    list = addTask(list, 'three')
    expect(new Set(list.map((t) => t.id)).size).toBe(2)
  })

  // UC-005: removing an id that does not exist changes nothing.
  it('leaves the list alone for an unknown id', () => {
    const list = addTask([], 'one')
    expect(removeTask(list, 999)).toEqual(list)
  })
})
