# Writing tests

You've been running tests this whole time. Now you write them. There's nothing to install, because testing comes with Go.

```php
public function test_it_adds(): void
{
    $this->assertSame(5, add(2, 3));
}
```

```go
func TestAdd(t *testing.T) {
	if got := Add(2, 3); got != 5 {
		t.Errorf("Add(2, 3) gave %d, want 5", got)
	}
}
```

There are no assertions. You write an `if` and say what went wrong.

## The rules

- The file ends in `_test.go`, and sits next to the code it tests.
- The function starts with `Test` and takes `t *testing.T`.
- `go test` runs the tests in a folder. `go test ./...` runs everything.

Open the **Tests** tab next to your editor. You can read all of that now.

| Call | What it does |
| --- | --- |
| `t.Errorf(...)` | This failed. Carry on and check the rest |
| `t.Fatalf(...)` | This failed, and there's no point carrying on |
| `t.Log(...)` | A note, shown when the test fails |
| `t.Helper()` | "Blame the line that called me, not this one" |

```quiz
You check `err != nil`, and the next line uses the result. Which do you call?

- [ ] `t.Errorf`
- [x] `t.Fatalf`
- [ ] `panic`
> If it failed, the result is no good and the next line may crash. `Fatalf` stops this test there.
```

## Table tests

When you have many cases, put them in a slice and loop. It's a data provider, without the ceremony. Nearly every Go project does this:

```go
func TestSlug(t *testing.T) {
	tests := []struct {
		title string
		want  string
	}{
		{"Hello World", "hello-world"},
		{"  Spaces  ", "spaces"},
		{"", ""},
	}

	for _, test := range tests {
		if got := Slug(test.title); got != test.want {
			t.Errorf("Slug(%q) gave %q, want %q", test.title, got, test.want)
		}
	}
}
```

The odd part is `[]struct { ... }{ ... }`. It's a struct with no name, used once. The first braces say which fields it has, and the second hold the values.

Try that shape here. Add a third case, where 0 gives `"even"`.

```go try
package main

import "fmt"

func parity(n int) string {
	if n%2 == 0 {
		return "even"
	}

	return "odd"
}

func main() {
	tests := []struct {
		n    int
		want string
	}{
		{3, "odd"},
		{8, "even"},
	}

	for _, test := range tests {
		fmt.Println(test.n, parity(test.n) == test.want)
	}
}
```

```want
3 true
8 true
0 true
```

```go answer
package main

import "fmt"

func parity(n int) string {
	if n%2 == 0 {
		return "even"
	}

	return "odd"
}

func main() {
	tests := []struct {
		n    int
		want string
	}{
		{3, "odd"},
		{8, "even"},
		{0, "even"},
	}

	for _, test := range tests {
		fmt.Println(test.n, parity(test.n) == test.want)
	}
}
```

## What makes a good test

Tests exist to catch mistakes, so think about where mistakes live:

- **The edges.** If the rule is "over 100", try 100 and 101.
- **Nothing.** Zero, an empty string, an empty slice.
- **The odd ones.** Negative numbers, or the same thing twice.

```quiz
The rule is "orders over £100 get 10% off". Which two prices tell you the most?

- [ ] 50 and 500
- [x] 100 and 101
- [ ] 1 and 2
> Someone may have written `>=` instead of `>`. Only a test right at the edge notices.
```

## Your turn: catch the bugs

This one's backwards. You write the **test**, and it gets run against several versions of a function. One is right, and the rest each have a bug.

The function is `discount(price int) int`, and the rules are:

- A price **over 100** gets 10 taken off
- A price of 100 or less stays the same
- A negative price gives 0

Fill in `Check`. It must pass the correct version, and fail every broken one.

```hint
Make a table with `price` and `want`, then loop. Call `discount(test.price)` and use `t.Errorf` when it's different.
```

```hint
You need a normal price, both sides of the edge (100 and 101), a big price, zero, and a negative one.
```

```go starter
package exercise

import "testing"

// Check tests a discount function.
func Check(t testing.TB, discount func(price int) int) {
	if got := discount(50); got != 50 {
		t.Errorf("discount(50) gave %d, want 50", got)
	}
}
```

```go test
package exercise

import (
	"fmt"
	"strings"
	"testing"
)

// recorder stands in for a real *testing.T. It remembers whether the test
// failed, and what it said. Embedding testing.TB gives it every other method.
type recorder struct {
	testing.TB
	failed bool
	said   string
}

func (r *recorder) Helper()             {}
func (r *recorder) Log(...any)          {}
func (r *recorder) Logf(string, ...any) {}
func (r *recorder) Fail()               { r.failed = true }
func (r *recorder) FailNow()            { r.failed = true; panic(r) }
func (r *recorder) Error(args ...any)   { r.said += fmt.Sprintln(args...); r.Fail() }
func (r *recorder) Fatal(args ...any)   { r.said += fmt.Sprintln(args...); r.FailNow() }

func (r *recorder) Errorf(format string, args ...any) {
	r.said += fmt.Sprintf(format, args...) + "\n"
	r.Fail()
}

func (r *recorder) Fatalf(format string, args ...any) {
	r.said += fmt.Sprintf(format, args...) + "\n"
	r.FailNow()
}

// try runs Check on discount.
func try(t *testing.T, discount func(int) int) *recorder {
	r := &recorder{TB: t}
	func() {
		defer func() {
			if value := recover(); value != nil && value != any(r) {
				panic(value)
			}
		}()
		Check(r, discount)
	}()

	return r
}

func right(price int) int {
	if price < 0 {
		return 0
	}
	if price > 100 {
		return price - 10
	}

	return price
}

func TestPassesTheRightVersion(t *testing.T) {
	if r := try(t, right); r.failed {
		t.Errorf("your Check failed the correct function. Are all your wanted values right? It said:\n%s", r.said)
	}
}

func catches(t *testing.T, bug string, discount func(int) int) {
	t.Helper()

	r := try(t, discount)
	if !r.failed {
		t.Fatalf("your Check passed a broken version: %s", bug)
	}
	t.Logf("The bug: %s\nYour Check said: %s", bug, strings.TrimSpace(r.said))
}

func TestCatchesTheWrongEdge(t *testing.T) {
	catches(t, "it takes 10 off at exactly 100", func(price int) int {
		if price == 100 {
			return 90
		}

		return right(price)
	})
}

func TestCatchesTheOtherEdge(t *testing.T) {
	catches(t, "it only starts the discount at 102", func(price int) int {
		if price == 101 {
			return 101
		}

		return right(price)
	})
}

func TestCatchesNegativePrices(t *testing.T) {
	catches(t, "it lets negative prices through", func(price int) int {
		if price < 0 {
			return price
		}

		return right(price)
	})
}

func TestCatchesNoDiscountAtAll(t *testing.T) {
	catches(t, "it never takes anything off", func(price int) int { return max(price, 0) })
}

func TestCatchesTenPercent(t *testing.T) {
	catches(t, "it takes off 10 percent instead of 10", func(price int) int {
		if price > 100 {
			return price - price/10
		}

		return right(price)
	})
}
```

```go solution
package exercise

import "testing"

// Check tests a discount function.
func Check(t testing.TB, discount func(price int) int) {
	tests := []struct {
		price int
		want  int
	}{
		{50, 50},
		{100, 100},
		{101, 91},
		{500, 490},
		{0, 0},
		{-5, 0},
	}

	for _, test := range tests {
		if got := discount(test.price); got != test.want {
			t.Errorf("discount(%d) gave %d, want %d", test.price, got, test.want)
		}
	}
}
```
