# Slices that share

Structs copy. Ints copy. So this should surprise you:

```go guess
package main

import "fmt"

func main() {
	original := []int{1, 2, 3}
	copied := original
	copied[0] = 99

	fmt.Println(original)
}
```

```want
[99 2 3]
```

The original changed. A slice doesn't hold its items. It holds a **pointer** to them, and copying the slice copies only the pointer.

```go trace
package main

import "fmt"

func main() {
	original := []int{1, 2, 3}
	copied := original
	copied[0] = 99
	fmt.Println(original)
}
```

```steps
original := => The three numbers live in memory. `original` is an arrow to them.
main original = → memory items
memory items = [1 2 3]

copied := => Go copies `original`. But `original` is an arrow, so now there are two arrows to the same place.
main original = → memory items
main copied = → memory items
memory items = [1 2 3]

copied[0] = 99 => Follow the arrow, and change the first one.
main original = → memory items
main copied = → memory items
memory items = [99 2 3]

fmt.Println => `original` looks in the same place, so it sees the 99.
main original = → memory items
main copied = → memory items
memory items = [99 2 3]
prints [99 2 3]
```

PHP arrays don't do this, so it's the biggest trap in Go for a PHP developer.

## What a slice really is

A slice is three small things:

| Part | Meaning |
| --- | --- |
| A pointer | Where the items live |
| `len` | How many you can see |
| `cap` | How many fit before it has to move |

The items live in an **array**, which has a fixed size. You can make one directly as `[3]int{1, 2, 3}`, with the size in the type. You rarely will, but every slice is a window onto one.

Maps and pointers share in the same way. Arrays, structs and numbers copy.

```quiz
You pass a slice to a function, and it sets `items[0] = "x"`. Does the caller see it?

- [x] Yes
- [ ] No, the function got a copy
- [ ] Only if you pass a pointer
> The function got a copy of the window, and both windows look at the same items.
```

## Append makes it stranger

```go guess
package main

import "fmt"

func main() {
	base := make([]string, 2, 10)
	base[0], base[1] = "a", "b"

	first := append(base, "FIRST")
	second := append(base, "SECOND")

	fmt.Println(first)
	fmt.Println(second)
}
```

```want
[a b SECOND]
[a b SECOND]
```

`make([]string, 2, 10)` makes a slice with 2 items and room for 10.

Since there's spare room, `append` writes straight into it. Both appends used the **same spot**, and the second overwrote the first.

With no spare room, `append` moves everything to a bigger array, and the problem disappears. So the bug comes and goes depending on size, which is what makes it nasty.

## The fix: clone

When two things must not affect each other, make a real copy:

```go
copied := slices.Clone(original)
```

`slices.Concat(a, b)` joins slices into a **new** one, and never touches either.

Fix this so each group keeps its own middleware:

```go try
package main

import "fmt"

func main() {
	shared := make([]string, 1, 10)
	shared[0] = "session"

	web := append(shared, "csrf")
	api := append(shared, "throttle")

	fmt.Println(web)
	fmt.Println(api)
}
```

```want
[session csrf]
[session throttle]
```

```go answer
package main

import (
	"fmt"
	"slices"
)

func main() {
	shared := make([]string, 1, 10)
	shared[0] = "session"

	web := append(slices.Clone(shared), "csrf")
	api := append(slices.Clone(shared), "throttle")

	fmt.Println(web)
	fmt.Println(api)
}
```

## Helpers that change the original

Some of the `slices` package gives you a new slice, and some of it changes the one you have. `slices.Reverse` and `slices.Sort` change it, and give nothing back:

```go run
package main

import (
	"fmt"
	"slices"
)

func main() {
	original := []string{"a", "b", "c"}

	copied := slices.Clone(original)
	slices.Reverse(copied)

	fmt.Println(original)
	fmt.Println(copied)
}
```

Take out the `Clone`, with `copied := original`, and run it again. Both come out backwards.

## Spot it in go-framework

This is `Router.Middleware`, from `routing/router.go`:

```go
func (rt *Router) Middleware(middleware ...web.Middleware) *Router {
	scoped := rt.derive()
	scoped.scope.middleware = slices.Concat(rt.scope.middleware, middleware)

	return scoped
}
```

```quiz
`Router.Middleware` joins two slices with `slices.Concat`. Why not use `append(rt.scope.middleware, middleware...)`?

- [ ] It's faster
- [x] With append, two groups made from one router could overwrite each other's middleware
- [ ] append only takes one item
> It's the exact bug you just fixed. Imagine your admin group quietly losing its auth check.
```

## Your turn

None of these may change the slice they're given.

1. `With(list []string, extra ...string) []string` returns the list with the extras on the end.
2. `Without(list []string, remove string) []string` returns the list with every `remove` taken out.
3. `Reversed(list []string) []string` returns it backwards.

```hint
`With` is one line: `slices.Concat(list, extra)`.
```

```hint
For `Without`, build a new slice in a loop. `slices.DeleteFunc` and `slices.Reverse` change the slice in place, so clone first if you use them.
```

```go starter
package exercise

// With returns list with extra on the end.
func With(list []string, extra ...string) []string {
	return append(list, extra...)
}

// Without returns list with every remove taken out.
func Without(list []string, remove string) []string {
	return list
}

// Reversed returns list backwards.
func Reversed(list []string) []string {
	return list
}
```

```go test
package exercise

import (
	"slices"
	"testing"
)

// roomy returns a slice with spare room, which is when sharing goes wrong.
func roomy(items ...string) []string {
	return append(make([]string, 0, 20), items...)
}

func TestWith(t *testing.T) {
	list := roomy("a", "b")
	first, second := With(list, "FIRST"), With(list, "SECOND", "THIRD")
	if want := []string{"a", "b", "FIRST"}; !slices.Equal(first, want) {
		t.Errorf("the first With is now %v, but it should still be %v. Is it sharing with the second?", first, want)
	}
	if want := []string{"a", "b", "SECOND", "THIRD"}; !slices.Equal(second, want) {
		t.Errorf("the second With gave %v, but it should give %v", second, want)
	}
}

func TestWithout(t *testing.T) {
	list := roomy("a", "b", "a", "c")
	if got, want := Without(list, "a"), []string{"b", "c"}; !slices.Equal(got, want) {
		t.Errorf("Without(a) gave %v, but it should give %v", got, want)
	}
	if want := []string{"a", "b", "a", "c"}; !slices.Equal(list, want) {
		t.Errorf("Without changed the original to %v, but it should still be %v", list, want)
	}
}

func TestReversed(t *testing.T) {
	list := roomy("a", "b", "c")
	if got, want := Reversed(list), []string{"c", "b", "a"}; !slices.Equal(got, want) {
		t.Errorf("Reversed gave %v, but it should give %v", got, want)
	}
	if want := []string{"a", "b", "c"}; !slices.Equal(list, want) {
		t.Errorf("Reversed changed the original to %v, but it should still be %v", list, want)
	}
}
```

```go solution
package exercise

import "slices"

// With returns list with extra on the end.
func With(list []string, extra ...string) []string {
	return slices.Concat(list, extra)
}

// Without returns list with every remove taken out.
func Without(list []string, remove string) []string {
	var kept []string
	for _, item := range list {
		if item != remove {
			kept = append(kept, item)
		}
	}

	return kept
}

// Reversed returns list backwards.
func Reversed(list []string) []string {
	reversed := slices.Clone(list)
	slices.Reverse(reversed)

	return reversed
}
```
