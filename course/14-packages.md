# Packages

In PHP, one class goes in one file. In Go, **one folder is one package**, and every file in it can see everything in the others.

So there's no `use` between files in the same folder, and no autoloader. This is why go-framework's `web` folder has `request.go`, `response.go` and `error.go` all using each other freely.

```php
namespace App\Billing;

use App\Models\User;

class Invoice { }
```

```go
package billing

import "app/models"

type Invoice struct{}
```

You import the **package**, never one type from it. Then you reach in with a dot: `models.User`.

## Reading names with a dot

That dot is why Go code is full of `web.Request` and `http.Header`:

```tap
func Store(r *web.Request) *web.Response
---
Store => The function's name. The capital means other packages can call it.
r => What the request is called inside the function.
*web.Request => A pointer to a `Request`, which lives in the `web` package.
*web.Response => A pointer to a `Response`, also from `web`.
---
Which part would your code call `r.URL` on? => r
What does a handler have to give back? => *web.Response
```

It also explains short names. `web.Request` already says web, so nobody writes `web.WebRequest`.

```quiz
Inside the `web` package itself, how do you write the `Request` type?

- [x] `Request`
- [ ] `web.Request`
- [ ] `this.Request`
> Inside a package you drop the prefix. That's why the same type looks different depending on which file you're reading.
```

## Private means private to the package

A small letter hides a name from **other packages**. It doesn't hide it from the rest of its own folder.

| Go | Closest PHP |
| --- | --- |
| `Name` | `public` |
| `name` | Like `private`, but the whole folder can see it |
| Nothing | `protected` doesn't exist |

```quiz
`type User struct { Name string; password string }` is in the package `models`. What can a file in `handlers` use?

- [ ] Both fields
- [x] Only `Name`
- [ ] Neither, without a getter
> `password` starts with a small letter, so only code in `models` can touch it.
```

## Guarding a value

This is what private fields are for. If the only way in is your constructor, nobody can make a bad one.

When something can go wrong, the constructor says so with a second value. Make this one refuse negative ages:

```go try
package main

import "fmt"

type Age struct {
	years int
}

func NewAge(years int) (Age, bool) {
	return Age{years: years}, true
}

func main() {
	_, ok := NewAge(30)
	fmt.Println(ok)

	_, ok = NewAge(-5)
	fmt.Println(ok)
}
```

```want
true
false
```

```go answer
package main

import "fmt"

type Age struct {
	years int
}

func NewAge(years int) (Age, bool) {
	if years < 0 {
		return Age{}, false
	}

	return Age{years: years}, true
}

func main() {
	_, ok := NewAge(30)
	fmt.Println(ok)

	_, ok = NewAge(-5)
	fmt.Println(ok)
}
```

Real Go code returns an `error` here rather than a bool. That's the start of Part 3.

## Two rules that catch people out

- **Packages can't import each other in a circle.** If `models` imports `billing`, then `billing` can't import `models`. PHP allows it, but Go refuses to compile.
- **Unused imports are errors**, the same as unused variables.

Every project also has a `go.mod` file at the top. It's `composer.json`: the project's name and what it depends on.

## Your turn

Build a `Money` type that can't be wrong. It holds pence in a **private** field.

1. `NewMoney(pence int)` returns a `Money` and `true`. For a negative amount it returns an empty `Money{}` and `false`.
2. `Add(other Money)` returns a **new** `Money`. It must not change either of the originals.
3. `String()` returns text such as `"£12.05"`.

`String()` is a special name. `fmt` uses it whenever it prints your type, like `__toString`.

```hint
`Add` shouldn't change anything, so `(m Money)` without a `*` is right here. Return `Money{pence: m.pence + other.pence}`.
```

```hint
Pounds are `m.pence / 100`, and what's left over is `m.pence % 100`. The format `%02d` pads a number to two digits, so 5 becomes 05.
```

```go starter
package exercise

// Money is an amount that is never negative.
type Money struct {
}

// NewMoney returns an amount, and whether it was allowed.

// Add returns the two amounts together.

// String formats the amount, such as £12.05.
```

```go test
package exercise

import (
	"fmt"
	"reflect"
	"testing"
)

func money(t *testing.T, pence int) Money {
	t.Helper()

	m, ok := NewMoney(pence)
	if !ok {
		t.Fatalf("NewMoney(%d) said no, but that amount is fine", pence)
	}

	return m
}

func TestNegativeMoneyIsRefused(t *testing.T) {
	if m, ok := NewMoney(-1); ok || m != (Money{}) {
		t.Errorf("NewMoney(-1) gave %v, %t, but it should give an empty Money and false", m, ok)
	}
}

func TestPrintsAsPounds(t *testing.T) {
	for pence, want := range map[int]string{1205: "£12.05", 99: "£0.99", 0: "£0.00", 5000: "£50.00"} {
		if got := fmt.Sprint(money(t, pence)); got != want {
			t.Errorf("%d pence printed as %q, but it should be %q", pence, got, want)
		}
	}
}

func TestAddReturnsANewAmount(t *testing.T) {
	a, b := money(t, 150), money(t, 275)
	if got := fmt.Sprint(a.Add(b)); got != "£4.25" {
		t.Errorf("£1.50 plus £2.75 gave %s, but it should give £4.25", got)
	}
	if a != money(t, 150) || b != money(t, 275) {
		t.Error("Add changed one of the originals. It should only return a new Money")
	}
}

func TestFieldsArePrivate(t *testing.T) {
	for field := range reflect.TypeFor[Money]().Fields() {
		if field.IsExported() {
			t.Errorf("the field %s is public, so anyone could make it negative. Start it with a small letter", field.Name)
		}
	}
}
```

```go solution
package exercise

import "fmt"

// Money is an amount that is never negative.
type Money struct {
	pence int
}

// NewMoney returns an amount, and whether it was allowed.
func NewMoney(pence int) (Money, bool) {
	if pence < 0 {
		return Money{}, false
	}

	return Money{pence: pence}, true
}

// Add returns the two amounts together.
func (m Money) Add(other Money) Money {
	return Money{pence: m.pence + other.pence}
}

// String formats the amount, such as £12.05.
func (m Money) String() string {
	return fmt.Sprintf("£%d.%02d", m.pence/100, m.pence%100)
}
```
