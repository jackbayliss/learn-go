# Defer, panic and recover

`defer` means "do this when the function ends, however it ends". It does the job of `finally`.

```php
$file = fopen("a.txt", "r");
try {
    // use it
} finally {
    fclose($file);
}
```

```go
file, err := os.Open("a.txt")
if err != nil {
	return err
}
defer file.Close()

// use it
```

The nice part is that opening and closing sit next to each other. You can't forget it, and it runs whichever `return` you take.

## Last in, first out

```go guess
package main

import "fmt"

func main() {
	defer fmt.Println("3: turn off the lights")
	defer fmt.Println("2: wash up")

	fmt.Println("1: cook")
}
```

```want
1: cook
2: wash up
3: turn off the lights
```

```go trace
package main

import "fmt"

func main() {
	defer fmt.Println("lights off")
	defer fmt.Println("wash up")

	fmt.Println("cook")
}
```

```steps
"lights off" => `defer` doesn't run it. It goes on a pile, for later.
waiting 1 = lights off

"wash up" => This one goes on top of the pile.
waiting 2 = wash up
waiting 1 = lights off

"cook" => An ordinary line, so it runs now.
waiting 2 = wash up
waiting 1 = lights off
prints cook

"wash up" => The function is ending. Go takes from the **top** of the pile.
waiting 1 = lights off
prints cook
prints wash up

"lights off" => Then the next one down, until the pile is empty.
prints cook
prints wash up
prints lights off
```

They run in reverse order, which makes sense: you undo things in the opposite order to doing them.

```quiz
When does a deferred call run?

- [ ] At the end of the `if` or `for` it's inside
- [x] When the function it's in returns
- [ ] When the program ends
> It waits for the **function**. So a `defer` inside a loop piles up until the whole function finishes.
```

The oven is being left on. Fix it by adding one word and moving one line.

```go try
package main

import "fmt"

func bake(burnt bool) {
	fmt.Println("Oven on")

	if burnt {
		fmt.Println("Burnt it")
		return
	}

	fmt.Println("Cake!")
	fmt.Println("Oven off")
}

func main() {
	bake(true)
}
```

```want
Oven on
Burnt it
Oven off
```

```go answer
package main

import "fmt"

func bake(burnt bool) {
	fmt.Println("Oven on")
	defer fmt.Println("Oven off")

	if burnt {
		fmt.Println("Burnt it")
		return
	}

	fmt.Println("Cake!")
}

func main() {
	bake(true)
}
```

## Panic

You've met panics: going past the end of a slice, or using a nil pointer. They stop the program. You can cause one yourself with `panic("message")`.

**A panic isn't an exception.** It means "the programmer made a mistake", not "the user typed something wrong". For anything you expect to happen, return an error.

```quiz
A visitor submits a form with no email address. What should your code do?

- [ ] `panic("no email")`
- [x] Return an error
- [ ] `defer` the problem
> Visitors do that every day. Panics are for things that should be impossible.
```

## Recover

A web server can't die because one page has a bug. So it catches the panic, with `recover` inside a deferred function:

```go guess
package main

import "fmt"

func handle(work func()) {
	defer func() {
		if problem := recover(); problem != nil {
			fmt.Println("500 Server Error:", problem)
		}
	}()

	work()
	fmt.Println("200 OK")
}

func main() {
	handle(func() { fmt.Println("Hello") })
	handle(func() { panic("a bug") })
	fmt.Println("Still running")
}
```

```want
Hello
200 OK
500 Server Error: a bug
Still running
```

`defer func() { ... }()` makes a function with no name and defers calling it. Those last `()` are the call, and forgetting them is a classic slip.

`recover` gives back whatever was passed to `panic`, or `nil` if nothing went wrong. It only works inside a deferred function.

## Naming what you return

There's one problem left. A deferred function runs after `return`, so how can it change the result? You **name** the return value:

```go
func (h Handler) Respond(r *Request) (res *Response) {
	defer func() {
		if value := recover(); value != nil {
			res = r.state.kernel.renderError(r, recovered(value), 0)
		}
	}()
```

That's real code from `web/web.go`. Look at `(res *Response)` at the end of the first line. Now `res` is a variable that exists from the start, and setting it in the `defer` changes what comes back.

That's the piece of go-framework that turns a crash in your handler into an error page.

## Your turn

1. `Safely(work func()) (err error)` runs `work`. If it panics, return an error that includes what it said. Otherwise return nil.
2. `Use(file *File, work func() error) error` opens the file, runs `work`, and returns its error. The file must **always** be closed, even if `work` fails or panics.

`File` is made for you, with `Open` and `Close` methods.

```hint
`Safely` already names its result `err`. In the deferred function, set it with `err = fmt.Errorf("panic: %v", problem)`.
```

```hint
`Use` is three lines: open, defer the close, and `return work()`. It doesn't need `recover`.
```

```go starter
package exercise

// File is a pretend file that remembers what happened to it.
type File struct {
	Log []string
}

// Open opens the file.
func (f *File) Open() { f.Log = append(f.Log, "open") }

// Close closes the file.
func (f *File) Close() { f.Log = append(f.Log, "close") }

// Safely runs work, and turns a panic into an error.
func Safely(work func()) (err error) {
	work()

	return nil
}

// Use opens file, runs work, and always closes the file afterwards.
func Use(file *File, work func() error) error {
	return nil
}
```

```go test
package exercise

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

func TestUseOpensWorksThenCloses(t *testing.T) {
	file := &File{}
	err := Use(file, func() error {
		file.Log = append(file.Log, "work")
		return nil
	})
	if want := []string{"open", "work", "close"}; err != nil || !slices.Equal(file.Log, want) {
		t.Errorf("the file saw %v with the error %v, but it should see %v and nil", file.Log, err, want)
	}
}

func TestUseHandsOnTheError(t *testing.T) {
	file, problem := &File{}, errors.New("disk full")
	if err := Use(file, func() error { return problem }); err != problem {
		t.Errorf("Use gave the error %v, but it should hand on %v", err, problem)
	}
	if want := []string{"open", "close"}; !slices.Equal(file.Log, want) {
		t.Errorf("the file saw %v, but it should see %v even when the work fails", file.Log, want)
	}
}

func TestUseClosesAfterAPanic(t *testing.T) {
	file := &File{}
	func() {
		defer func() { recover() }()
		Use(file, func() error { panic("oh no") })
	}()
	if want := []string{"open", "close"}; !slices.Equal(file.Log, want) {
		t.Errorf("the file saw %v, but it should see %v even when the work panics", file.Log, want)
	}
}

func TestSafelyWhenAllIsWell(t *testing.T) {
	ran := false
	if err := Safely(func() { ran = true }); err != nil || !ran {
		t.Errorf("Safely gave the error %v with ran = %t, but it should run the work and give nil", err, ran)
	}
}

func TestSafelyTurnsAPanicIntoAnError(t *testing.T) {
	err := Safely(func() { panic("the roof fell in") })
	if err == nil || !strings.Contains(err.Error(), "the roof fell in") {
		t.Errorf("Safely gave the error %v, but it should include %q", err, "the roof fell in")
	}
}
```

```go solution
package exercise

import "fmt"

// File is a pretend file that remembers what happened to it.
type File struct {
	Log []string
}

// Open opens the file.
func (f *File) Open() { f.Log = append(f.Log, "open") }

// Close closes the file.
func (f *File) Close() { f.Log = append(f.Log, "close") }

// Safely runs work, and turns a panic into an error.
func Safely(work func()) (err error) {
	defer func() {
		if problem := recover(); problem != nil {
			err = fmt.Errorf("panic: %v", problem)
		}
	}()

	work()

	return nil
}

// Use opens file, runs work, and always closes the file afterwards.
func Use(file *File, work func() error) error {
	file.Open()
	defer file.Close()

	return work()
}
```
