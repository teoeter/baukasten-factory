// The rules of the todo list. Tasks are {id, description, done}.
// Every function returns a new list and leaves the one it got unchanged.

export const EMPTY_TASK_MESSAGE = 'a task needs a description'

// Adds an open task at the end of the list (BR-006: a description is not empty).
export function addTask(list, description) {
  if (typeof description !== 'string' || description.trim() === '') {
    throw new Error(EMPTY_TASK_MESSAGE)
  }
  const id = list.reduce((max, task) => Math.max(max, task.id), 0) + 1
  return [...list, { id, description, done: false }]
}

// Marks the task with this id as done. The task stays in the list.
export function markDone(list, id) {
  return list.map((task) => (task.id === id ? { ...task, done: true } : task))
}

// Removes the task with this id. The other tasks keep their order and state.
export function removeTask(list, id) {
  return list.filter((task) => task.id !== id)
}
