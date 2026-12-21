import { useState } from 'react'
import { addTask, markDone, removeTask } from './todos.js'

export default function App() {
  const [tasks, setTasks] = useState([])
  const [description, setDescription] = useState('')
  const [error, setError] = useState('')

  function onSubmit(event) {
    event.preventDefault()
    try {
      setTasks(addTask(tasks, description))
      setDescription('')
      setError('')
    } catch (e) {
      setError(e.message)
    }
  }

  return (
    <main>
      <h1>Todo</h1>
      <form onSubmit={onSubmit}>
        <label>
          New task
          <input
            value={description}
            onChange={(event) => setDescription(event.target.value)}
          />
        </label>
        <button type="submit">Add</button>
      </form>
      {error && <p role="alert">{error}</p>}
      {tasks.length === 0 && <p>The todo list is empty.</p>}
      <ul>
        {tasks.map((task) => (
          <li key={task.id}>
            <span style={{ textDecoration: task.done ? 'line-through' : 'none' }}>
              {task.description}
            </span>{' '}
            <span>{task.done ? '(done)' : '(open)'}</span>{' '}
            <button
              disabled={task.done}
              onClick={() => setTasks(markDone(tasks, task.id))}
            >
              Done {task.description}
            </button>{' '}
            <button onClick={() => setTasks(removeTask(tasks, task.id))}>
              Remove {task.description}
            </button>
          </li>
        ))}
      </ul>
    </main>
  )
}
