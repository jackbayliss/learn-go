# Your own types

`type` isn't only for structs. You can make a new type out of any other one.

```go run
package main

import "fmt"

type Celsius float64
type Fahrenheit float64

func (c Celsius) ToFahrenheit() Fahrenheit {
	return Fahrenheit(c*9/5 + 32)
}

func main() {
	oven := Celsius(180)
	fmt.Println(oven.ToFahrenheit())
}
```

A `Celsius` is stored as a plain number, but Go treats it as its own type. You can't add it to a `Fahrenheit` by mistake. And as you can see, it can have methods.

## Why bother?

Because the compiler catches mix-ups:

```go
type UserID int
type PostID int

func deletePost(id PostID)

deletePost(userID) // won't compile
```

In PHP both would be `int`, and you'd find out in production.

```quiz
`type UserID int`. You have `n := 5`, an int. How do you get a `UserID` from it?

- [ ] `UserID = n`
- [x] `UserID(n)`
- [ ] It converts by itself
> It's the same conversion as `float64(n)`. A variable never changes type silently, though a plain number you type in, such as `var id UserID = 5`, is fine.
```

## Go's version of enums

There's no `enum` keyword. You make a type, then a group of constants:

```php
enum Status: string
{
    case Draft = "draft";
    case Live = "live";
}
```

```go
type Status string

const (
	Draft Status = "draft"
	Live  Status = "live"
)
```

The brackets group declarations so you don't repeat `const`. It works for `var`, `type` and `import` too.

## iota counts for you

When you don't care about the values, only that they're different, use `iota`. It starts at 0 and goes up by one on each line:

```go guess
package main

import "fmt"

type Size int

const (
	Small Size = iota
	Medium
	Large
)

func main() {
	fmt.Println(Small, Medium, Large)
	fmt.Println(Large > Small)
}
```

```want
0 1 2
true
```

`Medium` and `Large` repeat the line above, with `iota` one higher each time. go-framework does this too, in `model/model.go`:

```go
type keyGenerator uint8

const (
	keyNone keyGenerator = iota
	keyUUIDv7
	keyULID
)
```

```quiz
Three constants in a row: `keyNone keyGenerator = iota`, then `keyUUIDv7`, then `keyULID`. What is `keyULID`?

- [ ] 0
- [ ] 3
- [x] 2
> Count from zero: `keyNone` is 0, `keyUUIDv7` is 1, `keyULID` is 2.
```

## Printing names, not numbers

A `Size` prints as `2`, which isn't helpful. Remember the special method `String()`? Give `Size` one, so this prints words.

```go try
package main

import "fmt"

type Size int

const (
	Small Size = iota
	Large
)

func main() {
	fmt.Println(Small, Large)
}
```

```want
small large
```

```go answer
package main

import "fmt"

type Size int

const (
	Small Size = iota
	Large
)

func (s Size) String() string {
	if s == Small {
		return "small"
	}

	return "large"
}

func main() {
	fmt.Println(Small, Large)
}
```

## Your turn

Build log levels, like the ones in `config/logging.php`.

1. A type `Level` based on `int`, with constants `Debug`, `Info`, `Warning` and `Critical`, in that order, starting at 0.
2. `String()` returns the name in lower case, such as `"warning"`.
3. `ParseLevel(text string) (Level, error)` goes the other way, and fails for a name it doesn't know.
4. `(l Level) Logs(message Level) bool` reports whether a logger set to `l` should write a message of that level. A logger set to `Warning` writes `Warning` and `Critical`, but not `Info`.

```hint
A slice saves a long switch: `var names = []string{"debug", "info", "warning", "critical"}`. Then `String()` can be `return names[l]`.
```

```hint
`ParseLevel` loops over `names` with `for i, name := range names`, and returns `Level(i), nil` when one matches.
```

```hint
Levels are numbers, so `Logs` is one comparison: `return message >= l`.
```

```go starter
package exercise

// Level is how serious a log message is.

// String returns the level's name, such as "warning".

// ParseLevel returns the level called text.

// Logs reports whether a logger at this level writes message.
```

```go test
package exercise

import (
	"fmt"
	"testing"
)

var levels = map[Level]string{Debug: "debug", Info: "info", Warning: "warning", Critical: "critical"}

func TestLevelsCountFromZero(t *testing.T) {
	if Debug != 0 || Info != 1 || Warning != 2 || Critical != 3 {
		t.Errorf("the levels are %d, %d, %d and %d, but they should be 0, 1, 2 and 3", int(Debug), int(Info), int(Warning), int(Critical))
	}
}

func TestLevelsPrintTheirNames(t *testing.T) {
	for level, want := range levels {
		if got := fmt.Sprint(level); got != want {
			t.Errorf("level %d printed as %q, but it should be %q", int(level), got, want)
		}
		t.Logf("Level(%d) prints as %s", int(level), level)
	}
}

func TestParseLevel(t *testing.T) {
	for want, name := range levels {
		if got, err := ParseLevel(name); got != want || err != nil {
			t.Errorf("ParseLevel(%q) gave %d and the error %v, but it should give %d and nil", name, int(got), err, int(want))
		}
	}
	if _, err := ParseLevel("loud"); err == nil {
		t.Error("ParseLevel(loud) gave no error, but there is no such level")
	}
}

func TestLogs(t *testing.T) {
	if Warning.Logs(Info) || !Warning.Logs(Warning) || !Warning.Logs(Critical) {
		t.Errorf("a Warning logger: info %t, warning %t, critical %t, but it should be false, true, true", Warning.Logs(Info), Warning.Logs(Warning), Warning.Logs(Critical))
	}
}
```

```go solution
package exercise

import "fmt"

// Level is how serious a log message is.
type Level int

const (
	Debug Level = iota
	Info
	Warning
	Critical
)

var names = []string{"debug", "info", "warning", "critical"}

// String returns the level's name, such as "warning".
func (l Level) String() string {
	return names[l]
}

// ParseLevel returns the level called text.
func ParseLevel(text string) (Level, error) {
	for i, name := range names {
		if name == text {
			return Level(i), nil
		}
	}

	return 0, fmt.Errorf("there is no log level called %q", text)
}

// Logs reports whether a logger at this level writes message.
func (l Level) Logs(message Level) bool {
	return message >= l
}
```
