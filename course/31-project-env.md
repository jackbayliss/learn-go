# Project: read a .env file

Every Laravel app starts by reading `.env`. You're going to write that, with proper errors and a generic method.

```
APP_NAME="My App"
APP_PORT=8000

# Turn this off in production
APP_DEBUG=true
```

```go
env, err := Parse(text)

name := env.String("APP_NAME", "Laravel")
port, err := env.Value("APP_PORT", 80, strconv.Atoi)
debug, err := env.Value("APP_DEBUG", false, strconv.ParseBool)
```

go-framework has almost exactly this in `config/env.go`:

```go
func (e *Env) Value[T any](name string, fallback T, parse func(string) (T, error)) T
```

## Read that signature

```tap
func (e *Env) Value[T any](name string, fallback T, parse func(string) (T, error)) T
---
(e *Env) => It belongs to `Env`.
Value => Its name.
[T any] => It works for any type of setting.
name string => Which setting you want.
fallback T => What you get if it isn't set.
parse func(string) (T, error) => A function that turns text into a T, and might fail.
T => The setting, as a T.
---
Where does `strconv.Atoi` go? => parse func(string) (T, error)
What do you get when it isn't set? => fallback T
Which part makes it generic? => [T any]
```

Yours will also give back an error, instead of hiding it.

```quiz
You call `env.Value("APP_PORT", 80, strconv.Atoi)`. What is T, and how does Go know?

- [ ] `string`, because .env files hold text
- [x] `int`, because 80 is an int and `Atoi` returns one
- [ ] `any`, because you didn't say
> The fallback and the parser both point to `int`. If they disagreed, it wouldn't compile.
```

## The fiddly part

Values can have quotes around them. `strings.Trim(value, "\"")` takes double quotes off both ends. The `\"` is a quote inside a quoted string.

Finish this so it prints the name and the clean value:

```go try
package main

import (
	"fmt"
	"strings"
)

func main() {
	line := `  APP_NAME = "My App"  `

	fmt.Println(line)
}
```

```want
APP_NAME
My App
```

```go answer
package main

import (
	"fmt"
	"strings"
)

func main() {
	line := `  APP_NAME = "My App"  `

	name, value, _ := strings.Cut(line, "=")
	fmt.Println(strings.TrimSpace(name))
	fmt.Println(strings.Trim(strings.TrimSpace(value), "\""))
}
```

## Report every mistake

A bad config file might have three problems. Nobody wants to fix one, run it, and find the next. So collect them:

```go
var problems []error
for i, line := range lines {
	if bad {
		problems = append(problems, fmt.Errorf("line %d: %w", i+1, ErrSyntax))
	}
}

return env, errors.Join(problems...)
```

```quiz
`errors.Join(problems...)` when `problems` is empty gives what?

- [x] `nil`
- [ ] An error with no message
- [ ] It panics
> So you can return it without checking first. No problems means no error.
```

## Your turn

1. **`Parse(text string) (*Env, error)`** reads each line.
   - Skip blank lines, and lines starting with `#`.
   - A line with no `=` is a mistake. Report **all** of them, each as `line 3: expected NAME=value`, wrapping `ErrSyntax`.
   - When there's any mistake, return a nil `*Env` with the error.
2. **`(e *Env) String(name string, fallback string) string`** returns the value, or the fallback if it isn't set.
3. **`(e *Env) Value[T any](name string, fallback T, parse func(string) (T, error)) (T, error)`**
   - Not set: return the fallback and nil.
   - Set but it won't parse: return the fallback, and an error that starts with the name, such as `APP_PORT: ...`, wrapping the parser's error.

```hint
Split the text with `strings.Split(text, "\n")` and loop with `for i, line := range`. Trim the line first, then check for the ones to skip.
```

```hint
`ErrSyntax` already says `expected NAME=value`, so the wrapped error is `fmt.Errorf("line %d: %w", i+1, ErrSyntax)`.
```

```hint
`Value` has three ways out: not in the map, `parse` failed, or all good. Write them in that order, with an early return for the first two.
```

```go starter
package exercise

import "errors"

// ErrSyntax means a line isn't a setting.
var ErrSyntax = errors.New("expected NAME=value")

// Env holds the settings from a .env file.
type Env struct {
	values map[string]string
}

// Parse reads the text of a .env file.

// String returns a setting, or fallback when it isn't set.

// Value returns a setting turned into a T by parse, or fallback when it
// isn't set.
```

```go test
package exercise

import (
	"errors"
	"strconv"
	"strings"
	"testing"
)

const file = `
APP_NAME="My App"
APP_PORT=8000

# Turn this off in production
APP_DEBUG=true
APP_URL = http://localhost?a=b
APP_LIMIT=lots
`

func env(t *testing.T) *Env {
	t.Helper()

	e, err := Parse(file)
	if err != nil || e == nil {
		t.Fatalf("Parse gave %v with the error %v, but that file is fine", e, err)
	}

	return e
}

func TestString(t *testing.T) {
	e := env(t)
	for name, want := range map[string]string{"APP_NAME": "My App", "APP_URL": "http://localhost?a=b", "MISSING": "fallback"} {
		if got := e.String(name, "fallback"); got != want {
			t.Errorf("String(%s) gave %q, but it should give %q", name, got, want)
		}
	}
}

func TestValue(t *testing.T) {
	e := env(t)
	if port, err := e.Value("APP_PORT", 80, strconv.Atoi); port != 8000 || err != nil {
		t.Errorf("APP_PORT gave %d with the error %v, but it should give 8000 and nil", port, err)
	}
	if debug, err := e.Value("APP_DEBUG", false, strconv.ParseBool); !debug || err != nil {
		t.Errorf("APP_DEBUG gave %t with the error %v, but it should give true and nil", debug, err)
	}
}

func TestValueFallsBack(t *testing.T) {
	if port, err := env(t).Value("MISSING", 80, strconv.Atoi); port != 80 || err != nil {
		t.Errorf("a missing setting gave %d with the error %v, but it should give 80 and nil", port, err)
	}
}

func TestValueThatWontParse(t *testing.T) {
	limit, err := env(t).Value("APP_LIMIT", 10, strconv.Atoi)
	if limit != 10 || err == nil {
		t.Fatalf("APP_LIMIT=lots gave %d with the error %v, but it should give 10 and an error", limit, err)
	}
	if !strings.HasPrefix(err.Error(), "APP_LIMIT: ") || !errors.Is(err, strconv.ErrSyntax) {
		t.Errorf("the error is %q, but it should start with %q and wrap the one from strconv", err, "APP_LIMIT: ")
	}
}

func TestParseReportsEveryMistake(t *testing.T) {
	e, err := Parse("GOOD=1\nbad line\nALSO_GOOD=2\nworse")
	if err == nil || e != nil {
		t.Fatalf("Parse gave %v with the error %v, but lines 2 and 4 are wrong", e, err)
	}
	if want := "line 2: expected NAME=value\nline 4: expected NAME=value"; err.Error() != want {
		t.Errorf("the error reads\n%s\nbut it should read\n%s", err, want)
	}
	if !errors.Is(err, ErrSyntax) {
		t.Error("errors.Is can't find ErrSyntax. Did you wrap it with %w?")
	}
}
```

```go solution
package exercise

import (
	"errors"
	"fmt"
	"strings"
)

// ErrSyntax means a line isn't a setting.
var ErrSyntax = errors.New("expected NAME=value")

// Env holds the settings from a .env file.
type Env struct {
	values map[string]string
}

// Parse reads the text of a .env file.
func Parse(text string) (*Env, error) {
	env := &Env{values: map[string]string{}}
	var problems []error

	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		name, value, ok := strings.Cut(line, "=")
		if !ok {
			problems = append(problems, fmt.Errorf("line %d: %w", i+1, ErrSyntax))
			continue
		}
		env.values[strings.TrimSpace(name)] = strings.Trim(strings.TrimSpace(value), "\"")
	}

	if len(problems) > 0 {
		return nil, errors.Join(problems...)
	}

	return env, nil
}

// String returns a setting, or fallback when it isn't set.
func (e *Env) String(name string, fallback string) string {
	if value, ok := e.values[name]; ok {
		return value
	}

	return fallback
}

// Value returns a setting turned into a T by parse, or fallback when it
// isn't set.
func (e *Env) Value[T any](name string, fallback T, parse func(string) (T, error)) (T, error) {
	text, ok := e.values[name]
	if !ok {
		return fallback, nil
	}

	value, err := parse(text)
	if err != nil {
		return fallback, fmt.Errorf("%s: %w", name, err)
	}

	return value, nil
}
```
