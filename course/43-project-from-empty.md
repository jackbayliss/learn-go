# Project: from an empty file

This is the big one. The whole app, and the editor is empty.

You've written every piece already. Doing it again without the pieces in front of you is how it becomes yours. It'll feel slow, and that's the point.

## Before you start

Answer these from memory. If one catches you out, go back to that lesson first.

```quiz
What's the first argument of an ordinary Go web handler?

- [ ] The request
- [x] The response writer
- [ ] The context
> `func(w http.ResponseWriter, r *http.Request)`. Where you write, then what they asked.
```

```quiz
Which receiver does a struct with a mutex in it need?

- [x] `(s *Store)`
- [ ] `(s Store)`
- [ ] Either
> Without the `*`, each call would lock its own copy.
```

```quiz
You want to check for `ErrNotFound`, but it might be wrapped in another error. How?

- [ ] `err == ErrNotFound`
- [x] `errors.Is(err, ErrNotFound)`
- [ ] `err.Error() == "not found"`
> `errors.Is` looks all the way down.
```

## A way to go about it

Nobody writes an app from top to bottom. Try this order, and run the tests after each:

1. `type Task struct`, with its JSON tags.
2. The store in memory: add and list.
3. A server with `GET /tasks` and `POST /tasks`.
4. Done and delete, with their 404s.
5. Saving and loading.

If you get stuck, the trick is to write down in one sentence what the next line should do. Then write that line.

## Run it for real

When it passes, put it on your own computer. You need Go from [go.dev/dl](https://go.dev/dl). Then, in a terminal:

```
mkdir todo
cd todo
go mod init example.com/todo
```

Save your code as `todo.go` in there, with `package main` at the top instead of `package exercise`. Then add a `main.go`:

```go
package main

import (
	"log"
	"net/http"
)

func main() {
	app, err := NewApp("tasks.json")
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Listening on http://localhost:8000/tasks")
	log.Fatal(http.ListenAndServe(":8000", app))
}
```

Run `go run .` and open that address. Then run `go build`, and you have your app in one file.

`log.Fatal` prints the error and stops the program.

## Your turn

Write `NewApp(path string) (http.Handler, error)`. How you build it inside is up to you. The tests only send requests.

| Request | Answer |
| --- | --- |
| `GET /tasks` | 200 and a list of `{"id":1,"title":"Rest","done":false}`, or `[]` |
| `POST /tasks` with `{"title":"Rest"}` | 201 and the new task |
| `POST /tasks` with bad JSON | 400 and any `{"error":"..."}` |
| `POST /tasks` with a blank title | 422 and any `{"error":"..."}` |
| `POST /tasks/{id}/done` | 200 and the task |
| `DELETE /tasks/{id}` | 204 |
| Either of those with an id that isn't there | 404 and any `{"error":"..."}` |

The tasks are kept in the file at `path`. A missing file means no tasks yet, and a broken one is an error.

```hint
Start small: `type app struct { mu sync.Mutex; path string; last int; tasks []Task }`, with the handlers as methods on it. One struct is fine for something this size.
```

```hint
For each change: lock, find the task, change a clone, save the clone to the file, then answer. Write `save` once and use it three times.
```

```hint
Look back at "a to-do app, part 2" for the handlers, and part 3 for the file. Read, close it, then type.
```

```go starter
package exercise
```

```go test
package exercise

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func start(t *testing.T, path string) http.Handler {
	t.Helper()

	app, err := NewApp(path)
	if err != nil {
		t.Fatalf("NewApp gave the error %v", err)
	}

	return app
}

func fresh(t *testing.T) http.Handler {
	t.Helper()

	return start(t, filepath.Join(t.TempDir(), "tasks.json"))
}

func send(app http.Handler, method, path, body string) (int, string) {
	w := httptest.NewRecorder()
	app.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))

	return w.Code, strings.TrimSpace(w.Body.String())
}

func check(t *testing.T, app http.Handler, method, path, body string, status int, want string) {
	t.Helper()

	if code, got := send(app, method, path, body); code != status || got != want {
		t.Errorf("%s %s %s gave\n%d %s\nbut it should give\n%d %s", method, path, body, code, got, status, want)
	}
}

func refuses(t *testing.T, app http.Handler, method, path, body string, status int) {
	t.Helper()

	code, got := send(app, method, path, body)
	var answer struct{ Error string }
	if err := json.Unmarshal([]byte(got), &answer); code != status || err != nil || answer.Error == "" {
		t.Errorf("%s %s %s gave\n%d %s\nbut it should give %d with an error message in JSON", method, path, body, code, got, status)
	}
}

func TestAnEmptyList(t *testing.T) {
	check(t, fresh(t), "GET", "/tasks", "", 200, `[]`)
}

func TestAddingTasks(t *testing.T) {
	app := fresh(t)
	check(t, app, "POST", "/tasks", `{"title":"Learn Go"}`, 201, `{"id":1,"title":"Learn Go","done":false}`)
	check(t, app, "POST", "/tasks", `{"title":"Rest"}`, 201, `{"id":2,"title":"Rest","done":false}`)
	check(t, app, "GET", "/tasks", "", 200, `[{"id":1,"title":"Learn Go","done":false},{"id":2,"title":"Rest","done":false}]`)
}

func TestAddingBadly(t *testing.T) {
	refuses(t, fresh(t), "POST", "/tasks", `oops`, 400)
	refuses(t, fresh(t), "POST", "/tasks", `{"title":"  "}`, 422)
}

func TestFinishing(t *testing.T) {
	app := fresh(t)
	send(app, "POST", "/tasks", `{"title":"Learn Go"}`)
	check(t, app, "POST", "/tasks/1/done", "", 200, `{"id":1,"title":"Learn Go","done":true}`)
	check(t, app, "GET", "/tasks", "", 200, `[{"id":1,"title":"Learn Go","done":true}]`)
}

func TestDeleting(t *testing.T) {
	app := fresh(t)
	send(app, "POST", "/tasks", `{"title":"Learn Go"}`)
	check(t, app, "DELETE", "/tasks/1", "", 204, "")
	check(t, app, "GET", "/tasks", "", 200, `[]`)
}

func TestMissingTasks(t *testing.T) {
	for _, id := range []string{"9", "banana"} {
		refuses(t, fresh(t), "POST", "/tasks/"+id+"/done", "", 404)
		refuses(t, fresh(t), "DELETE", "/tasks/"+id, "", 404)
	}
}

func TestTasksSurviveARestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	app := start(t, path)
	send(app, "POST", "/tasks", `{"title":"Learn Go"}`)
	send(app, "POST", "/tasks", `{"title":"Rest"}`)
	send(app, "POST", "/tasks/2/done", "")

	again := start(t, path)
	check(t, again, "GET", "/tasks", "", 200, `[{"id":1,"title":"Learn Go","done":false},{"id":2,"title":"Rest","done":true}]`)
	check(t, again, "POST", "/tasks", `{"title":"Ship it"}`, 201, `{"id":3,"title":"Ship it","done":false}`)
}

func TestABrokenFileIsAnError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	if err := os.WriteFile(path, []byte("oops"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := NewApp(path); err == nil {
		t.Error("NewApp gave no error for a file full of nonsense")
	}
}

func TestManyPeopleAtOnce(t *testing.T) {
	app := fresh(t)

	var wg sync.WaitGroup
	for i := range 30 {
		wg.Go(func() { send(app, "POST", "/tasks", fmt.Sprintf(`{"title":"Task %d"}`, i)) })
	}
	wg.Wait()

	_, body := send(app, "GET", "/tasks", "")
	var tasks []struct{ ID int }
	if err := json.Unmarshal([]byte(body), &tasks); err != nil {
		t.Fatalf("the list isn't JSON: %s", body)
	}
	ids := map[int]bool{}
	for _, task := range tasks {
		ids[task.ID] = true
	}
	if len(ids) != 30 {
		t.Errorf("30 people added a task at once, but there are %d different ids. Is everything locked?", len(ids))
	}
}
```

```go solution
package exercise

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
)

// Task is something to do.
type Task struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

// app answers requests about the tasks in one file.
type app struct {
	path string

	mu    sync.Mutex
	last  int
	tasks []Task
}

// NewApp returns a to-do app that keeps its tasks in the file at path.
func NewApp(path string) (http.Handler, error) {
	a := &app{path: path, tasks: []Task{}}

	raw, err := os.ReadFile(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return nil, err
	default:
		if err := json.Unmarshal(raw, &a.tasks); err != nil {
			return nil, fmt.Errorf("reading %s: %w", path, err)
		}
	}
	for _, task := range a.tasks {
		a.last = max(a.last, task.ID)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /tasks", a.index)
	mux.HandleFunc("POST /tasks", a.create)
	mux.HandleFunc("POST /tasks/{id}/done", a.done)
	mux.HandleFunc("DELETE /tasks/{id}", a.delete)

	return mux, nil
}

func (a *app) index(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()

	respond(w, http.StatusOK, a.tasks)
}

func (a *app) create(w http.ResponseWriter, r *http.Request) {
	var form struct{ Title string }
	if err := json.NewDecoder(r.Body).Decode(&form); err != nil {
		fail(w, http.StatusBadRequest, "that isn't valid JSON")
		return
	}
	title := strings.TrimSpace(form.Title)
	if title == "" {
		fail(w, http.StatusUnprocessableEntity, "title is required")
		return
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	task := Task{ID: a.last + 1, Title: title}
	if err := a.save(append(slices.Clone(a.tasks), task)); err != nil {
		fail(w, http.StatusInternalServerError, "the task couldn't be saved")
		return
	}
	a.last = task.ID

	respond(w, http.StatusCreated, task)
}

func (a *app) done(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()

	i := a.find(r)
	if i < 0 {
		fail(w, http.StatusNotFound, "task not found")
		return
	}

	tasks := slices.Clone(a.tasks)
	tasks[i].Done = true
	if err := a.save(tasks); err != nil {
		fail(w, http.StatusInternalServerError, "the task couldn't be saved")
		return
	}

	respond(w, http.StatusOK, tasks[i])
}

func (a *app) delete(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()

	i := a.find(r)
	if i < 0 {
		fail(w, http.StatusNotFound, "task not found")
		return
	}
	if err := a.save(slices.Delete(slices.Clone(a.tasks), i, i+1)); err != nil {
		fail(w, http.StatusInternalServerError, "the task couldn't be deleted")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// find returns the position of the task that r is about, or -1. Lock before
// calling it.
func (a *app) find(r *http.Request) int {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		return -1
	}

	return slices.IndexFunc(a.tasks, func(task Task) bool { return task.ID == id })
}

// save writes tasks to the file, and keeps them once that has worked. Lock
// before calling it.
func (a *app) save(tasks []Task) error {
	raw, err := json.Marshal(tasks)
	if err != nil {
		return err
	}
	if err := os.WriteFile(a.path+".tmp", raw, 0o644); err != nil {
		return err
	}
	if err := os.Rename(a.path+".tmp", a.path); err != nil {
		return err
	}
	a.tasks = tasks

	return nil
}

func fail(w http.ResponseWriter, status int, message string) {
	respond(w, status, map[string]string{"error": message})
}

func respond(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
```
