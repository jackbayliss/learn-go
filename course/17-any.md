# Any type at all

Sometimes you really don't know the type. Go's word for PHP's `mixed` is `any`.

```php
function show(mixed $value): void
{
    var_dump($value);
}
```

```go
func show(value any) {
	fmt.Printf("%T: %v\n", value, value)
}
```

`any` is just an interface with no methods in it. Every type has at least zero methods, so everything fits.

## You can't do much with it

```go run
package main

import "fmt"

func main() {
	var value any = 5

	fmt.Println(value)
	// fmt.Println(value + 1)
}
```

Remove the `//` and run it. You know it's a 5, but Go only knows it's an `any`. To use it, you have to say what it is.

## Asking what it is

This is a **type assertion**. It's `instanceof` and a cast in one go:

```go run
package main

import "fmt"

func main() {
	var value any = "hello"

	if text, ok := value.(string); ok {
		fmt.Println("It's text, with length", len(text))
	}
	if _, ok := value.(int); !ok {
		fmt.Println("It isn't a number")
	}
}
```

There's comma ok again. The same shape as looking in a map: the value, and whether it was there.

If you leave out `ok` and guess wrong, it panics. So `value.(int)` on its own means "I'm certain".

```quiz
`var v any = 10`. What does `n, ok := v.(string)` give?

- [ ] `"10"` and `true`
- [x] `""` and `false`
- [ ] It panics
> It isn't a string, so you get the zero value and false. Nothing is converted.
```

## A switch on the type

For several types there's a special `switch`:

```go run
package main

import "fmt"

func describe(value any) string {
	switch v := value.(type) {
	case nil:
		return "nothing"
	case int:
		return fmt.Sprintf("a number, and double is %d", v*2)
	case string, []byte:
		return fmt.Sprintf("some text: %s", v)
	default:
		return fmt.Sprintf("a %T", v)
	}
}

func main() {
	fmt.Println(describe(21))
	fmt.Println(describe("hi"))
	fmt.Println(describe(nil))
	fmt.Println(describe(2.5))
}
```

Inside `case int`, `v` **is** an int, so `v*2` works. Each case gets its own type.

## Add a case

Teach this one about bools, so it says `yes` for true and `no` for false.

```go try
package main

import "fmt"

func show(value any) string {
	switch v := value.(type) {
	case string:
		return v
	default:
		return "?"
	}
}

func main() {
	fmt.Println(show("hello"), show(true), show(false))
}
```

```want
hello yes no
```

```go answer
package main

import "fmt"

func show(value any) string {
	switch v := value.(type) {
	case string:
		return v
	case bool:
		if v {
			return "yes"
		}

		return "no"
	default:
		return "?"
	}
}

func main() {
	fmt.Println(show("hello"), show(true), show(false))
}
```

## Asking "can it also do this?"

You can ask about an **interface** too. It means "does this have an extra method?"

```go
type Store interface {
	Get(key string) string
}

type PruningStore interface {
	Store
	Prune()
}

if pruning, ok := store.(PruningStore); ok {
	pruning.Prune()
}
```

go-framework's cache does this with a type that really is called `PruningStore`. Some stores need old rows clearing out, and the rest never hear about it.

```quiz
When should you reach for `any`?

- [ ] Whenever you're not sure which type to use yet
- [x] When you truly have to accept things of unknown types, such as decoded JSON
- [ ] For every function argument, so it's flexible
> `any` turns off the help the compiler gives you. Use a real type or a small interface when you can.
```

## Your turn

Write `Truthy`. It brings PHP's rules to Go, and shows you why Go left them out.

These are false, and everything else is true:

- `nil`
- The bool `false`
- The int `0`
- The strings `""` and `"0"`
- An empty `[]string`

```hint
Use `switch v := value.(type) {` with a case for each of `nil`, `bool`, `int`, `string` and `[]string`.
```

```hint
Most cases are one line. `case int:` is `return v != 0`, and `case bool:` is `return v`. Use `default:` for everything else.
```

```go starter
package exercise

// Truthy reports whether PHP would treat value as true.
func Truthy(value any) bool {
	return false
}
```

```go test
package exercise

import "testing"

func TestFalsyValues(t *testing.T) {
	for _, value := range []any{nil, false, 0, "", "0", []string{}} {
		if Truthy(value) {
			t.Errorf("Truthy(%#v) gave true, but PHP says false", value)
		}
	}
}

func TestTruthyValues(t *testing.T) {
	for _, value := range []any{true, 1, -1, "a", "false", "00", []string{""}} {
		if !Truthy(value) {
			t.Errorf("Truthy(%#v) gave false, but PHP says true", value)
		}
	}
}

func TestAnythingElseIsTrue(t *testing.T) {
	if !Truthy(struct{ Name string }{"Gizmo"}) {
		t.Error("Truthy of a struct gave false, but PHP treats objects as true")
	}
}
```

```go solution
package exercise

// Truthy reports whether PHP would treat value as true.
func Truthy(value any) bool {
	switch v := value.(type) {
	case nil:
		return false
	case bool:
		return v
	case int:
		return v != 0
	case string:
		return v != "" && v != "0"
	case []string:
		return len(v) > 0
	default:
		return true
	}
}
```
