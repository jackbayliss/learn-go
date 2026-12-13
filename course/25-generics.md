# Generics

Say you want a function that returns the first item of a slice. Of ints? Of strings? Of users? Without generics you'd write it three times.

```php
/**
 * @template T
 * @param list<T> $items
 * @return T
 */
function first(array $items): mixed
{
    return $items[0];
}
```

```go
func first[T any](items []T) T {
	return items[0]
}
```

If you've used `@template` in docblocks for PHPStan, you already know this. In Go it's real, and the compiler checks it.

## Reading the square brackets

```go run
package main

import "fmt"

func first[T any](items []T) T {
	return items[0]
}

func main() {
	fmt.Println(first([]int{10, 20}))
	fmt.Println(first([]string{"Ann", "Bob"}))
}
```

```tap
func first[T any](items []T) T {
---
func first => A function called `first`.
[T any] => T stands for some type, and any type will do.
items => The name of what goes in.
[]T => A slice of that type.
T => It gives back one of them.
---
You pass a `[]string`. Which part turned into `[]string`? => []T
Which part says T can be anything? => [T any]
Which part is the result? => T
```

You didn't have to say what `T` was, because Go worked it out from the slice. `T` is only a name, and one capital letter is the habit.

```quiz
`func last[T any](items []T) T`. You call it with a `[]User`. What comes back?

- [ ] An `any` that you have to check
- [x] A `User`
- [ ] A `[]User`
> T became `User`, so the result really is a `User`. That's the gain over using `any`.
```

## When you have to say it

If nothing you pass in shows the type, name it in square brackets:

```go
post, err := model.Find[Post](ctx, 42)
```

That's go-framework. `42` says nothing about posts, so you say it. Now `r.Validate[StorePost]()` makes sense too: "validate, and give me a `StorePost`".

## Limits on T

`any` really means any, so you can't do much with it. You can't even use `==`, because some types can't be compared. Ask for more with a different word, called a **constraint**:

| Constraint | Allows |
| --- | --- |
| `any` | Nothing special |
| `comparable` | `==` and `!=` |
| `cmp.Ordered` | `<` and `>` too |

This won't compile. Read the error, and change one word.

```go try
package main

import "fmt"

func contains[T any](items []T, want T) bool {
	for _, item := range items {
		if item == want {
			return true
		}
	}

	return false
}

func main() {
	fmt.Println(contains([]string{"a", "b"}, "b"))
}
```

```want
true
```

```go answer
package main

import "fmt"

func contains[T comparable](items []T, want T) bool {
	for _, item := range items {
		if item == want {
			return true
		}
	}

	return false
}

func main() {
	fmt.Println(contains([]string{"a", "b"}, "b"))
}
```

## The zero value of T

What do you return when there's nothing to return? You can't write `0` or `""`, since you don't know the type. Declare one and don't fill it in:

```go
func first[T any](items []T) (T, bool) {
	if len(items) == 0 {
		var zero T

		return zero, false
	}

	return items[0], true
}
```

You'll spot `var zero T` all over go-framework.

```quiz
When should you make a function generic?

- [ ] Always, to be safe
- [x] When you're about to write the same code again for another type
- [ ] Whenever you'd use `mixed` in PHP
> Start with a plain type. Add generics when the second copy shows up.
```

## Your turn

Go's standard library has no `map` or `filter`. Write them. You'll use both in the next lesson.

1. `Filter[T any](items []T, keep func(T) bool) []T` returns the items that `keep` says yes to.
2. `Map[T, R any](items []T, change func(T) R) []R` changes each item into something else. It has two types: what goes in, and what comes out.
3. `Unique[T comparable](items []T) []T` drops repeats and keeps the order.

```hint
`Filter` is `Evens` from the slices lesson with `keep(item)` in the `if`.
```

```hint
For `Unique`, remember what you've seen in a map: `seen := map[T]bool{}`. If `seen[item]` is true, `continue`.
```

```go starter
package exercise

// Filter returns the items that keep says yes to.

// Map returns the result of change for each item.

// Unique returns items without repeats, in the same order.
```

```go test
package exercise

import (
	"slices"
	"strings"
	"testing"
)

func TestFilterNumbers(t *testing.T) {
	got := Filter([]int{5, 20, 15}, func(n int) bool { return n > 10 })
	if want := []int{20, 15}; !slices.Equal(got, want) {
		t.Errorf("Filter over 10 gave %v, but it should give %v", got, want)
	}
}

func TestFilterWords(t *testing.T) {
	got := Filter([]string{"go", "php", "golang"}, func(s string) bool { return strings.HasPrefix(s, "go") })
	if want := []string{"go", "golang"}; !slices.Equal(got, want) {
		t.Errorf("Filter gave %v, but it should give %v", got, want)
	}
}

func TestMapCanChangeTheType(t *testing.T) {
	got := Map([]string{"a", "bbb"}, func(s string) int { return len(s) })
	if want := []int{1, 3}; !slices.Equal(got, want) {
		t.Errorf("Map to lengths gave %v, but it should give %v", got, want)
	}
}

func TestUnique(t *testing.T) {
	if got, want := Unique([]int{3, 1, 3, 2, 1}), []int{3, 1, 2}; !slices.Equal(got, want) {
		t.Errorf("Unique gave %v, but it should give %v", got, want)
	}
}
```

```go solution
package exercise

// Filter returns the items that keep says yes to.
func Filter[T any](items []T, keep func(T) bool) []T {
	var kept []T
	for _, item := range items {
		if keep(item) {
			kept = append(kept, item)
		}
	}

	return kept
}

// Map returns the result of change for each item.
func Map[T, R any](items []T, change func(T) R) []R {
	var changed []R
	for _, item := range items {
		changed = append(changed, change(item))
	}

	return changed
}

// Unique returns items without repeats, in the same order.
func Unique[T comparable](items []T) []T {
	var unique []T
	seen := map[T]bool{}
	for _, item := range items {
		if seen[item] {
			continue
		}
		seen[item] = true
		unique = append(unique, item)
	}

	return unique
}
```
