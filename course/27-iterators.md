# Iterators

PHP has `yield`, for handing out items one at a time instead of building a whole array. Go has it too, but it's built from plain functions.

```php
function countdown(int $from): Generator
{
    for ($i = $from; $i > 0; $i--) {
        yield $i;
    }
}

foreach (countdown(3) as $n) {
    echo $n;
}
```

```go
func countdown(from int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := from; i > 0; i-- {
			if !yield(i) {
				return
			}
		}
	}
}

for n := range countdown(3) {
	fmt.Println(n)
}
```

The loop at the bottom looks normal. The function is the odd part, so let's take it slowly.

## What's going on

`yield` is the **body of your loop**, passed in as a function. Each time you call it, the loop goes round once.

It returns a bool. `false` means the loop hit a `break`, so you should stop.

```go guess
package main

import (
	"fmt"
	"iter"
)

func countdown(from int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := from; i > 0; i-- {
			fmt.Println("making", i)
			if !yield(i) {
				fmt.Println("told to stop")
				return
			}
		}
	}
}

func main() {
	for n := range countdown(5) {
		fmt.Println("got", n)
		if n == 4 {
			break
		}
	}
}
```

```want
making 5
got 5
making 4
got 4
told to stop
```

Look at the order. It makes one, uses one, makes one, uses one. It never makes 3, 2 or 1.

```quiz
Why does an iterator check `if !yield(i) { return }`?

- [ ] To skip empty values
- [x] Because `false` means the loop has stopped, for example with `break`
- [ ] To catch errors
> Carry on calling `yield` after it says false, and the program panics.
```

## You've been using them

Remember `slices.Sorted(maps.Keys(ages))`? `maps.Keys` gives back an iterator. So do `slices.Backward`, and `strings.Lines`, which go-framework and others use to read text a line at a time.

There are two types:

| Type | Use | Looping |
| --- | --- | --- |
| `iter.Seq[V]` | One value each time | `for v := range seq` |
| `iter.Seq2[K, V]` | Two values each time | `for k, v := range seq` |

`slices.Collect(seq)` turns one into a slice.

## Why go-framework cares

Suppose a table has a million rows. `Get` would load all of them into memory. An iterator fetches a batch, hands them out, and fetches the next:

```tap
func Cursor[T any](ctx context.Context, query string, args ...any) iter.Seq2[T, error]
---
Cursor => Its name.
[T any] => What to turn each row into.
ctx context.Context => Lets the query be cancelled. You'll meet it in Part 4.
query string => The SQL.
args ...any => As many values as the query needs, of any type.
iter.Seq2[T, error] => An iterator that gives two things each time: a T and an error.
---
Which part do you loop over? => iter.Seq2[T, error]
You want rows as `User`. Which part becomes `[User]`? => [T any]
```

```go
for user, err := range db.Cursor[User](ctx, "select * from users") {
```

It's Laravel's `cursor()`. The second value is an error, because any fetch might fail.

## Write one

Make `evens` hand out 0, 2, 4 and so on, up to the limit.

```go try
package main

import (
	"fmt"
	"iter"
)

func evens(limit int) iter.Seq[int] {
	return func(yield func(int) bool) {
		// loop here
	}
}

func main() {
	for n := range evens(6) {
		fmt.Println(n)
	}
}
```

```want
0
2
4
6
```

```go answer
package main

import (
	"fmt"
	"iter"
)

func evens(limit int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for n := 0; n <= limit; n += 2 {
			if !yield(n) {
				return
			}
		}
	}
}

func main() {
	for n := range evens(6) {
		fmt.Println(n)
	}
}
```

```quiz
When is an iterator better than returning a slice?

- [ ] Always
- [x] When there's a lot of data, or the caller may stop early
- [ ] When the data needs sorting
> For a handful of items, a slice is simpler. Reach for an iterator when building the whole list would be a waste.
```

## Your turn

1. `Naturals() iter.Seq[int]` hands out 1, 2, 3 and so on **forever**.
2. `Take[T any](seq iter.Seq[T], n int) iter.Seq[T]` hands out only the first `n` items of another iterator.
3. `Chunk[T any](items []T, size int) iter.Seq2[int, []T]` hands out the items in groups, each with its number, starting at 0. The last group may be smaller.

An iterator that never ends is fine, because `Take` stops asking.

```hint
`Naturals` uses `for n := 1; ; n++ {`. With nothing in the middle, it never stops by itself.
```

```hint
`Take`: if `n <= 0`, return straight away. Otherwise loop over `seq`, count what you've handed out, and `return` once you reach `n`. Check the count **after** yielding, so you never ask for one too many.
```

```hint
`Chunk`: loop `for start := 0; start < len(items); start += size`. The end is `min(start+size, len(items))`, and the group's number is `start / size`.
```

```go starter
package exercise

import "iter"

// Naturals hands out 1, 2, 3, and so on forever.
func Naturals() iter.Seq[int] {
	return func(yield func(int) bool) {}
}

// Take hands out the first n items of seq.
func Take[T any](seq iter.Seq[T], n int) iter.Seq[T] {
	return func(yield func(T) bool) {}
}

// Chunk hands out items in numbered groups of size.
func Chunk[T any](items []T, size int) iter.Seq2[int, []T] {
	return func(yield func(int, []T) bool) {}
}
```

```go test
package exercise

import (
	"slices"
	"testing"
)

func TestNaturals(t *testing.T) {
	var got []int
	for n := range Naturals() {
		got = append(got, n)
		if n == 4 {
			break
		}
	}
	if want := []int{1, 2, 3, 4}; !slices.Equal(got, want) {
		t.Errorf("Naturals gave %v before stopping at 4, but it should give %v", got, want)
	}
	t.Logf("Naturals() gave %v, then was told to stop", got)
}

func TestTake(t *testing.T) {
	if got, want := slices.Collect(Take(slices.Values([]string{"a", "b", "c"}), 2)), []string{"a", "b"}; !slices.Equal(got, want) {
		t.Errorf("Take 2 gave %v, but it should give %v", got, want)
	}
	if got := slices.Collect(Take(slices.Values([]int{1, 2}), 0)); len(got) != 0 {
		t.Errorf("Take 0 gave %v, but it should give nothing", got)
	}
}

func TestTakeNeverAsksForTooMuch(t *testing.T) {
	asked := 0
	seq := func(yield func(int) bool) {
		for {
			asked++
			if !yield(asked) {
				return
			}
		}
	}
	slices.Collect(Take(seq, 3))
	if asked != 3 {
		t.Errorf("Take 3 asked for %d items, but it should ask for 3", asked)
	}
}

func TestTakeFromForever(t *testing.T) {
	if got, want := slices.Collect(Take(Naturals(), 3)), []int{1, 2, 3}; !slices.Equal(got, want) {
		t.Errorf("Take 3 of Naturals gave %v, but it should give %v", got, want)
	}
}

func TestChunk(t *testing.T) {
	var got [][]int
	for i, group := range Chunk([]int{1, 2, 3, 4, 5}, 2) {
		if i != len(got) {
			t.Errorf("group %d was numbered %d", len(got), i)
		}
		got = append(got, group)
	}
	if want := [][]int{{1, 2}, {3, 4}, {5}}; !slices.EqualFunc(got, want, slices.Equal[[]int]) {
		t.Errorf("Chunk gave %v, but it should give %v", got, want)
	}
	t.Logf("Chunk([]int{1, 2, 3, 4, 5}, 2) gave %v", got)
}

func TestChunkStopsEarly(t *testing.T) {
	for range Chunk([]int{1, 2, 3, 4, 5}, 2) {
		break
	}
}
```

```go solution
package exercise

import "iter"

// Naturals hands out 1, 2, 3, and so on forever.
func Naturals() iter.Seq[int] {
	return func(yield func(int) bool) {
		for n := 1; ; n++ {
			if !yield(n) {
				return
			}
		}
	}
}

// Take hands out the first n items of seq.
func Take[T any](seq iter.Seq[T], n int) iter.Seq[T] {
	return func(yield func(T) bool) {
		if n <= 0 {
			return
		}

		taken := 0
		for item := range seq {
			taken++
			if !yield(item) || taken == n {
				return
			}
		}
	}
}

// Chunk hands out items in numbered groups of size.
func Chunk[T any](items []T, size int) iter.Seq2[int, []T] {
	return func(yield func(int, []T) bool) {
		for start := 0; start < len(items); start += size {
			end := min(start+size, len(items))
			if !yield(start/size, items[start:end]) {
				return
			}
		}
	}
}
```
