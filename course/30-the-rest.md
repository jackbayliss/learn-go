# The rest of the language

Go is small. After this lesson you'll have met nearly all of its grammar. These are the odds and ends that turn up in real code, including a couple of rare keywords.

## Shadowing: the sneaky one

`:=` inside a block makes a **new** variable, even if one with that name exists outside:

```go guess
package main

import "fmt"

func main() {
	price := 100

	if true {
		price := 80
		fmt.Println("inside:", price)
	}

	fmt.Println("outside:", price)
}
```

```want
inside: 80
outside: 100
```

The inner `price` hides the outer one, then vanishes. Go won't warn you, and it catches everybody sooner or later. Fix this one:

```go try
package main

import "fmt"

func main() {
	greeting := "Hello"
	morning := true

	if morning {
		greeting := "Good morning"
		_ = greeting
	}

	fmt.Println(greeting)
}
```

```want
Good morning
```

```go answer
package main

import "fmt"

func main() {
	greeting := "Hello"
	morning := true

	if morning {
		greeting = "Good morning"
	}

	fmt.Println(greeting)
}
```

## More kinds of number

You'll mostly use `int` and `float64`. The others say exactly how big they are:

| Type | Holds |
| --- | --- |
| `int64`, `int32`, `int8` | Whole numbers of that many bits |
| `uint`, `uint8` and so on | The same, but never negative |
| `byte` | Another name for `uint8` |
| `rune` | Another name for `int32`, holding one character |
| `float32` | A smaller, less exact decimal |

Database ids are often `int64`. To mix them you convert, as ever: `int64(n)`.

## Leaving two loops at once

`break` only leaves the nearest loop. Give the outer one a **label**, and you can leave that instead:

```go run
package main

import "fmt"

func main() {
	grid := [][]int{{1, 2}, {3, 4}, {5, 6}}

search:
	for y, row := range grid {
		for x, n := range row {
			if n == 4 {
				fmt.Println("found at", x, y)
				break search
			}
		}
	}

	fmt.Println("done")
}
```

PHP has `break 2` for this. Go uses a name, so you don't have to count. `continue search` works too.

There's also `goto search`, which jumps to a label from anywhere in the function. It exists, and you'll almost never want it.

```quiz
Inside a `for` loop there's a `switch`, and inside a `case` you write `break`. What does it leave?

- [ ] The loop
- [x] The switch
- [ ] Both
> It leaves the nearest one, which is the switch. To leave the loop from there, use a label.
```

## Falling through

A `case` normally stops by itself. `fallthrough` carries on into the next one, **without checking it**:

```go guess
package main

import "fmt"

func main() {
	plan := "gold"

	switch plan {
	case "gold":
		fmt.Println("Phone support")
		fallthrough
	case "silver":
		fmt.Println("Email support")
		fallthrough
	default:
		fmt.Println("Help pages")
	}
}
```

```want
Phone support
Email support
Help pages
```

## Things that run by themselves

A function called `init` runs before `main`, without anyone calling it:

```go
func init() {
	register("postgres", driver{})
}
```

This explains a strange import you'll see:

```go
import _ "github.com/lib/pq"
```

The `_` means "I won't use this by name, but please run its `init`". It's how database drivers sign themselves up.

```quiz
Why would anyone write `import _ "some/package"`?

- [ ] To hide errors from it
- [x] To run its `init` without using anything from it by name
- [ ] To make it private
> Without the `_`, Go would complain that the import isn't used.
```

## Comparing things

`==` works on structs, and compares every field. It doesn't work on slices or maps, which need `slices.Equal` and `maps.Equal`.

You've already seen a struct with no name, in the table tests. An empty one, `struct{}`, holds nothing at all. You'll see `map[string]struct{}` used as a set, where only the keys matter.

## Your turn

Use what's in this lesson. Each function wants a different piece.

1. `FindPair(numbers []int, target int) (int, int, bool)` finds the first two different positions whose numbers add up to `target`, and returns the **numbers**. Use a label to leave both loops.
2. `Perks(plan string) []string` returns what each plan gets. Use `fallthrough`:
   - `"gold"`: lounge, meal, seat
   - `"silver"`: meal, seat
   - `"bronze"`: seat
   - Anything else: nothing
3. `Retry(attempts int, work func() bool) int` runs `work` until it returns true, and returns how many goes it took, or 0 if it never worked. Write it with `goto`, just this once, so that you've done it.

```hint
For `FindPair`, set `a`, `b` and `found` before the loops. When you find a pair, fill them in and `break search`. Start the inner loop at `i + 1`.
```

```hint
In `Perks`, declare `var perks []string` first. Each case appends one thing and then says `fallthrough`. The last case doesn't.
```

```hint
In `Retry`: `tries := 0`, then the label `again:`, then `if tries == attempts { return 0 }`, then `tries++`. If `work()` is true return `tries`, otherwise `goto again`.
```

```go starter
package exercise

// FindPair returns the first two numbers that add up to target.
func FindPair(numbers []int, target int) (int, int, bool) {
	return 0, 0, false
}

// Perks returns what a plan gets, best first.
func Perks(plan string) []string {
	return nil
}

// Retry runs work until it succeeds, and returns how many goes it took, or
// 0 if it never did.
func Retry(attempts int, work func() bool) int {
	return 0
}
```

```go test
package exercise

import (
	"slices"
	"testing"
)

func TestFindPair(t *testing.T) {
	if a, b, ok := FindPair([]int{1, 4, 6, 9}, 10); a != 1 || b != 9 || !ok {
		t.Errorf("FindPair for 10 gave %d, %d, %t, but 1 and 9 come first", a, b, ok)
	}
}

func TestFindPairNeedsTwoPositions(t *testing.T) {
	if a, b, ok := FindPair([]int{5, 1}, 10); ok {
		t.Errorf("FindPair gave %d and %d, but it can't use the same 5 twice", a, b)
	}
	if a, b, ok := FindPair([]int{5, 5}, 10); a != 5 || b != 5 || !ok {
		t.Errorf("FindPair of two fives gave %d, %d, %t, but it should give 5, 5, true", a, b, ok)
	}
}

func TestPerks(t *testing.T) {
	for plan, want := range map[string][]string{
		"gold": {"lounge", "meal", "seat"}, "silver": {"meal", "seat"}, "bronze": {"seat"}, "none": nil,
	} {
		if got := Perks(plan); !slices.Equal(got, want) {
			t.Errorf("Perks(%q) gave %v, but it should give %v", plan, got, want)
		}
	}
}

func TestRetry(t *testing.T) {
	calls := 0
	if got := Retry(5, func() bool { calls++; return calls == 3 }); got != 3 || calls != 3 {
		t.Errorf("Retry gave %d after %d calls, but it should stop at 3", got, calls)
	}
}

func TestRetryGivesUp(t *testing.T) {
	calls := 0
	if got := Retry(4, func() bool { calls++; return false }); got != 0 || calls != 4 {
		t.Errorf("Retry gave %d after %d calls, but it should give 0 after 4", got, calls)
	}
}
```

```go solution
package exercise

// FindPair returns the first two numbers that add up to target.
func FindPair(numbers []int, target int) (int, int, bool) {
	var a, b int
	found := false

search:
	for i, first := range numbers {
		for _, second := range numbers[i+1:] {
			if first+second == target {
				a, b, found = first, second, true
				break search
			}
		}
	}

	return a, b, found
}

// Perks returns what a plan gets, best first.
func Perks(plan string) []string {
	var perks []string
	switch plan {
	case "gold":
		perks = append(perks, "lounge")
		fallthrough
	case "silver":
		perks = append(perks, "meal")
		fallthrough
	case "bronze":
		perks = append(perks, "seat")
	}

	return perks
}

// Retry runs work until it succeeds, and returns how many goes it took, or
// 0 if it never did.
func Retry(attempts int, work func() bool) int {
	tries := 0

again:
	if tries == attempts {
		return 0
	}
	tries++
	if work() {
		return tries
	}
	goto again
}
```
