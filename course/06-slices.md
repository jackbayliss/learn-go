# Slices

A PHP array does two jobs: a list, and a set of keys and values. Go splits them up. A list is a **slice**, and keys and values are a **map**, which comes next.

```php
$names = ["Ann", "Bob"];
$names[] = "Cat";
echo count($names);
echo $names[0];
```

```go
names := []string{"Ann", "Bob"}
names = append(names, "Cat")
fmt.Println(len(names))
fmt.Println(names[0])
```

`[]string` reads as "a slice of strings". Everything in it has to be a string.

## Adding to a slice

Look at the `append` line again: `names = append(names, "Cat")`.

`append` **gives back** the longer slice, and you have to keep it. Forget the `names =` part and Go won't compile it.

```go run
package main

import "fmt"

func main() {
	var scores []int
	fmt.Println(len(scores), scores)

	scores = append(scores, 10)
	scores = append(scores, 20, 30)
	fmt.Println(len(scores), scores)
}
```

`var scores []int` made an empty slice. Its zero value is `nil`, but you can still append to it, loop over it and ask its length. You don't need to set it up first.

```quiz
How do you add "Dan" to the slice `names`?

- [ ] `names.append("Dan")`
- [ ] `append(names, "Dan")`
- [x] `names = append(names, "Dan")`
> `append` is a function, not a method, and you keep what it returns.
```

Somebody forgot to keep what `append` gave back.

```go try
package main

import "fmt"

func main() {
	names := []string{"Ann", "Bob"}
	append(names, "Cat")
	fmt.Println(len(names), names)
}
```

```want
3 [Ann Bob Cat]
```

```go answer
package main

import "fmt"

func main() {
	names := []string{"Ann", "Bob"}
	names = append(names, "Cat")
	fmt.Println(len(names), names)
}
```

## Taking a piece

`names[1:3]` means "from position 1, up to but not including 3".

```go guess
package main

import "fmt"

func main() {
	letters := []string{"a", "b", "c", "d"}

	fmt.Println(letters[1:3])
	fmt.Println(letters[:2])
	fmt.Println(letters[2:])
	fmt.Println(letters[len(letters)-1])
}
```

```want
[b c]
[a b]
[c d]
d
```

Leave out a side and it means "the start" or "the end". The last line is how you get the final item.

```quiz
`letters` holds a, b, c and d. What is `letters[1:2]`?

- [ ] `a` and `b`
- [x] just `b`
- [ ] `b` and `c`
> It starts at position 1 and stops before position 2, so it holds one item.
```

Make `lastTwo` return the last **two** letters. The slices have different lengths, so you'll need `len`.

```go try
package main

import "fmt"

func lastTwo(letters []string) []string {
	return letters
}

func main() {
	fmt.Println(lastTwo([]string{"a", "b", "c", "d"}))
	fmt.Println(lastTwo([]string{"x", "y", "z"}))
}
```

```want
[c d]
[y z]
```

```go answer
package main

import "fmt"

func lastTwo(letters []string) []string {
	return letters[len(letters)-2:]
}

func main() {
	fmt.Println(lastTwo([]string{"a", "b", "c", "d"}))
	fmt.Println(lastTwo([]string{"x", "y", "z"}))
}
```

## Going too far

PHP gives you a warning and `null` for an item that isn't there. Go stops the program. That's a **panic**.

```go run
package main

import "fmt"

func main() {
	names := []string{"Ann", "Bob"}
	fmt.Println(names[5])
}
```

So check `len` first when you aren't sure.

## The slices package

Go's `slices` package has the helpers you'd expect:

```go run
package main

import (
	"fmt"
	"slices"
)

func main() {
	numbers := []int{3, 1, 2}

	slices.Sort(numbers)
	fmt.Println(numbers)
	fmt.Println(slices.Contains(numbers, 2))
	fmt.Println(slices.Index(numbers, 3))
}
```

There's no `map` or `filter` in there. Go people write a short loop, which is what you're about to do.

## Spot it in go-framework

From `web/web.go`, this collects the names of the middleware:

```go
var names []string
for _, m := range s {
	names = append(names, name(m))
}

return names
```

You can read all of that now. Build one that keeps only the big numbers:

```go order
package main

import "fmt"

func main() {
	var big []int
	for _, n := range []int{5, 200, 150} {
		if n > 100 {
			big = append(big, n)
		}
	}
	fmt.Println(big)
}
```

```want
[200 150]
```

Start empty, loop, append. You'll write this shape hundreds of times.

## Your turn

Write two functions:

1. `Evens` returns only the even numbers, in the same order.
2. `Last` returns the last name and `true`. For an empty slice it returns `""` and `false`.

A number is even when `n%2 == 0`.

```hint
`Evens` is the go-framework shape above with an `if` inside the loop.
```

```hint
In `Last`, deal with the empty case first: `if len(names) == 0 {` then `return "", false`.
```

```go starter
package exercise

// Evens returns the even numbers, in the same order.
func Evens(numbers []int) []int {
	return nil
}

// Last returns the last name, and whether there was one.
func Last(names []string) (string, bool) {
	return "", false
}
```

```go test
package exercise

import (
	"slices"
	"testing"
)

func TestEvensKeepsOnlyEvenNumbers(t *testing.T) {
	want := []int{2, 4, 6}
	if got := Evens([]int{1, 2, 3, 4, 5, 6}); !slices.Equal(got, want) {
		t.Errorf("Evens of 1 to 6 gave %v, but it should give %v", got, want)
	}
}

func TestEvensWithNone(t *testing.T) {
	if got := Evens([]int{1, 3}); len(got) != 0 {
		t.Errorf("Evens of 1, 3 gave %v, but it should be empty", got)
	}
}

func TestLastName(t *testing.T) {
	if name, ok := Last([]string{"Ann", "Bob", "Cat"}); name != "Cat" || !ok {
		t.Errorf("Last of Ann, Bob, Cat gave %q, %t, but it should give %q, true", name, ok, "Cat")
	}
}

func TestLastOfAnEmptySlice(t *testing.T) {
	if name, ok := Last(nil); name != "" || ok {
		t.Errorf("Last of an empty slice gave %q, %t, but it should give %q, false", name, ok, "")
	}
}
```

```go solution
package exercise

// Evens returns the even numbers, in the same order.
func Evens(numbers []int) []int {
	var evens []int
	for _, n := range numbers {
		if n%2 == 0 {
			evens = append(evens, n)
		}
	}

	return evens
}

// Last returns the last name, and whether there was one.
func Last(names []string) (string, bool) {
	if len(names) == 0 {
		return "", false
	}

	return names[len(names)-1], true
}
```
