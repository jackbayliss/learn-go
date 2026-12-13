# Project: a to-do app, part 3

Restart the app, and every task is gone. They only lived in memory. So save them to a file.

```php
$text = file_get_contents("tasks.json");
file_put_contents("tasks.json", $text);
```

```go
raw, err := os.ReadFile("tasks.json")
err = os.WriteFile("tasks.json", raw, 0o644)
```

`0o644` is the file's permissions, the same 644 you'd use with `chmod`. Both work with `[]byte`, which is just what the `json` package uses.

## The first time you run it

```go guess
package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

func main() {
	_, err := os.ReadFile("tasks.json")

	fmt.Println(err != nil)
	fmt.Println(errors.Is(err, fs.ErrNotExist))
}
```

```want
true
true
```

There's no file yet, which is an error, but a perfectly normal one. A brand new app should start with no tasks, not crash.

```quiz
`tasks.json` exists, but it's full of nonsense. What should the app do when it starts?

- [ ] Start with no tasks
- [x] Refuse to start, and say why
- [ ] Delete the file
> If it started empty, the next save would wipe out whatever was in there. Missing is fine. Broken is not.
```

Put the whole check together:

```go order
package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

func load(path string) (string, error) {
	raw, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return "nothing yet", nil
	}

	return string(raw), err
}

func main() {
	text, err := load("tasks.json")
	if err != nil {
		fmt.Println("can't start:", err)
		return
	}
	fmt.Println("loaded:", text)
}
```

```want
loaded: nothing yet
```

## Saving without breaking it

What if the power goes off halfway through writing? You'd be left with half a file.

The trick is to write a **different** file first, and then rename it over the old one. A rename happens all at once, so the real file is always either the old version or the new one.

```tap
os.WriteFile(path+".tmp", raw, 0o644)
os.Rename(path+".tmp", path)
---
path+".tmp" => A file next to the real one. If this goes wrong, the real one isn't touched.
raw => The new contents.
0o644 => The permissions.
os.Rename => Swaps the new file in, all at once.
path) => The real file, which is replaced.
---
Which step replaces the real file? => os.Rename
```

```quiz
`Add` puts the task in memory, but then saving it fails. What should `Add` do?

- [ ] Ignore it, the task is in memory
- [x] Return the error, so the person finds out
- [ ] Panic
> Otherwise they see "saved", and it's gone tomorrow. So `Add` needs to return an error now.
```

## Undo it if the save fails

There's a subtle problem left. If the save fails, the task is still in memory, so memory and disk disagree.

The clean way is to work on a **copy**, save that, and only keep it once the save has worked:

```go
tasks := append(slices.Clone(s.tasks), task)
if err := s.save(tasks); err != nil {
	return Task{}, err
}
s.tasks = tasks
```

It's a database transaction in four lines.

## Finding the highest id

When you load the tasks, you need to know the highest id in there, so the next one can be higher. `max` gives back the bigger of two numbers, so keep the best so far as you loop:

```go run
package main

import "fmt"

func main() {
	last := 0
	for _, id := range []int{3, 8, 5} {
		last = max(last, id)
	}

	fmt.Println(last)
}
```

## Your turn

Give the store a file:

- `Open(path string) (*Store, error)` loads the tasks. A missing file means an empty store. A broken one is an error that mentions the path.
- `Add(title string) (Task, error)`
- `Done(id int) (Task, error)`
- `Delete(id int) error`
- `All() []Task`

Every change is on disk by the time the method returns. If saving fails, nothing in memory changes.

Open the same path again, and the tasks are back. New ones must still get ids that aren't in use.

Two things make this easier than last time: you can work out the next id from the highest one you loaded, and it's fine for an id to come back after a restart if its task was deleted.

```hint
`Open` reads the file, returns an empty store for `fs.ErrNotExist`, and wraps any other error with `fmt.Errorf("opening %s: %w", path, err)`. Then `json.Unmarshal` into the tasks, and wrap that error too.
```

```hint
Write `save(tasks []Task) error`: marshal, write to the temporary file, rename, then set `s.tasks = tasks`. Now every method makes a changed copy and hands it to `save`.
```

```hint
In `Done`: `tasks := slices.Clone(s.tasks)`, `tasks[i].Done = true`, then save. Setting it on `s.tasks[i]` would change memory before the save.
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

// Store keeps tasks in a JSON file. It's safe to share between goroutines.
type Store struct {
}

// Open returns the store kept in the file at path.
func Open(path string) (*Store, error) {
	return &Store{}, nil
}
```

```go test
package exercise

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func open(t *testing.T, path string) *Store {
	t.Helper()

	store, err := Open(path)
	if err != nil {
		t.Fatalf("Open gave the error %v", err)
	}

	return store
}

func add(t *testing.T, store *Store, title string) Task {
	t.Helper()

	task, err := store.Add(title)
	if err != nil {
		t.Fatalf("Add(%q) gave the error %v", title, err)
	}

	return task
}

func TestANewStoreIsEmpty(t *testing.T) {
	if all := open(t, filepath.Join(t.TempDir(), "tasks.json")).All(); len(all) != 0 {
		t.Errorf("a new store holds %+v", all)
	}
}

func TestTasksComeBack(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	store := open(t, path)
	add(t, store, "Learn Go")
	add(t, store, "Rest")
	add(t, store, "Ship it")
	if _, err := store.Done(1); err != nil {
		t.Errorf("Done(1) gave the error %v", err)
	}
	if err := store.Delete(2); err != nil {
		t.Errorf("Delete(2) gave the error %v", err)
	}

	want := []Task{{ID: 1, Title: "Learn Go", Done: true}, {ID: 3, Title: "Ship it"}}
	if got := store.All(); !slices.Equal(got, want) {
		t.Errorf("the store holds %+v, but it should hold %+v", got, want)
	}
	if got := open(t, path).All(); !slices.Equal(got, want) {
		t.Errorf("opened again, it holds %+v, but it should hold %+v", got, want)
	}
	if got := add(t, open(t, path), "More"); got.ID != 4 {
		t.Errorf("after opening it again, the next id is %d, but it should be 4", got.ID)
	}
}

func TestABrokenFileIsAnError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	if err := os.WriteFile(path, []byte("oops"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(path); err == nil || !strings.Contains(err.Error(), "tasks.json") {
		t.Errorf("Open gave the error %v, but it should fail and mention tasks.json", err)
	}
	if raw, _ := os.ReadFile(path); string(raw) != "oops" {
		t.Errorf("Open changed the broken file to %q", raw)
	}
}

func TestAFailedSaveChangesNothing(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "missing")
	store := open(t, filepath.Join(dir, "tasks.json"))
	if _, err := store.Add("Learn Go"); err == nil {
		t.Error("Add gave no error, but there's no folder to save in")
	}
	if all := store.All(); len(all) != 0 {
		t.Errorf("the save failed, but the store holds %+v", all)
	}
}

func TestMissingTasks(t *testing.T) {
	store := open(t, filepath.Join(t.TempDir(), "tasks.json"))
	if _, err := store.Done(9); !errors.Is(err, ErrNotFound) {
		t.Errorf("Done(9) gave the error %v, but it should be ErrNotFound", err)
	}
	if err := store.Delete(9); !errors.Is(err, ErrNotFound) {
		t.Errorf("Delete(9) gave the error %v, but it should be ErrNotFound", err)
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
	"os"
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

// Store keeps tasks in a JSON file. It's safe to share between goroutines.
type Store struct {
	path string

	mu    sync.Mutex
	last  int
	tasks []Task
}

// Open returns the store kept in the file at path.
func Open(path string) (*Store, error) {
	s := &Store{path: path}

	raw, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, fmt.Errorf("opening %s: %w", path, err)
	}
	if err := json.Unmarshal(raw, &s.tasks); err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}
	for _, task := range s.tasks {
		s.last = max(s.last, task.ID)
	}

	return s, nil
}

// All returns every task, oldest first.
func (s *Store) All() []Task {
	s.mu.Lock()
	defer s.mu.Unlock()

	return slices.Clone(s.tasks)
}

// Add saves a new task and returns it.
func (s *Store) Add(title string) (Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	task := Task{ID: s.last + 1, Title: title}
	if err := s.save(append(slices.Clone(s.tasks), task)); err != nil {
		return Task{}, err
	}
	s.last = task.ID

	return task, nil
}

// Done ticks off a task and returns it.
func (s *Store) Done(id int) (Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	i := s.find(id)
	if i < 0 {
		return Task{}, ErrNotFound
	}

	tasks := slices.Clone(s.tasks)
	tasks[i].Done = true
	if err := s.save(tasks); err != nil {
		return Task{}, err
	}

	return tasks[i], nil
}

// Delete removes a task.
func (s *Store) Delete(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	i := s.find(id)
	if i < 0 {
		return ErrNotFound
	}

	return s.save(slices.Delete(slices.Clone(s.tasks), i, i+1))
}

// find returns the position of a task, or -1. Lock before calling it.
func (s *Store) find(id int) int {
	return slices.IndexFunc(s.tasks, func(task Task) bool { return task.ID == id })
}

// save writes tasks to the file, and keeps them once that has worked. Lock
// before calling it.
func (s *Store) save(tasks []Task) error {
	raw, err := json.Marshal(tasks)
	if err != nil {
		return err
	}
	if err := os.WriteFile(s.path+".tmp", raw, 0o644); err != nil {
		return err
	}
	if err := os.Rename(s.path+".tmp", s.path); err != nil {
		return err
	}
	s.tasks = tasks

	return nil
}
```
