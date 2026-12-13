# Errors

Go has no `try`, no `catch` and no `throw`. A function that can fail **gives back the error**, as its last value.

```php
try {
    $age = parseAge("abc");
} catch (Exception $e) {
    echo $e->getMessage();
}
```

```go
age, err := parseAge("abc")
if err != nil {
	fmt.Println(err)
	return
}
```

That `if err != nil` is the most common thing in Go. go-framework has it on about 1,300 lines.

## nil means it worked

```go run
package main

import (
	"fmt"
	"strconv"
)

func main() {
	number, err := strconv.Atoi("42")
	fmt.Println(number, err)

	number, err = strconv.Atoi("forty")
	fmt.Println(number, err)
}
```

`strconv.Atoi` turns text into an int. The first try works, so `err` is `nil`. The second fails, and `err` says why.

An error is just a value. You can print it, return it or put it in a slice. Nothing jumps anywhere.

```quiz
`user, err := find(7)` gives an `err` that isn't nil. What should you assume about `user`?

- [ ] It's always nil
- [ ] It's fine to use
- [x] Don't trust it
> When there's an error, ignore the other values. That's why you check straight away, before using anything.
```

## Making your own

Use `errors.New` for fixed text. Use `fmt.Errorf` to fill in details:

```go run
package main

import (
	"errors"
	"fmt"
)

func withdraw(balance int, amount int) (int, error) {
	if amount <= 0 {
		return 0, errors.New("the amount must be more than zero")
	}
	if amount > balance {
		return 0, fmt.Errorf("you need £%d more", amount-balance)
	}

	return balance - amount, nil
}

func main() {
	fmt.Println(withdraw(100, 30))
	fmt.Println(withdraw(100, 150))
	fmt.Println(withdraw(100, 0))
}
```

On success you return `nil` for the error. On failure you return a zero value and the error.

Error messages start with a small letter and have no full stop, because they often end up in the middle of a longer sentence.

## Handle it or hand it on

Most of the time you pass the error to whoever called you:

```go
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StorePost]()
	if err != nil {
		return web.Fail(err)
	}

	// save the post
}
```

```tap
form, err := r.Validate[StorePost]()
---
form => What you wanted: the validated form.
err => What went wrong, or `nil`.
:= => Makes both variables.
r.Validate => A method on the request.
[StorePost] => Which form to validate it as. This is a type, not a value.
() => Calls it, with nothing passed in.
---
Which one do you check first? => err
Which part says what type `form` will be? => [StorePost]
```

That's a go-framework handler. The save can't run by accident, because the function has already left.

This one ignores its error, so it packs 0 boxes when it can't read the number. Make it print a message and stop instead.

```go try
package main

import (
	"fmt"
	"strconv"
)

func pack(text string) {
	quantity, _ := strconv.Atoi(text)
	fmt.Println("Packing", quantity, "boxes")
}

func main() {
	pack("3")
	pack("three")
}
```

```want
Packing 3 boxes
Not a number: three
```

```go answer
package main

import (
	"fmt"
	"strconv"
)

func pack(text string) {
	quantity, err := strconv.Atoi(text)
	if err != nil {
		fmt.Println("Not a number:", text)
		return
	}

	fmt.Println("Packing", quantity, "boxes")
}

func main() {
	pack("3")
	pack("three")
}
```

Now build the whole pattern. Deal with the error first, then carry on:

```go order
package main

import (
	"fmt"
	"strconv"
)

func main() {
	for _, text := range []string{"42", "x"} {
		number, err := strconv.Atoi(text)
		if err != nil {
			fmt.Println("Bad:", text)
			continue
		}
		fmt.Println(number * 2)
	}
}
```

```want
84
Bad: x
```

## Why people end up liking it

It feels long-winded for a week. Then you notice something: you can see **every place a function can fail** by reading it. In PHP, any line might throw.

```quiz
Which line hides a possible failure?

- [ ] `age, err := parse(text)`
- [x] `age, _ := parse(text)`
- [ ] `if err := save(); err != nil {`
> The `_` throws the error in the bin. It's legal, and it's the first thing a reviewer will ask about.
```

## Your turn

1. `ParseAge(text string) (int, error)` turns text into an age. It fails if the text isn't a number, or if the number is below 0 or above 130.
2. `TotalAge(texts []string) (int, error)` parses each one and adds them up. It stops at the first error and hands it on.

```hint
In `ParseAge`, call `strconv.Atoi` first and return its error if there is one. Then check the range and make your own error with `fmt.Errorf`.
```

```hint
In `TotalAge`, call `ParseAge` inside the loop: `age, err := ParseAge(text)`. If `err != nil`, return `0, err`.
```

```go starter
package exercise

// ParseAge turns text into an age from 0 to 130.
func ParseAge(text string) (int, error) {
	return 0, nil
}

// TotalAge adds up the ages in texts, stopping at the first bad one.
func TotalAge(texts []string) (int, error) {
	return 0, nil
}
```

```go test
package exercise

import "testing"

func TestParseAge(t *testing.T) {
	for text, want := range map[string]int{"30": 30, "0": 0, "130": 130} {
		if got, err := ParseAge(text); got != want || err != nil {
			t.Errorf("ParseAge(%q) gave %d and the error %v, but it should give %d and nil", text, got, err, want)
		}
	}
}

func TestParseAgeRefusesBadAges(t *testing.T) {
	for _, text := range []string{"abc", "", "-1", "131"} {
		if got, err := ParseAge(text); err == nil {
			t.Errorf("ParseAge(%q) gave %d and no error, but it should fail", text, got)
		}
	}
}

func TestTotalAge(t *testing.T) {
	if got, err := TotalAge([]string{"30", "12"}); got != 42 || err != nil {
		t.Errorf("TotalAge(30, 12) gave %d and the error %v, but it should give 42 and nil", got, err)
	}
}

func TestTotalAgeHandsOnTheError(t *testing.T) {
	if got, err := TotalAge([]string{"30", "old", "12"}); err == nil || got != 0 {
		t.Errorf("TotalAge(30, old, 12) gave %d and the error %v, but it should give 0 and an error", got, err)
	}
}
```

```go solution
package exercise

import (
	"fmt"
	"strconv"
)

// ParseAge turns text into an age from 0 to 130.
func ParseAge(text string) (int, error) {
	age, err := strconv.Atoi(text)
	if err != nil {
		return 0, err
	}
	if age < 0 || age > 130 {
		return 0, fmt.Errorf("%d isn't a possible age", age)
	}

	return age, nil
}

// TotalAge adds up the ages in texts, stopping at the first bad one.
func TotalAge(texts []string) (int, error) {
	total := 0
	for _, text := range texts {
		age, err := ParseAge(text)
		if err != nil {
			return 0, err
		}
		total += age
	}

	return total, nil
}
```
