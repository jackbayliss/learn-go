# If and switch

An `if` is PHP's `if` without the brackets. The `{ }` are always needed.

```php
if ($age >= 18) {
    echo "Adult";
} else {
    echo "Child";
}
```

```go
if age >= 18 {
	fmt.Println("Adult")
} else {
	fmt.Println("Child")
}
```

`&&`, `||` and `!` work as you'd expect. There's no `===`, because `==` is already strict.

## Nothing is truthy

PHP lets you write `if ($name)`. Go only accepts a real true or false, so you say what you mean:

```go run
package main

import "fmt"

func main() {
	name := ""
	count := 3

	if name == "" {
		fmt.Println("No name given")
	}
	if count > 0 {
		fmt.Println("There are some")
	}
}
```

```quiz
`count` is an int. What happens with `if count { ... }`?

- [ ] It runs when count isn't 0
- [x] It won't compile
- [ ] It always runs
> Go wants a bool. Write `if count != 0`.
```

This is how you'd write it in PHP. Make it Go.

```go try
package main

import "fmt"

func main() {
	basket := 0

	if (basket) {
		fmt.Println("Checkout")
	} else {
		fmt.Println("Your basket is empty")
	}
}
```

```want
Your basket is empty
```

```go answer
package main

import "fmt"

func main() {
	basket := 0

	if basket > 0 {
		fmt.Println("Checkout")
	} else {
		fmt.Println("Your basket is empty")
	}
}
```

## The `if` with a semicolon

You'll see this shape on nearly every page of Go, and it looks odd until it clicks:

```go run
package main

import "fmt"

func find(id int) (string, bool) {
	if id == 7 {
		return "Gizmo", true
	}

	return "", false
}

func main() {
	if name, ok := find(7); ok {
		fmt.Println("Found", name)
	} else {
		fmt.Println("Nobody")
	}
}
```

It's two steps on one line: **do this; then check that**.

1. `name, ok := find(7)` runs first.
2. `ok` is the actual condition.

It's the same as writing the first part on the line above. The difference is that `name` and `ok` disappear after the `if`, which keeps things tidy. Change the `7` in `main` and run it.

```quiz
In `if n := len(word); n > 10 {`, what decides whether the block runs?

- [ ] `n := len(word)`
- [x] `n > 10`
- [ ] Both have to be true
> Before the semicolon is setup. After it is the question.
```

Now you write one. `find` gives back two things: the price, and whether the shop sells it. Finish `show`, so it prints the price if there is one, and says so if there isn't.

Use the one-line `if` with a semicolon. The yes-or-no value is nearly always called `ok` in Go, so call yours that.

```go try
package main

import "fmt"

// find gives an item's price, and whether the shop sells it.
func find(item string) (int, bool) {
	if item == "tea" {
		return 3, true
	}

	return 0, false
}

func show(item string) {
	// Your if goes here.
}

func main() {
	show("tea")
	show("cake")
}
```

```want
tea costs 3
no cake today
```

```go answer
package main

import "fmt"

// find gives an item's price, and whether the shop sells it.
func find(item string) (int, bool) {
	if item == "tea" {
		return 3, true
	}

	return 0, false
}

func show(item string) {
	if cost, ok := find(item); ok {
		fmt.Println(item, "costs", cost)
	} else {
		fmt.Println("no", item, "today")
	}
}

func main() {
	show("tea")
	show("cake")
}
```

## Leave early

Go code avoids `else` where it can. Deal with the odd case first, return, and carry on:

```go
func greeting(name string) string {
	if name == "" {
		return "Hello, stranger"
	}

	return "Hello, " + name
}
```

You probably do this in Laravel already. In Go it's close to a rule.

## Switch

```go guess
package main

import "fmt"

func main() {
	status := 404

	switch status {
	case 200, 201:
		fmt.Println("Good")
	case 404:
		fmt.Println("Missing")
	default:
		fmt.Println("Something else")
	}
}
```

```want
Missing
```

There's no `break`, because a case stops by itself. One case can list several values.

Leave out the value and each case becomes its own question, like `match (true)` in PHP:

```go
switch {
case score >= 90:
	return "A"
case score >= 70:
	return "B"
}
```

Go checks from the top and takes the first that's true. On the rare day you do want to carry on into the next case, write `fallthrough`.

## Your turn

Write the inside of `Ticket`, which says what a visitor pays based on their age:

- Below 0: `"invalid"`
- Under 5: `"free"`
- 5 to 17: `"child"`
- 18 to 64: `"adult"`
- 65 and over: `"senior"`

Use a `switch` with no value after it.

```hint
Go takes the first case that's true, so start with the smallest ages. By the time you reach `age < 18`, you already know it isn't under 5.
```

```hint
It starts `switch {`, then `case age < 0:` with `return "invalid"` under it. Use `default:` for the last one.
```

```go starter
package exercise

// Ticket returns the kind of ticket for a visitor's age.
func Ticket(age int) string {
	return ""
}
```

```go test
package exercise

import "testing"

func check(t *testing.T, want string, ages ...int) {
	t.Helper()

	for _, age := range ages {
		if got := Ticket(age); got != want {
			t.Errorf("Ticket(%d) gave %q, but it should give %q", age, got, want)
		}
	}
}

func TestInvalid(t *testing.T) { check(t, "invalid", -1, -50) }
func TestFree(t *testing.T)    { check(t, "free", 0, 4) }
func TestChild(t *testing.T)   { check(t, "child", 5, 17) }
func TestAdult(t *testing.T)   { check(t, "adult", 18, 64) }
func TestSenior(t *testing.T)  { check(t, "senior", 65, 101) }
```

```go solution
package exercise

// Ticket returns the kind of ticket for a visitor's age.
func Ticket(age int) string {
	switch {
	case age < 0:
		return "invalid"
	case age < 5:
		return "free"
	case age < 18:
		return "child"
	case age < 65:
		return "adult"
	default:
		return "senior"
	}
}
```
