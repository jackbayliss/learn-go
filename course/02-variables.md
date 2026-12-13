# Variables

You'll type `:=` more than almost anything else in Go. It makes a new variable.

```php
$name = "Gizmo";
$age = 30;
```

```go
name := "Gizmo"
age := 30
```

No `$`, and a colon before the `=`. Go works out the type from the value: `name` is a `string` and `age` is an `int`.

## `:=` makes it, `=` changes it

```go run
package main

import "fmt"

func main() {
	score := 10 // make it
	score = 25  // change it
	fmt.Println(score)
}
```

Try adding a `:` to the second line and running it. Go says there are `no new variables`, because `score` already exists.

```quiz
`city := "Leeds"` is on one line. How do you change it to "York" on the next?

- [ ] `city := "York"`
- [x] `city = "York"`
- [ ] `var city = "York"`
> `:=` and `var` both make a new variable. A plain `=` changes one you already have.
```

This should add 5 points, but it won't compile. Change one character.

```go try
package main

import "fmt"

func main() {
	points := 10
	points := points + 5
	fmt.Println(points)
}
```

```want
15
```

```go answer
package main

import "fmt"

func main() {
	points := 10
	points = points + 5
	fmt.Println(points)
}
```

Step through this one, and watch what each variable holds:

```go trace
package main

import "fmt"

func main() {
	price := 10
	total := price
	price = 99
	fmt.Println(price, total)
}
```

```steps
price := 10 => Makes `price` and puts 10 in it.
main price = 10

total := price => Makes `total`, with a **copy** of what's in `price`.
main price = 10
main total = 10

price = 99 => Changes `price`. `total` has its own 10, so it stays put.
main price = 99
main total = 10

fmt.Println => Prints them both.
main price = 99
main total = 10
prints 99 10
```

Now build one. Order matters here: adding first gives a different answer.

```go order
package main

import "fmt"

func main() {
	price := 10
	price = price * 2
	price = price + 5
	fmt.Println(price)
}
```

```want
25
```

## A variable keeps its type

In PHP a variable can hold a number now and text later. In Go it can't.

```go run
package main

import "fmt"

func main() {
	age := 30
	age = 31
	// age = "thirty one"
	fmt.Println(age)
}
```

Remove the `//` and run it. You'll see that error a lot, so it's worth meeting it now.

These are the types you'll use most:

| Type | Holds | Example |
| --- | --- | --- |
| `string` | Text | `"hello"` |
| `int` | Whole numbers | `42` |
| `float64` | Decimals | `9.99` |
| `bool` | True or false | `true` |

## `var`, and the zero value

The longer way to make a variable is `var`. Use it when you don't have a value yet.

```go run
package main

import "fmt"

func main() {
	var name string
	var count int
	var ready bool

	fmt.Printf("%q %d %t\n", name, count, ready)
}
```

Nothing is `null` here. Every type has a **zero value** that it starts with: `""` for text, `0` for numbers and `false` for a bool.

`Printf` fills in the `%` parts. `%q` shows text in quotes, `%d` a whole number and `%t` a bool.

```quiz
What is in `total` after `var total int`?

- [ ] `null`
- [x] `0`
- [ ] Nothing, so reading it is an error
> An `int` starts at 0. Go code leans on this all the time.
```

## Go won't convert for you

PHP happily adds `5 + "5"`. Go won't even add an `int` to a `float64`. You convert by using the type like a function:

```go run
package main

import "fmt"

func main() {
	price := 2.50
	quantity := 3

	total := price * float64(quantity)
	fmt.Println(total)
}
```

One more rule: **an unused variable is an error**. If you make it, use it.

For values that never change there's `const`, such as `const vat = 20`.

## Split the bill

Two people are sharing a bill. Make this compile.

```go try
package main

import "fmt"

func main() {
	bill := 45.0
	people := 2

	fmt.Println(bill / people)
}
```

```want
22.5
```

```go answer
package main

import "fmt"

func main() {
	bill := 45.0
	people := 2

	fmt.Println(bill / float64(people))
}
```

## Your turn

Write the inside of `Total`. It gets a price and a quantity, and returns the price of them all plus delivery.

Delivery always costs `4.99`, so make it a `const` called `delivery`.

The first line of the function says `price` is a `float64`, `quantity` is an `int`, and the result is a `float64`. The next lesson covers that line properly.

```hint
Start with `const delivery = 4.99` on its own line inside the function.
```

```hint
`price * quantity` won't compile because the types differ. Wrap the quantity: `float64(quantity)`.
```

```go starter
package exercise

// Total returns the price of quantity items, plus delivery of 4.99.
func Total(price float64, quantity int) float64 {
	return 0
}
```

```go test
package exercise

import (
	"math"
	"testing"
)

func check(t *testing.T, price float64, quantity int, want float64) {
	t.Helper()

	// Decimals are rarely exact, so compare to the nearest penny.
	if got := Total(price, quantity); math.Abs(got-want) > 0.005 {
		t.Errorf("Total(%.2f, %d) gave %.2f, but it should give %.2f", price, quantity, got, want)
	}
}

func TestOneItem(t *testing.T) {
	check(t, 10, 1, 14.99)
}

func TestSeveralItems(t *testing.T) {
	check(t, 2.50, 3, 12.49)
}

func TestNoItemsStillPaysDelivery(t *testing.T) {
	check(t, 2.50, 0, 4.99)
}
```

```go solution
package exercise

// Total returns the price of quantity items, plus delivery of 4.99.
func Total(price float64, quantity int) float64 {
	const delivery = 4.99

	return price*float64(quantity) + delivery
}
```
