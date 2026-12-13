# Generic types and methods

Types can be generic as well as functions. Here's a stack that holds anything, but only one kind at a time:

```go run
package main

import "fmt"

type Stack[T any] struct {
	items []T
}

func (s *Stack[T]) Push(item T) {
	s.items = append(s.items, item)
}

func (s *Stack[T]) Pop() (T, bool) {
	if len(s.items) == 0 {
		var zero T

		return zero, false
	}
	last := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]

	return last, true
}

func main() {
	names := &Stack[string]{}
	names.Push("Ann")
	names.Push("Bob")

	fmt.Println(names.Pop())
}
```

Two things to notice:

- You say the type when you make one: `Stack[string]`.
- Methods repeat the name, but not the rule: `(s *Stack[T])`, with no `any`.

```quiz
`names` is a `*Stack[string]`. What does `names.Push(5)` do?

- [ ] Pushes 5
- [ ] Pushes "5"
- [x] It won't compile
> T is `string` for this stack, so `Push` only takes strings.
```

## Spot it in go-framework

Queries work this way:

```go
type Builder[T any] struct {
	schema *schema
	query  *db.Query
	// ...
}

func Query[T any]() *Builder[T]

func (b *Builder[T]) Where(column, operator string, value any) *Builder[T]
```

```tap
func (b *Builder[T]) Where(column, operator string, value any) *Builder[T]
---
(b *Builder[T]) => It belongs to a `Builder` of some type T. A query for posts has `Post` as its T.
Where => Its name.
column, operator string => Two strings, such as "votes" and ">".
value any => The value to compare with. It could be any type.
*Builder[T] => It gives back a builder of the **same** T, so you can chain.
---
Which part lets you write `.Where(...).Where(...)`? => *Builder[T]
Which input takes a number, a string or anything else? => value any
```

So `model.Query[Post]()` gives you a `*Builder[Post]`. Every `Where` hands back another `*Builder[Post]`, and `Get` can give you a real `[]Post`. The type travels down the whole chain.

## Methods with their own type

This is new in Go 1.27, so most books and tutorials won't mention it. A method can bring in a type of its own:

```go run
package main

import "fmt"

type Cache struct {
	values map[string]any
}

func (c *Cache) Get[T any](key string) (T, bool) {
	value, ok := c.values[key].(T)

	return value, ok
}

func main() {
	cache := &Cache{values: map[string]any{"visits": 12, "name": "Gizmo"}}

	visits, ok := cache.Get[int]("visits")
	fmt.Println(visits+1, ok)

	name, ok := cache.Get[int]("name")
	fmt.Println(name, ok)
}
```

The `[T any]` comes after the **method's** name. The cache itself isn't generic, because it holds all sorts. You say what you want each time you ask.

go-framework has 176 of these, including `r.Validate[StorePost]()`.

```quiz
In `func (r *Request) Validate[T any]() (T, error)`, when is T chosen?

- [ ] When the request is made
- [x] Each time someone calls `Validate`
- [ ] It's always `Request`
> It belongs to the method. One request could validate as two different forms.
```

`Ask` returns `any`, so the addition won't compile. Turn it into a generic method, and use it.

```go try
package main

import "fmt"

type Settings struct {
	values map[string]any
}

func (s *Settings) Ask(key string) any {
	return s.values[key]
}

func main() {
	settings := &Settings{values: map[string]any{"port": 8000}}

	fmt.Println(settings.Ask("port") + 1)
}
```

```want
8001
```

```go answer
package main

import "fmt"

type Settings struct {
	values map[string]any
}

func (s *Settings) Ask[T any](key string) T {
	value, _ := s.values[key].(T)

	return value
}

func main() {
	settings := &Settings{values: map[string]any{"port": 8000}}

	fmt.Println(settings.Ask[int]("port") + 1)
}
```

## Your turn

Build Laravel's `collect()`.

```go
names := Collect(users...).
	Filter(func(u User) bool { return u.Active }).
	Map(func(u User) string { return u.Name }).
	All()
```

1. A type `Collection[T any]` that holds a slice in a private field.
2. `Collect[T any](items ...T) Collection[T]` makes one.
3. `All() []T` gives back the slice.
4. `Filter(keep func(T) bool) Collection[T]`
5. `First() (T, bool)` gives the first item, or the zero value and false.
6. `Map[R any](change func(T) R) Collection[R]` can change the type.

Nothing should change the collection it was called on.

```hint
The type is `type Collection[T any] struct { items []T }`, and `Collect` returns `Collection[T]{items: items}`.
```

```hint
Every receiver is `(c Collection[T])`. `Map` is the odd one out, with its own type after the name: `func (c Collection[T]) Map[R any](change func(T) R) Collection[R]`.
```

```go starter
package exercise

// Collection is a list with helpers, like Laravel's.

// Collect makes a collection of items.

// All returns the items as a slice.

// Filter returns a collection of the items that keep says yes to.

// First returns the first item, and whether there was one.

// Map returns a collection of what change gives for each item.
```

```go test
package exercise

import (
	"slices"
	"testing"
)

type user struct {
	name   string
	active bool
}

var users = []user{{"Ann", true}, {"Bob", false}, {"Cat", true}}

func TestCollectAndAll(t *testing.T) {
	if got, want := Collect(1, 2, 3).All(), []int{1, 2, 3}; !slices.Equal(got, want) {
		t.Errorf("Collect(1, 2, 3).All() gave %v, but it should give %v", got, want)
	}
}

func TestFilterKeepsTheOriginal(t *testing.T) {
	everyone := Collect(users...)
	active := everyone.Filter(func(u user) bool { return u.active })
	if got := len(active.All()); got != 2 {
		t.Errorf("Filter kept %d users, but 2 are active", got)
	}
	if got := len(everyone.All()); got != 3 {
		t.Errorf("the original now has %d users, but it should still have 3", got)
	}
}

func TestFirst(t *testing.T) {
	if got, ok := Collect("a", "b").First(); got != "a" || !ok {
		t.Errorf("First gave %q, %t, but it should give %q, true", got, ok, "a")
	}
	if got, ok := Collect[string]().First(); got != "" || ok {
		t.Errorf("First of nothing gave %q, %t, but it should give %q, false", got, ok, "")
	}
}

func TestTheWholeChain(t *testing.T) {
	names := Collect(users...).
		Filter(func(u user) bool { return u.active }).
		Map(func(u user) string { return u.name }).
		All()
	if want := []string{"Ann", "Cat"}; !slices.Equal(names, want) {
		t.Errorf("the chain gave %v, but it should give %v", names, want)
	}
}
```

```go solution
package exercise

// Collection is a list with helpers, like Laravel's.
type Collection[T any] struct {
	items []T
}

// Collect makes a collection of items.
func Collect[T any](items ...T) Collection[T] {
	return Collection[T]{items: items}
}

// All returns the items as a slice.
func (c Collection[T]) All() []T {
	return c.items
}

// Filter returns a collection of the items that keep says yes to.
func (c Collection[T]) Filter(keep func(T) bool) Collection[T] {
	var kept []T
	for _, item := range c.items {
		if keep(item) {
			kept = append(kept, item)
		}
	}

	return Collection[T]{items: kept}
}

// First returns the first item, and whether there was one.
func (c Collection[T]) First() (T, bool) {
	if len(c.items) == 0 {
		var zero T

		return zero, false
	}

	return c.items[0], true
}

// Map returns a collection of what change gives for each item.
func (c Collection[T]) Map[R any](change func(T) R) Collection[R] {
	var changed []R
	for _, item := range c.items {
		changed = append(changed, change(item))
	}

	return Collection[R]{items: changed}
}
```
