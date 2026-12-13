# Project: a to-do app, part 2

The store works. Now put the web on top of it.

In Laravel your controller would reach for a facade or a model. In Go you hand the handlers what they need, by putting it in a struct:

```php
class TaskController
{
    public function __construct(
        private TaskStore $store,
    ) {}

    public function index() { /* ... */ }
}
```

```go
type Server struct {
	store *Store
}

func (s *Server) index(w http.ResponseWriter, r *http.Request) {
	// use s.store
}
```

It's constructor injection without a container. You make the store, then you make the server with it.

## A method as a handler

`HandleFunc` wants a function. A method will do, as long as you don't call it:

```tap
mux.HandleFunc("GET /tasks", s.index)
---
mux.HandleFunc => Registers a route.
"GET /tasks" => The method and path.
s.index => The method itself, tied to `s`. There are no `()`, so it isn't called yet.
---
Which part would break if you added `()` to it? => s.index
```

```quiz
What's the difference between `s.index` and `s.index(w, r)`?

- [x] The first is the function itself, and the second runs it now
- [ ] Nothing
- [ ] The first only works on pointers
> It's like `$this->index(...)` in PHP, which gives you the method as a closure.
```

## Turning errors into statuses

Both `Done` and `Delete` can fail with `ErrNotFound`. Rather than check it twice, write the rule down once:

```go try
package main

import (
	"errors"
	"fmt"
	"net/http"
)

var ErrNotFound = errors.New("task not found")

func status(err error) int {
	return http.StatusOK
}

func main() {
	fmt.Println(status(fmt.Errorf("finishing: %w", ErrNotFound)))
	fmt.Println(status(errors.New("disk full")))
}
```

```want
404
500
```

```go answer
package main

import (
	"errors"
	"fmt"
	"net/http"
)

var ErrNotFound = errors.New("task not found")

func status(err error) int {
	if errors.Is(err, ErrNotFound) {
		return http.StatusNotFound
	}

	return http.StatusInternalServerError
}

func main() {
	fmt.Println(status(fmt.Errorf("finishing: %w", ErrNotFound)))
	fmt.Println(status(errors.New("disk full")))
}
```

That's what `web.Fail(err)` does in go-framework. It looks inside the error and picks the right response.

```quiz
Someone sends `DELETE /tasks/banana`. What's a sensible answer?

- [ ] 500, because the id couldn't be read
- [x] 404, because there's no such task
- [ ] 200, because nothing needed deleting
> 500 means **your** code broke. Here they asked for something that doesn't exist.
```

## Your turn

The store is in the editor already. Write `NewServer(store *Store) http.Handler`:

| Request | Answer |
| --- | --- |
| `GET /tasks` | 200 and a list. `[]` when there are none, not `null` |
| `POST /tasks` with `{"title":"Rest"}` | 201 and the new task |
| `POST /tasks` with bad JSON | 400 and `{"error":"that isn't valid JSON"}` |
| `POST /tasks` with a blank title | 422 and `{"error":"title is required"}` |
| `POST /tasks/{id}/done` | 200 and the task |
| `DELETE /tasks/{id}` | 204 and no body |
| Either of those with an id that isn't there | 404 and `{"error":"task not found"}` |

Spaces don't count as a title, and spaces around a real one are trimmed.

```hint
Start with `type Server struct { store *Store }`, and a `NewServer` that makes a mux with four routes. Get `GET /tasks` passing before the others.
```

```hint
Write two helpers: `respond(w, status, data)` from the last lesson, and `fail(w, err)`, which picks 404 or 500 and sends `{"error": err.Error()}`.
```

```hint
When `strconv.Atoi` can't read the id, call `fail(w, ErrNotFound)` and return. For the 204, `w.WriteHeader(http.StatusNoContent)` is all you need.
```

```go starter
package exercise

import (
	"errors"
	"net/http"
	"slices"
	"sync"
)

// NewServer returns the to-do API.
func NewServer(store *Store) http.Handler {
	return http.NewServeMux()
}

// The store from the last lesson.

var ErrNotFound = errors.New("task not found")

type Task struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

type Store struct {
	mu    sync.Mutex
	last  int
	tasks []Task
}

func NewStore() *Store { return &Store{} }

func (s *Store) Add(title string) Task {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.last++
	task := Task{ID: s.last, Title: title}
	s.tasks = append(s.tasks, task)

	return task
}

func (s *Store) All() []Task {
	s.mu.Lock()
	defer s.mu.Unlock()

	return slices.Clone(s.tasks)
}

func (s *Store) Done(id int) (Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	i := s.find(id)
	if i < 0 {
		return Task{}, ErrNotFound
	}
	s.tasks[i].Done = true

	return s.tasks[i], nil
}

func (s *Store) Delete(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	i := s.find(id)
	if i < 0 {
		return ErrNotFound
	}
	s.tasks = slices.Delete(s.tasks, i, i+1)

	return nil
}

func (s *Store) find(id int) int {
	return slices.IndexFunc(s.tasks, func(task Task) bool { return task.ID == id })
}
```

```go test
package exercise

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func check(t *testing.T, server http.Handler, method, path, body string, status int, want string) {
	t.Helper()

	w := httptest.NewRecorder()
	server.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
	if got := strings.TrimSpace(w.Body.String()); w.Code != status || got != want {
		t.Errorf("%s %s %s gave\n%d %s\nbut it should give\n%d %s", method, path, body, w.Code, got, status, want)
	}
}

func filled() http.Handler {
	store := NewStore()
	store.Add("Learn Go")
	store.Add("Rest")

	return NewServer(store)
}

func TestListing(t *testing.T) {
	check(t, filled(), "GET", "/tasks", "", 200, `[{"id":1,"title":"Learn Go","done":false},{"id":2,"title":"Rest","done":false}]`)
}

func TestListingNothing(t *testing.T) {
	check(t, NewServer(NewStore()), "GET", "/tasks", "", 200, `[]`)
}

func TestAdding(t *testing.T) {
	server := filled()
	check(t, server, "POST", "/tasks", `{"title":"  Ship it "}`, 201, `{"id":3,"title":"Ship it","done":false}`)
	check(t, server, "POST", "/tasks/3/done", "", 200, `{"id":3,"title":"Ship it","done":true}`)
}

func TestAddingBadly(t *testing.T) {
	check(t, filled(), "POST", "/tasks", `oops`, 400, `{"error":"that isn't valid JSON"}`)
	check(t, filled(), "POST", "/tasks", `{"title":"   "}`, 422, `{"error":"title is required"}`)
}

func TestFinishing(t *testing.T) {
	server := filled()
	check(t, server, "POST", "/tasks/1/done", "", 200, `{"id":1,"title":"Learn Go","done":true}`)
	check(t, server, "GET", "/tasks", "", 200, `[{"id":1,"title":"Learn Go","done":true},{"id":2,"title":"Rest","done":false}]`)
}

func TestDeleting(t *testing.T) {
	server := filled()
	check(t, server, "DELETE", "/tasks/1", "", 204, "")
	check(t, server, "GET", "/tasks", "", 200, `[{"id":2,"title":"Rest","done":false}]`)
}

func TestMissingTasks(t *testing.T) {
	for _, id := range []string{"99", "banana"} {
		check(t, filled(), "POST", "/tasks/"+id+"/done", "", 404, `{"error":"task not found"}`)
		check(t, filled(), "DELETE", "/tasks/"+id, "", 404, `{"error":"task not found"}`)
	}
}
```

```go solution
package exercise

import (
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
)

// Server answers requests about the tasks in a store.
type Server struct {
	store *Store
}

// NewServer returns the to-do API.
func NewServer(store *Store) http.Handler {
	s := &Server{store: store}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /tasks", s.index)
	mux.HandleFunc("POST /tasks", s.create)
	mux.HandleFunc("POST /tasks/{id}/done", s.done)
	mux.HandleFunc("DELETE /tasks/{id}", s.delete)

	return mux
}

func (s *Server) index(w http.ResponseWriter, r *http.Request) {
	tasks := s.store.All()
	if tasks == nil {
		tasks = []Task{}
	}

	respond(w, http.StatusOK, tasks)
}

func (s *Server) create(w http.ResponseWriter, r *http.Request) {
	var form struct{ Title string }
	if err := json.NewDecoder(r.Body).Decode(&form); err != nil {
		respond(w, http.StatusBadRequest, map[string]string{"error": "that isn't valid JSON"})
		return
	}

	title := strings.TrimSpace(form.Title)
	if title == "" {
		respond(w, http.StatusUnprocessableEntity, map[string]string{"error": "title is required"})
		return
	}

	respond(w, http.StatusCreated, s.store.Add(title))
}

func (s *Server) done(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		fail(w, ErrNotFound)
		return
	}

	task, err := s.store.Done(id)
	if err != nil {
		fail(w, err)
		return
	}

	respond(w, http.StatusOK, task)
}

func (s *Server) delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		fail(w, ErrNotFound)
		return
	}

	if err := s.store.Delete(id); err != nil {
		fail(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func fail(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	if errors.Is(err, ErrNotFound) {
		status = http.StatusNotFound
	}

	respond(w, status, map[string]string{"error": err.Error()})
}

func respond(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// The store from the last lesson.

var ErrNotFound = errors.New("task not found")

type Task struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

type Store struct {
	mu    sync.Mutex
	last  int
	tasks []Task
}

func NewStore() *Store { return &Store{} }

func (s *Store) Add(title string) Task {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.last++
	task := Task{ID: s.last, Title: title}
	s.tasks = append(s.tasks, task)

	return task
}

func (s *Store) All() []Task {
	s.mu.Lock()
	defer s.mu.Unlock()

	return slices.Clone(s.tasks)
}

func (s *Store) Done(id int) (Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	i := s.find(id)
	if i < 0 {
		return Task{}, ErrNotFound
	}
	s.tasks[i].Done = true

	return s.tasks[i], nil
}

func (s *Store) Delete(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	i := s.find(id)
	if i < 0 {
		return ErrNotFound
	}
	s.tasks = slices.Delete(s.tasks, i, i+1)

	return nil
}

func (s *Store) find(id int) int {
	return slices.IndexFunc(s.tasks, func(task Task) bool { return task.ID == id })
}
```
