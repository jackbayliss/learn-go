# Telling errors apart

In PHP you catch different exception classes. In Go you ask the error what it is.

First, the easy kind: an error with a name. It's called a **sentinel**.

```go run
package main

import (
	"errors"
	"fmt"
)

var ErrNotFound = errors.New("not found")

func find(id int) (string, error) {
	if id != 7 {
		return "", ErrNotFound
	}

	return "Gizmo", nil
}

func main() {
	_, err := find(8)
	if errors.Is(err, ErrNotFound) {
		fmt.Println("Show a 404 page")
	}
}
```

It's a variable at the top level, so everyone compares against the same one. Names like this start with `Err`.

## Adding detail without losing it

"not found" isn't much help in a log. You want to say **what** wasn't found, and still be able to ask `errors.Is`. That's what `%w` does. It wraps one error inside another.

```go guess
package main

import (
	"errors"
	"fmt"
)

var ErrNotFound = errors.New("not found")

func main() {
	err := fmt.Errorf("loading post %d: %w", 42, ErrNotFound)

	fmt.Println(err)
	fmt.Println(err == ErrNotFound)
	fmt.Println(errors.Is(err, ErrNotFound))
}
```

```want
loading post 42: not found
false
true
```

`==` says they're different, because one is wrapped around the other. `errors.Is` looks inside. It's like `$e->getPrevious()`, checked all the way down.

```quiz
What's the difference between `%w` and `%v` in `fmt.Errorf`?

- [x] `%w` keeps the original error inside, and `%v` only copies its text
- [ ] `%w` is for warnings
- [ ] Nothing
> Both print the same message. But after `%v`, `errors.Is` can't find the original.
```

```go try
package main

import (
	"errors"
	"fmt"
)

var ErrOffline = errors.New("the network is down")

func send() error {
	return fmt.Errorf("sending email: %v", ErrOffline)
}

func main() {
	if err := send(); errors.Is(err, ErrOffline) {
		fmt.Println("Will try again later")
	} else {
		fmt.Println("Giving up:", err)
	}
}
```

```want
Will try again later
```

```go answer
package main

import (
	"errors"
	"fmt"
)

var ErrOffline = errors.New("the network is down")

func send() error {
	return fmt.Errorf("sending email: %w", ErrOffline)
}

func main() {
	if err := send(); errors.Is(err, ErrOffline) {
		fmt.Println("Will try again later")
	} else {
		fmt.Println("Giving up:", err)
	}
}
```

## Errors that carry data

`error` is an interface with one method:

```go
type error interface {
	Error() string
}
```

So any type with an `Error() string` method is an error. Give it fields, and it can carry whatever you need:

```go run
package main

import (
	"errors"
	"fmt"
)

type StatusError struct {
	Status  int
	Message string
}

func (e *StatusError) Error() string {
	return e.Message
}

func load() error {
	return fmt.Errorf("loading page: %w", &StatusError{Status: 403, Message: "members only"})
}

func main() {
	err := load()

	if failure, ok := errors.AsType[*StatusError](err); ok {
		fmt.Println("Status", failure.Status)
	}
}
```

`errors.AsType[*StatusError](err)` means "is there one of these anywhere inside? Give it to me." It's comma ok again.

```tap
if failure, ok := errors.AsType[*StatusError](err); ok {
---
failure => The error it found, as a real `*StatusError`, so you can use its fields.
ok => Whether it found one.
errors.AsType => Searches an error, and everything wrapped inside it.
[*StatusError] => The type to look for.
(err) => The error to look in.
ok => Only run the block if it found one.
---
Which part would change to look for a different kind of error? => [*StatusError]
Which one would you read `.Status` from? => failure
```

The square brackets pass a **type**, which is what the generics lessons are about. In older code you'll see `errors.As(err, &failure)`, which does the same job.

```quiz
You have an error and want to read its `Status` field. Which one?

- [ ] `errors.Is`
- [x] `errors.AsType`
- [ ] `err.Status`
> `Is` answers "is it this exact error?" `AsType` finds one of that type and gives it to you, so you can use its fields.
```

## Several at once

`errors.Join` bundles errors together, which suits checking a whole form or config. `errors.Is` and `errors.AsType` look through all of them.

```go
return errors.Join(errName, errEmail)
```

go-framework uses it at startup to show every broken route in one go, rather than one at a time.

## Your turn

This is a small version of how go-framework picks a status code for any error.

1. Finish `Find`. For a missing id, return an error that reads `post 9: not found` and still passes `errors.Is(err, ErrNotFound)`.
2. Give `StatusError` its `Error` method, returning the message.
3. Write `StatusOf(err error) int`:
   - `nil` gives 200
   - A `*StatusError` anywhere inside gives its `Status`
   - `ErrNotFound` anywhere inside gives 404
   - Anything else gives 500

```hint
In `Find`, use comma ok on the map, then `fmt.Errorf("post %d: %w", id, ErrNotFound)`.
```

```hint
`StatusOf` is four checks that each return early. Start with `if err == nil { return 200 }`.
```

```go starter
package exercise

import "errors"

// ErrNotFound means there is nothing with that id.
var ErrNotFound = errors.New("not found")

// StatusError is an error that knows its HTTP status.
type StatusError struct {
	Status  int
	Message string
}

// Find returns the title of a post.
func Find(posts map[int]string, id int) (string, error) {
	return posts[id], nil
}

// StatusOf returns the HTTP status for err.
```

```go test
package exercise

import (
	"errors"
	"fmt"
	"testing"
)

var posts = map[int]string{1: "Hello"}

func TestFindAPost(t *testing.T) {
	if title, err := Find(posts, 1); title != "Hello" || err != nil {
		t.Errorf("Find(1) gave %q and the error %v, but it should give %q and nil", title, err, "Hello")
	}
}

func TestFindWrapsNotFound(t *testing.T) {
	_, err := Find(posts, 9)
	if err == nil {
		t.Fatal("Find(9) gave no error, but there is no post 9")
	}
	if got, want := err.Error(), "post 9: not found"; got != want {
		t.Errorf("the error reads %q, but it should read %q", got, want)
	}
	if !errors.Is(err, ErrNotFound) {
		t.Error("errors.Is can't find ErrNotFound inside the error. Did you use %w?")
	}
}

func TestStatusOf(t *testing.T) {
	forbidden := &StatusError{Status: 403, Message: "members only"}
	for _, test := range []struct {
		name string
		err  error
		want int
	}{
		{"nil", nil, 200},
		{"a StatusError", forbidden, 403},
		{"a wrapped StatusError", fmt.Errorf("loading: %w", forbidden), 403},
		{"ErrNotFound", ErrNotFound, 404},
		{"a wrapped ErrNotFound", fmt.Errorf("loading: %w", ErrNotFound), 404},
		{"any other error", errors.New("disk full"), 500},
	} {
		if got := StatusOf(test.err); got != test.want {
			t.Errorf("StatusOf %s gave %d, but it should give %d", test.name, got, test.want)
		}
	}
}

func TestStatusErrorMessage(t *testing.T) {
	var err error = &StatusError{Status: 403, Message: "members only"}
	if err.Error() != "members only" {
		t.Errorf("Error() gave %q, but it should give the message", err.Error())
	}
}
```

```go solution
package exercise

import (
	"errors"
	"fmt"
)

// ErrNotFound means there is nothing with that id.
var ErrNotFound = errors.New("not found")

// StatusError is an error that knows its HTTP status.
type StatusError struct {
	Status  int
	Message string
}

// Error returns the message.
func (e *StatusError) Error() string {
	return e.Message
}

// Find returns the title of a post.
func Find(posts map[int]string, id int) (string, error) {
	title, ok := posts[id]
	if !ok {
		return "", fmt.Errorf("post %d: %w", id, ErrNotFound)
	}

	return title, nil
}

// StatusOf returns the HTTP status for err.
func StatusOf(err error) int {
	if err == nil {
		return 200
	}
	if failure, ok := errors.AsType[*StatusError](err); ok {
		return failure.Status
	}
	if errors.Is(err, ErrNotFound) {
		return 404
	}

	return 500
}
```
