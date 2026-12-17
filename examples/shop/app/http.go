package app

import (
	"html/template"
	"net/http"
	"strconv"
)

var page = template.Must(template.New("page").Parse(`<!DOCTYPE html>
<html>
<head><meta charset="utf-8"><title>To-do list</title></head>
<body>
<h1>To-do list</h1>
{{if .Message}}<p role="alert">{{.Message}}</p>{{end}}
<form method="post" action="/tasks">
<input type="text" name="description">
<button type="submit">Add</button>
</form>
{{if .Tasks}}<ul>
{{range .Tasks}}<li>{{.Description}} - {{if .Done}}done{{else}}open
<form method="post" action="/tasks/{{.ID}}/done" style="display:inline"><button type="submit">Mark as done</button></form>{{end}}</li>
{{end}}</ul>
{{else}}<p>The list is empty.</p>
{{end}}</body>
</html>
`))

type pageData struct {
	Tasks   []Task
	Message string
}

// NewHandler serves the list: GET /, POST /tasks and POST /tasks/{id}/done.
func NewHandler(l *List) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) { seeAllTasks(l, w) })
	mux.HandleFunc("POST /tasks", func(w http.ResponseWriter, r *http.Request) { addTask(l, w, r) })
	mux.HandleFunc("POST /tasks/{id}/done", func(w http.ResponseWriter, r *http.Request) { markTaskDone(l, w, r) })
	return mux
}

// renderPage writes the page with all tasks and an optional message.
func renderPage(l *List, w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	page.Execute(w, pageData{Tasks: l.Tasks(), Message: msg})
}

// seeAllTasks is UC-003.
func seeAllTasks(l *List, w http.ResponseWriter) {
	renderPage(l, w, http.StatusOK, "")
}

// addTask is UC-001.
func addTask(l *List, w http.ResponseWriter, r *http.Request) {
	if _, err := l.Add(r.FormValue("description")); err != nil {
		renderPage(l, w, http.StatusBadRequest, err.Error())
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// markTaskDone is UC-002. A non-numeric id names no task.
func markTaskDone(l *List, w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		renderPage(l, w, http.StatusNotFound, ErrTaskNotFound.Error())
		return
	}
	if err := l.MarkDone(id); err != nil {
		renderPage(l, w, http.StatusNotFound, err.Error())
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
