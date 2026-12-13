# Functions as values

You can put a function in a variable, pass it around, and return it. PHP's closures do the same.

```php
$double = function (int $n): int {
    return $n * 2;
};

echo $double(21);
```

```go
double := func(n int) int {
	return n * 2
}

fmt.Println(double(21))
```

It's an ordinary `func` with no name. Its type is `func(int) int`.

## They remember what's around them

PHP makes you write `use ($count)`. Go just lets you use it, and it's the **real variable**, not a copy:

```go guess
package main

import "fmt"

func counter() func() int {
	count := 0

	return func() int {
		count++

		return count
	}
}

func main() {
	next := counter()
	fmt.Println(next(), next(), next())

	other := counter()
	fmt.Println(other())
}
```

```want
1 2 3
1
```

```go trace
package main

import "fmt"

func counter() func() int {
	count := 0

	return func() int {
		count++

		return count
	}
}

func main() {
	next := counter()
	fmt.Println("one:", next())
	fmt.Println("two:", next())
}
```

```steps
next := counter() => `main` calls `counter`.

count := 0 => `counter` makes a variable.
counter count = 0

return func() int { => It gives back a function that uses `count`. It isn't run yet.
counter count = 0

"one:" => `counter` finished long ago, but `count` is kept, because `next` still uses it.
main next = a function using count
counter count = 0

count++ => The first call to `next` adds one to the real `count`.
main next = a function using count
counter count = 1
prints one: 1

count++ => The second call finds it where the first one left it.
main next = a function using count
counter count = 2
prints one: 1
prints two: 2
```

`counter` gives back a function. Each one has its own `count`, which lives on for as long as the function does.

```quiz
What does `func counter() func() int` return?

- [ ] An int
- [x] A function that returns an int
- [ ] Two values
> Read it in order: it takes nothing, and gives back a `func() int`.
```

## Any number of arguments

Three dots means "as many as you like". Inside the function it's a slice. It's PHP's `...$names`.

```go run
package main

import "fmt"

func sum(numbers ...int) int {
	total := 0
	for _, n := range numbers {
		total += n
	}

	return total
}

func main() {
	fmt.Println(sum(1, 2, 3))

	scores := []int{10, 20}
	fmt.Println(sum(scores...))
}
```

To pass a slice you already have, put the dots **after** it. Make this compile:

```go try
package main

import "fmt"

func main() {
	names := []string{"Ann"}
	more := []string{"Bob", "Cat"}

	names = append(names, more)
	fmt.Println(names)
}
```

```want
[Ann Bob Cat]
```

```go answer
package main

import "fmt"

func main() {
	names := []string{"Ann"}
	more := []string{"Bob", "Cat"}

	names = append(names, more...)
	fmt.Println(names)
}
```

## Naming a function type

You can use `type` on a function too. This is real go-framework code, and it's the centre of the whole thing:

```go
type Handler func(r *Request) *Response
```

"A `Handler` is any function that takes a request and gives back a response." Your `posts.Store` fits, so it's a `Handler`.

```tap
type Handler func(r *Request) *Response
---
type Handler => A new type, called `Handler`.
func => It's a function, not a struct.
(r *Request) => One that takes a request...
*Response => ...and gives back a response.
---
A function that takes a `*Request` and returns a `string` isn't a `Handler`. Which part does it break? => *Response
```

And since it's a type, it can have **methods**. This looks like madness the first time:

```go run
package main

import "fmt"

type Handler func(name string) string

func (h Handler) Twice(name string) string {
	return h(name) + " " + h(name)
}

func main() {
	hello := Handler(func(name string) string { return "Hi " + name })

	fmt.Println(hello("Gizmo"))
	fmt.Println(hello.Twice("Gizmo"))
}
```

Inside the method, `h` **is** the function, so `h(name)` calls it.

```quiz
`type MiddlewareFunc func(r *Request, next Next) *Response` has a method `Handle` that just calls itself. What's that for?

- [x] It lets a plain function fit the `Middleware` interface
- [ ] It makes the function faster
- [ ] It's a mistake
> `Middleware` needs a `Handle` method. A bare function has none, so this type adds one. You'll see this trick in `net/http` too.
```

## Wrapping a function in another

This is all that middleware is. Take a function, return a new one that does something before and after:

```go run
package main

import "fmt"

type Handler func(name string) string

func shout(next Handler) Handler {
	return func(name string) string {
		return next(name) + "!!!"
	}
}

func main() {
	hello := func(name string) string { return "Hi " + name }

	fmt.Println(shout(hello)("Gizmo"))
	fmt.Println(shout(shout(hello))("Gizmo"))
}
```

## Looping backwards

You'll want this in a moment. `slices.Backward` goes through a slice from the end to the start:

```go run
package main

import (
	"fmt"
	"slices"
)

func main() {
	layers := []string{"first", "second", "third"}

	for _, layer := range slices.Backward(layers) {
		fmt.Println(layer)
	}
}
```

Why would you? Each wrap goes around the **outside** of what's there already. So whatever you wrap last ends up outermost, like the last layer of paper on a parcel.

## Your turn

Build a middleware pipeline.

1. `Prefix(text string) Middleware` returns a middleware that puts `text` in front of the response.
2. `(h Handler) Through(middleware ...Middleware) Handler` wraps the handler in all of them. The **first** one listed ends up on the **outside**, so its text comes first.

With a handler that returns `"home"`, going through `Prefix("a ")` and `Prefix("b ")` gives `"a b home"`.

```hint
`Prefix` returns a function that returns a function. The outer one is `func(next Handler) Handler`, and the inner one is `func(request string) string`.
```

```hint
To leave the first one outermost, wrap the last one first. `slices.Backward(middleware)` loops in reverse: `for _, m := range slices.Backward(middleware) {` then `h = m(h)`.
```

```go starter
package exercise

// Handler answers a request.
type Handler func(request string) string

// Middleware wraps a handler to do something before or after it.
type Middleware func(next Handler) Handler

// Prefix returns a middleware that puts text before the response.

// Through wraps the handler in middleware, with the first on the outside.
```

```go test
package exercise

import "testing"

func home(request string) string { return "home" + request }

func TestPrefix(t *testing.T) {
	if got := Prefix("a ")(home)("/1"); got != "a home/1" {
		t.Errorf("Prefix gave %q, but it should give %q", got, "a home/1")
	}
}

func TestThroughNothing(t *testing.T) {
	if got := Handler(home).Through()("/1"); got != "home/1" {
		t.Errorf("with no middleware it gave %q, but it should give %q", got, "home/1")
	}
}

func TestTheFirstIsOutermost(t *testing.T) {
	if got := Handler(home).Through(Prefix("a "), Prefix("b "), Prefix("c "))("/1"); got != "a b c home/1" {
		t.Errorf("it gave %q, but it should give %q", got, "a b c home/1")
	}
}

func TestMiddlewareCanStopEarly(t *testing.T) {
	reached := false
	page := Handler(func(string) string { reached = true; return "secret" })
	guard := func(next Handler) Handler {
		return func(request string) string { return "login" }
	}
	if got := page.Through(Prefix("> "), guard)("/1"); got != "> login" || reached {
		t.Errorf("it gave %q with reached = %t, but the guard should answer %q before the page runs", got, reached, "> login")
	}
}
```

```go solution
package exercise

import "slices"

// Handler answers a request.
type Handler func(request string) string

// Middleware wraps a handler to do something before or after it.
type Middleware func(next Handler) Handler

// Prefix returns a middleware that puts text before the response.
func Prefix(text string) Middleware {
	return func(next Handler) Handler {
		return func(request string) string {
			return text + next(request)
		}
	}
}

// Through wraps the handler in middleware, with the first on the outside.
func (h Handler) Through(middleware ...Middleware) Handler {
	for _, m := range slices.Backward(middleware) {
		h = m(h)
	}

	return h
}
```
