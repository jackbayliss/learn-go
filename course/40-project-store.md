# Project: a to-do app, part 1

This is the one you've been working towards. Over four lessons you'll build a to-do app with an API that saves to disk. Then you'll write it again with nothing to help you.

Before any code, decide what it does:

| Request | Does |
| --- | --- |
| `GET /tasks` | Lists them |
| `POST /tasks` | Adds one |
| `POST /tasks/{id}/done` | Ticks one off |
| `DELETE /tasks/{id}` | Removes one |

## Start in the middle

Don't start with HTTP. Start with the part that has nothing to do with the web: a **store** that looks after the tasks. It's easy to test, and the rest sits on top of it.

```go
type Task struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}
```

```quiz
A web app's store is one struct that every request shares. What does it need?

- [ ] A copy for each request
- [x] A mutex
- [ ] Nothing, Go handles it
> Each request runs on its own goroutine, and they all change the same slice. You know this one.
```

```quiz
`Done(id)` is asked for a task that doesn't exist. What should it give back?

- [ ] `nil`, since nothing needed doing
- [ ] A panic
- [x] An error the caller can recognise, such as `ErrNotFound`
> The web part needs to turn it into a 404. With a named error, `errors.Is` can tell it apart from any other problem.
```

## Finding a task in a slice

To change a task inside a slice, you need its **position**. This one looks right, but doesn't work:

```go guess
package main

import "fmt"

type Task struct {
	Title string
	Done  bool
}

func main() {
	tasks := []Task{{Title: "Learn Go"}}

	for _, task := range tasks {
		task.Done = true
	}

	fmt.Println(tasks[0].Done)
}
```

```want
false
```

`range` gives you a **copy** of each item. You ticked off the copy. Fix it by using the position:

```go try
package main

import "fmt"

type Task struct {
	Title string
	Done  bool
}

func main() {
	tasks := []Task{{Title: "Learn Go"}, {Title: "Rest"}}

	for _, task := range tasks {
		task.Done = true
	}

	fmt.Println(tasks)
}
```

```want
[{Learn Go true} {Rest true}]
```

```go answer
package main

import "fmt"

type Task struct {
	Title string
	Done  bool
}

func main() {
	tasks := []Task{{Title: "Learn Go"}, {Title: "Rest"}}

	for i := range tasks {
		tasks[i].Done = true
	}

	fmt.Println(tasks)
}
```

Go has a helper for finding that position. `slices.IndexFunc` gives you the place of the first match, or -1:

```go run
package main

import (
	"fmt"
	"slices"
)

func main() {
	names := []string{"Ann", "Bob", "Cat"}

	i := slices.IndexFunc(names, func(name string) bool { return name == "Bob" })
	fmt.Println(i)

	names = slices.Delete(names, i, i+1)
	fmt.Println(names)
}
```

`slices.Delete(names, i, i+1)` takes out everything from `i` up to, but not including, `i+1`. That's one item.

## Your turn

Write the store:

- `NewStore() *Store`
- `Add(title string) Task` gives it the next id, starting at 1, and returns it. Ids are **never used twice**, even after a delete.
- `All() []Task` returns a copy of them, in the order they were added. Changing what it returns mustn't change the store.
- `Done(id int) (Task, error)` ticks one off and returns it.
- `Delete(id int) error`

A missing id gives `ErrNotFound`. Everything must be safe to use from many goroutines.

```hint
The struct: `mu sync.Mutex`, `last int` and `tasks []Task`. Each `Add` does `s.last++` and uses that as the id.
```

```hint
`Done` and `Delete` both need to find a task. Write one private helper, `find(id int) int`, that returns its position or -1. It mustn't lock, because its callers already have.
```

```hint
`All` is `return slices.Clone(s.tasks)`, after locking.
```

```go starter
package exercise

import "errors"

// ErrNotFound means there is no task with that id.
var ErrNotFound = errors.New("task not found")

// Task is something to do.
type Task struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

// Store looks after the tasks. It's safe to share between goroutines.
type Store struct {
}
```

```go test
package exercise

import (
	"errors"
	"slices"
	"sync"
	"testing"
)

func TestAddGivesEachTaskAnID(t *testing.T) {
	store := NewStore()
	first, second := store.Add("Learn Go"), store.Add("Rest")
	if first != (Task{ID: 1, Title: "Learn Go"}) || second != (Task{ID: 2, Title: "Rest"}) {
		t.Errorf("Add gave %+v then %+v, but the ids should be 1 and 2", first, second)
	}
	if got, want := store.All(), []Task{first, second}; !slices.Equal(got, want) {
		t.Errorf("All gave %+v, but it should give %+v", got, want)
	}
}

func TestAllReturnsACopy(t *testing.T) {
	store := NewStore()
	store.Add("Learn Go")
	store.All()[0].Title = "Changed"
	if got := store.All()[0].Title; got != "Learn Go" {
		t.Errorf("changing what All returned renamed the real task to %q", got)
	}
}

func TestDone(t *testing.T) {
	store := NewStore()
	store.Add("Learn Go")
	store.Add("Rest")
	if got, err := store.Done(2); err != nil || got != (Task{ID: 2, Title: "Rest", Done: true}) {
		t.Errorf("Done(2) gave %+v with the error %v", got, err)
	}
	if all := store.All(); all[0].Done || !all[1].Done {
		t.Errorf("after Done(2) the store holds %+v", all)
	}
}

func TestDelete(t *testing.T) {
	store := NewStore()
	store.Add("Learn Go")
	store.Add("Rest")
	if err := store.Delete(1); err != nil {
		t.Errorf("Delete(1) gave the error %v", err)
	}
	if all := store.All(); len(all) != 1 || all[0].ID != 2 {
		t.Errorf("after Delete(1) the store holds %+v", all)
	}
}

func TestIDsAreNeverUsedTwice(t *testing.T) {
	store := NewStore()
	store.Add("Learn Go")
	store.Add("Rest")
	store.Delete(2)
	if got := store.Add("Again"); got.ID != 3 {
		t.Errorf("after deleting task 2, the next one got id %d, but it should be 3", got.ID)
	}
}

func TestMissingTasks(t *testing.T) {
	store := NewStore()
	if _, err := store.Done(9); !errors.Is(err, ErrNotFound) {
		t.Errorf("Done(9) gave the error %v, but it should be ErrNotFound", err)
	}
	if err := store.Delete(9); !errors.Is(err, ErrNotFound) {
		t.Errorf("Delete(9) gave the error %v, but it should be ErrNotFound", err)
	}
}

func TestManyAtOnce(t *testing.T) {
	store := NewStore()

	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() { store.Add("x") })
	}
	wg.Wait()

	ids := map[int]bool{}
	for _, task := range store.All() {
		ids[task.ID] = true
	}
	if len(ids) != 100 {
		t.Errorf("100 goroutines added one each, but there are %d different ids", len(ids))
	}
}
```

```go solution
package exercise

import (
	"errors"
	"slices"
	"sync"
)

// ErrNotFound means there is no task with that id.
var ErrNotFound = errors.New("task not found")

// Task is something to do.
type Task struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

// Store looks after the tasks. It's safe to share between goroutines.
type Store struct {
	mu    sync.Mutex
	last  int
	tasks []Task
}

// NewStore returns an empty store.
func NewStore() *Store {
	return &Store{}
}

// Add saves a new task and returns it.
func (s *Store) Add(title string) Task {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.last++
	task := Task{ID: s.last, Title: title}
	s.tasks = append(s.tasks, task)

	return task
}

// All returns every task, oldest first.
func (s *Store) All() []Task {
	s.mu.Lock()
	defer s.mu.Unlock()

	return slices.Clone(s.tasks)
}

// Done ticks off a task and returns it.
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

// Delete removes a task.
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

// find returns the position of a task, or -1. Lock before calling it.
func (s *Store) find(id int) int {
	return slices.IndexFunc(s.tasks, func(task Task) bool { return task.ID == id })
}
```
