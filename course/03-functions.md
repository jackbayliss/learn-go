# Functions

Go puts the type **after** the name. That's most of what makes it look strange at first.

```php
function add(int $a, int $b): int
{
    return $a + $b;
}
```

```go
func add(a int, b int) int {
	return a + b
}
```

Read it left to right: "func add takes a, an int, and b, an int, and gives back an int."

## Reading the first line

```tap
func repeat(word string, times int) string
---
func => Here comes a function.
repeat => Its name.
word string => The first thing that goes in. It's called `word`, and it's a string.
times int => The second thing that goes in. It's called `times`, and it's an int.
string => What comes out.
---
What does it give back? => string
Which input is a number? => times int
```

You'll get a lot of these. Reading Go is mostly knowing which piece is which.

When neighbours share a type you can write it once: `a, b int` means both are ints.

A function that gives nothing back has nothing after the brackets. There's no `void`.

```quiz
What does `func save(name string, age int) bool` give back?

- [ ] A string and an int
- [x] A bool
- [ ] Nothing
> The inputs are inside the brackets. Whatever comes after them is what comes out.
```

The first line of `area` is missing its types. Both sides are whole numbers, and so is the answer.

```go try
package main

import "fmt"

func area(width, height) {
	return width * height
}

func main() {
	fmt.Println(area(3, 4))
}
```

```want
12
```

```go answer
package main

import "fmt"

func area(width, height int) int {
	return width * height
}

func main() {
	fmt.Println(area(3, 4))
}
```

## Giving back two things

This is the big one. A Go function can return **more than one value**.

```go guess
package main

import "fmt"

func divide(a, b int) (int, int) {
	return a / b, a % b
}

func main() {
	whole, left := divide(17, 5)
	fmt.Println(whole, "remainder", left)
}
```

```want
3 remainder 2
```

In PHP you'd return an array and unpack it. Here it's built in: the two types go in brackets, and you catch both values with a comma.

Notice that `17 / 5` is `3`, not `3.4`. Dividing two ints gives an int.

Finish `swap` so it gives back the two words the other way round. Its first line needs something too.

```go try
package main

import "fmt"

func swap(a, b string) {
}

func main() {
	first, second := swap("world", "hello")
	fmt.Println(first, second)
}
```

```want
hello world
```

```go answer
package main

import "fmt"

func swap(a, b string) (string, string) {
	return b, a
}

func main() {
	first, second := swap("world", "hello")
	fmt.Println(first, second)
}
```

## Ignoring one of them

Go won't let you leave a variable unused, so use `_` for a value you don't want:

```go run
package main

import "fmt"

func divide(a, b int) (int, int) {
	return a / b, a % b
}

func main() {
	_, left := divide(17, 5)
	fmt.Println("Left over:", left)
}
```

```quiz
`user, _ := find(7)` appears in some code. What does the `_` do?

- [ ] Marks `user` as optional
- [x] Throws away the second value
- [ ] Gives the second value a default
> `_` is the bin. `find` gave back two things, and this code only wanted the first.
```

## Spot it in go-framework

[go-framework](https://github.com/laravel/go-framework) is Laravel, written in Go. By the end you'll be able to read it, so most lessons show you a piece. This one is from `routing/table.go`:

```go
func (rt *Router) Lookup(name string) (urls.NamedRoute, bool) {
```

Skip `(rt *Router)` for now, since that's a later lesson. You can already read the rest: `Lookup` takes a name, and gives back a route and a true or false.

That bool means "did I find it?" You'll see that pattern everywhere in Go.

## Your turn

Write two functions:

1. `Double` takes an `int` called `n` and returns it times two.
2. `MinMax` takes two ints, `a` and `b`, and returns the smaller one then the bigger one.

This time you write the first lines as well. Go has `min(a, b)` and `max(a, b)` built in.

```hint
The first one starts `func Double(n int) int {`.
```

```hint
`MinMax` gives back two ints, so its line ends with `(int, int) {`. Return two values with a comma between them.
```

```go starter
package exercise

// Double returns n times two.

// MinMax returns the smaller of a and b, then the bigger.
```

```go test
package exercise

import "testing"

func TestDouble(t *testing.T) {
	if got := Double(21); got != 42 {
		t.Errorf("Double(21) gave %d, but it should give 42", got)
	}
}

func TestMinMaxInOrder(t *testing.T) {
	if low, high := MinMax(3, 9); low != 3 || high != 9 {
		t.Errorf("MinMax(3, 9) gave %d, %d, but it should give 3, 9", low, high)
	}
}

func TestMinMaxOutOfOrder(t *testing.T) {
	if low, high := MinMax(9, 3); low != 3 || high != 9 {
		t.Errorf("MinMax(9, 3) gave %d, %d, but it should give 3, 9", low, high)
	}
}
```

```go solution
package exercise

// Double returns n times two.
func Double(n int) int {
	return n * 2
}

// MinMax returns the smaller of a and b, then the bigger.
func MinMax(a, b int) (int, int) {
	return min(a, b), max(a, b)
}
```
