# Strings

You join text with `+`, not a dot. Nothing inside the quotes gets filled in for you.

```php
$name = "Gizmo";
echo "Hello $name";
echo "Hello " . $name;
```

```go
name := "Gizmo"
fmt.Println("Hello " + name)
fmt.Printf("Hello %s\n", name)
```

## Filling in the gaps

`fmt.Sprintf` builds a string and gives it back. `fmt.Printf` prints it. They work like PHP's `sprintf` and `printf`.

```go run
package main

import "fmt"

func main() {
	name, age, price := "Gizmo", 30, 4.5

	line := fmt.Sprintf("%s is %d and owes £%.2f", name, age, price)
	fmt.Println(line)

	fmt.Printf("%v %q %T\n", name, name, name)
}
```

| Code | Shows |
| --- | --- |
| `%s` | Text |
| `%d` | A whole number |
| `%.2f` | A decimal with two places |
| `%v` | Anything, in its usual form |
| `%q` | Text with quotes around it |
| `%T` | The type, which is handy when you're lost |

If you can't remember which one, use `%v`.

```quiz
You want the text `"Order 12"` in a variable, without printing it. Which one?

- [ ] `fmt.Printf("Order %d", 12)`
- [x] `fmt.Sprintf("Order %d", 12)`
- [ ] `"Order " + 12`
> The S is for string: `Sprintf` gives it back. The last one mixes text and a number, so it won't compile.
```

Use one `fmt.Printf` to print this line from the two variables. Remember `\n` at the end.

```go try
package main

import "fmt"

func main() {
	item, price := "Tea", 2.5

	fmt.Println(item, price)
}
```

```want
Tea costs £2.50
```

```go answer
package main

import "fmt"

func main() {
	item, price := "Tea", 2.5

	fmt.Printf("%s costs £%.2f\n", item, price)
}
```

## The strings package

PHP has dozens of loose string functions. Go keeps them in one package:

```go run
package main

import (
	"fmt"
	"strings"
)

func main() {
	title := "  Learning Go, the fun way  "

	title = strings.TrimSpace(title)
	fmt.Println(strings.ToUpper(title))
	fmt.Println(strings.ToLower(title))
	fmt.Println(strings.Contains(title, "Go"))
	fmt.Println(strings.ReplaceAll(title, "fun", "easy"))
	fmt.Println(strings.Split("a,b,c", ","))
	fmt.Println(strings.Join([]string{"x", "y"}, "-"))
}
```

None of these change the string you pass in. They give you a new one, so keep the result.

## Cutting in two

This one has no exact PHP match, and go-framework uses it a lot. `strings.Cut` splits at the first match:

```go run
package main

import (
	"fmt"
	"strings"
)

func main() {
	method, path, found := strings.Cut("POST /users", " ")
	fmt.Println(method)
	fmt.Println(path)
	fmt.Println(found)
}
```

Three values back: before, after, and whether it was found.

Print only the value, the part after the `=`. You don't need the other two things `Cut` gives you.

```go try
package main

import "fmt"

func main() {
	setting := "APP_NAME=Laravel"

	fmt.Println(setting)
}
```

```want
Laravel
```

```go answer
package main

import (
	"fmt"
	"strings"
)

func main() {
	setting := "APP_NAME=Laravel"

	_, value, _ := strings.Cut(setting, "=")
	fmt.Println(value)
}
```

## Checking the start, trimming the ends

Three more. The first two ask a question, so they give back true or false:

```go run
package main

import (
	"fmt"
	"strings"
)

func main() {
	fmt.Println(strings.HasPrefix("/users", "/"))
	fmt.Println(strings.HasSuffix("photo.png", ".jpg"))
	fmt.Println(strings.Trim("[draft]", "[]"))
}
```

`HasPrefix` and `HasSuffix` are PHP's `str_starts_with` and `str_ends_with`.

`Trim` takes characters off both ends, like PHP's `trim` with a second argument. `"[]"` means "any `[` or `]`", not the two together.

Print only the tags, without their `#`.

```go try
package main

import (
	"fmt"
	"strings"
)

func main() {
	for _, word := range strings.Split("learning #go is #fun", " ") {
		fmt.Println(word)
	}
}
```

```want
go
fun
```

```go answer
package main

import (
	"fmt"
	"strings"
)

func main() {
	for _, word := range strings.Split("learning #go is #fun", " ") {
		if strings.HasPrefix(word, "#") {
			fmt.Println(strings.Trim(word, "#"))
		}
	}
}
```

## Splitting into words

`Split` cuts at **every** space, so two spaces in a row leave an empty piece between them. `Fields` is made for words. It treats any amount of space as one gap, and ignores the ends.

`%q` puts quotes around each piece, so you can see the empty ones:

```go run
package main

import (
	"fmt"
	"strings"
)

func main() {
	text := " one  two "

	fmt.Printf("%q\n", strings.Split(text, " "))
	fmt.Printf("%q\n", strings.Fields(text))
}
```

## Letters that aren't one byte

```go guess
package main

import "fmt"

func main() {
	word := "café"
	fmt.Println(len(word))
	fmt.Println(len([]rune(word)))
}
```

```want
5
4
```

`len` counts **bytes**, like PHP's `strlen`, and `é` takes two. A `rune` is Go's word for one character, so `[]rune(word)` gives you the characters, like `mb_strlen`.

```quiz
`len("hé")` gives what?

- [ ] 2
- [x] 3
- [ ] 1
> `h` is one byte and `é` is two.
```

## Read this: you're ready

This is real code from go-framework, in `routing/router.go`. It runs when you write `route.Handle("POST /webhooks", ...)`:

```go
var methods []string
if method, uri, ok := strings.Cut(pattern, " "); ok {
	methods, pattern = []string{method}, strings.TrimSpace(uri)
}
```

```quiz
`pattern` is "POST /webhooks". What's in `methods` and `pattern` after this?

    if method, uri, ok := strings.Cut(pattern, " "); ok {
        methods, pattern = []string{method}, strings.TrimSpace(uri)
    }

- [x] A slice holding "POST", and "/webhooks"
- [ ] "POST" and "POST /webhooks"
- [ ] An empty slice, and "POST /webhooks"
> `Cut` finds the space, so `ok` is true. The method goes into a new slice, and `pattern` becomes the rest.
```

That code uses `var`, a slice, the `if` with a semicolon, three return values and the `strings` package. You've now done every one of them.

## Your turn

Write `Slug`, which turns a title into the kind of text you'd put in a URL:

- `"Hello World"` becomes `"hello-world"`
- `"  My First Post  "` becomes `"my-first-post"`

Lower case, no spaces at the ends, and one dash between words, even if there were several spaces.

You'll need to import `strings` yourself, under the `package` line.

```hint
`import "strings"` goes on its own line below `package exercise`. `strings.ToLower` does the first part.
```

```hint
`strings.Fields(title)` splits on any amount of space and drops the empty bits, including at the ends. Then join the words back together.
```

```go starter
package exercise

// Slug returns title in lower case, with a dash between each word.
func Slug(title string) string {
	return title
}
```

```go test
package exercise

import "testing"

func check(t *testing.T, title, want string) {
	t.Helper()

	if got := Slug(title); got != want {
		t.Errorf("Slug(%q) gave %q, but it should give %q", title, got, want)
	}
}

func TestTwoWords(t *testing.T) { check(t, "Hello World", "hello-world") }

func TestSpacesAtTheEnds(t *testing.T) { check(t, "  My First Post  ", "my-first-post") }

func TestSeveralSpacesBetweenWords(t *testing.T) { check(t, "Learn   Go", "learn-go") }

func TestEmptyTitle(t *testing.T) { check(t, "", "") }
```

```go solution
package exercise

import "strings"

// Slug returns title in lower case, with a dash between each word.
func Slug(title string) string {
	return strings.Join(strings.Fields(strings.ToLower(title)), "-")
}
```
