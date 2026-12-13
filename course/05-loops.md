# Loops

Go has one loop word: `for`. There's no `while`, `foreach` or `do`. `for` does all of it.

The simplest one counts:

```go guess
package main

import "fmt"

func main() {
	for i := range 3 {
		fmt.Println("Turn", i)
	}
}
```

```want
Turn 0
Turn 1
Turn 2
```

It starts at 0, so `range 3` gives you 0, 1 and 2.

## Going through a list

This is `foreach`. `range` hands you the position and the value:

```php
foreach ($names as $i => $name) {
    echo "$i: $name\n";
}
```

```go
for i, name := range names {
	fmt.Println(i, name)
}
```

Most of the time you don't want the position, so bin it with `_`:

```go run
package main

import "fmt"

func main() {
	names := []string{"Ann", "Bob", "Cat"}

	for _, name := range names {
		fmt.Println("Hi", name)
	}
}
```

`[]string{...}` is a list of strings. The next lesson is all about those.

```go trace
package main

import "fmt"

func main() {
	total := 0
	for i, n := range []int{5, 10} {
		total = total + n
		fmt.Println(i, total)
	}
}
```

```steps
total := 0 => Starts at zero.
main total = 0

for i, n => First turn. `i` is the position and `n` is the value.
main total = 0
main i = 0
main n = 5

total = total + n => 0 + 5.
main total = 5
main i = 0
main n = 5

fmt.Println => Prints the position and the total so far.
main total = 5
main i = 0
main n = 5
prints 0 5

for i, n => Second turn. `i` and `n` move on, but `total` keeps its value.
main total = 5
main i = 1
main n = 10
prints 0 5

total = total + n => 5 + 10.
main total = 15
main i = 1
main n = 10
prints 0 5

fmt.Println => Nothing's left after this, so the loop ends.
main total = 15
main i = 1
main n = 10
prints 0 5
prints 1 15
```

```quiz
`names` holds "Ann", "Bob" and "Cat". What does `for name := range names` put in `name`?

- [x] 0, then 1, then 2
- [ ] "Ann", then "Bob", then "Cat"
- [ ] It won't compile
> With only one variable you get the **position**, not the value. Everyone gets caught by this. You want `for _, name := range names`.
```

This prints numbers, but it should print names.

```go try
package main

import "fmt"

func main() {
	names := []string{"Ann", "Bob", "Cat"}

	for name := range names {
		fmt.Println(name)
	}
}
```

```want
Ann
Bob
Cat
```

```go answer
package main

import "fmt"

func main() {
	names := []string{"Ann", "Bob", "Cat"}

	for _, name := range names {
		fmt.Println(name)
	}
}
```

## The other two shapes

As a `while`, with only a condition:

```go run
package main

import "fmt"

func main() {
	money := 10
	for money > 0 {
		money = money - 4
		fmt.Println("Left:", money)
	}
}
```

And the classic three-part one, the same as PHP's without the brackets:

```go
for i := 10; i > 0; i-- {
	fmt.Println(i)
}
```

A bare `for { ... }` runs forever, until something inside it stops it.

## Stopping and skipping

`break` leaves the loop. `continue` skips to the next turn.

```go run
package main

import "fmt"

func main() {
	for i := range 10 {
		if i == 2 {
			continue
		}
		if i == 5 {
			break
		}
		fmt.Println(i)
	}
}
```

```quiz
Which numbers does this print?

    for i := range 10 {
        if i == 2 {
            continue
        }
        if i == 5 {
            break
        }
        fmt.Println(i)
    }

- [ ] 0, 1, 2, 3, 4
- [x] 0, 1, 3, 4
- [ ] 0, 1, 3, 4, 5
> 2 is skipped by `continue`. At 5 the loop stops, before anything is printed.
```

## Build a loop

Adding up a list is three moves: start at zero, add inside the loop, print after it.

```go order
package main

import "fmt"

func main() {
	total := 0
	for _, n := range []int{5, 10, 15} {
		total = total + n
	}
	fmt.Println(total)
}
```

```want
30
```

## Countdown

Write a countdown from 3, then print `Go!`. Any kind of `for` will do.

```go try
package main

import "fmt"

func main() {
	fmt.Println("Go!")
}
```

```want
3
2
1
Go!
```

```go answer
package main

import "fmt"

func main() {
	for i := 3; i > 0; i-- {
		fmt.Println(i)
	}
	fmt.Println("Go!")
}
```

## Your turn

Write two functions:

1. `Sum` adds up a list of numbers. An empty list gives 0.
2. `FirstBig` returns the first number over 100. If there isn't one, it returns 0.

`numbers []int` means "a list of ints".

```hint
For `Sum`, make a variable before the loop with `total := 0`. Add to it on each turn: `total += n`.
```

```hint
In `FirstBig`, you can `return n` from inside the loop. That ends the function straight away. Put `return 0` after the loop.
```

```go starter
package exercise

// Sum adds up numbers.
func Sum(numbers []int) int {
	return 0
}

// FirstBig returns the first number over 100, or 0 if there isn't one.
func FirstBig(numbers []int) int {
	return 0
}
```

```go test
package exercise

import "testing"

func TestSumAddsThemUp(t *testing.T) {
	if got := Sum([]int{1, 2, 3, 4}); got != 10 {
		t.Errorf("Sum of 1, 2, 3, 4 gave %d, but it should give 10", got)
	}
}

func TestSumOfAnEmptyList(t *testing.T) {
	if got := Sum(nil); got != 0 {
		t.Errorf("Sum of an empty list gave %d, but it should give 0", got)
	}
}

func TestFirstBigStopsAtTheFirst(t *testing.T) {
	if got := FirstBig([]int{5, 100, 250, 900}); got != 250 {
		t.Errorf("FirstBig of 5, 100, 250, 900 gave %d, but it should give 250", got)
	}
}

func TestFirstBigWithNoBigNumbers(t *testing.T) {
	if got := FirstBig([]int{5, 100}); got != 0 {
		t.Errorf("FirstBig of 5, 100 gave %d, but it should give 0", got)
	}
}
```

```go solution
package exercise

// Sum adds up numbers.
func Sum(numbers []int) int {
	total := 0
	for _, n := range numbers {
		total += n
	}

	return total
}

// FirstBig returns the first number over 100, or 0 if there isn't one.
func FirstBig(numbers []int) int {
	for _, n := range numbers {
		if n > 100 {
			return n
		}
	}

	return 0
}
```
