# Methods

So where did `$this` go? It moved into the function's first line, and you pick its name.

```php
class User
{
    public string $name;

    public function greet(): string
    {
        return "Hi, " . $this->name;
    }
}
```

```go
type User struct {
	Name string
}

func (u User) Greet() string {
	return "Hi, " + u.Name
}
```

`(u User)` says "this function belongs to `User`, and inside it I'll call it `u`". That's `$this` with a shorter name. Go calls it the **receiver**.

## Methods live outside the struct

That's the strangest part coming from PHP. The struct only lists data, and its methods sit next to it:

```go run
package main

import "fmt"

type User struct {
	Name string
	Age  int
}

func (u User) Greet() string {
	return "Hi, " + u.Name
}

func (u User) IsAdult() bool {
	return u.Age >= 18
}

func main() {
	gizmo := User{Name: "Gizmo", Age: 30}
	fmt.Println(gizmo.Greet(), gizmo.IsAdult())
}
```

You call them as you'd expect, with a dot.

```quiz
In `func (b Basket) Total() int`, what is `b`?

- [ ] The first argument you pass in
- [x] The basket the method was called on
- [ ] The name of the type
> `basket.Total()` runs it with `b` as that basket. You pass nothing in the brackets.
```

## Reading any method

Here's a real one from go-framework. Take it apart:

```tap
func (rt *Router) Post(uri string, handler web.Handler) *Route
---
func => A function.
(rt *Router) => It belongs to `Router`. Inside, the router is called `rt`.
Post => Its name.
uri string => The first thing that goes in.
handler web.Handler => The second thing that goes in: a `Handler`, from the `web` package.
*Route => It gives back a `Route`.
---
Which part is PHP's `$this`? => (rt *Router)
What do you get back? => *Route
What would you call it as? => Post
```

Owner, name, what goes in, what comes out. Every method you'll ever read has that shape.

That's `Route::post()` in go-framework. The names `rt`, `r` and `u` are short on purpose. Go people keep receivers to a letter or two, because you see them constantly.

```quiz
What does `func (route *Route) Name(name string) *Route` belong to?

- [ ] `Router`
- [x] `Route`
- [ ] `Name`
> Look at the first brackets after `func`. That's always the owner.
```

## Add one yourself

Give `Circle` an `Area` method. Use `3.14 * radius * radius`.

```go try
package main

import "fmt"

type Circle struct {
	Radius float64
}

func main() {
	circle := Circle{Radius: 10}
	fmt.Println(circle.Area())
}
```

```want
314
```

```go answer
package main

import "fmt"

type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return 3.14 * c.Radius * c.Radius
}

func main() {
	circle := Circle{Radius: 10}
	fmt.Println(circle.Area())
}
```

## Two types, same method name

Methods belong to one type, so two types can each have a method with the same name:

```go run
package main

import "fmt"

type Dog struct{}

func (d Dog) Speak() string { return "Woof" }

type Cat struct{}

func (c Cat) Speak() string { return "Meow" }

func main() {
	fmt.Println(Dog{}.Speak(), Cat{}.Speak())
}
```

You'll see this in go-framework, and it looks like a mistake the first time. `Precognitive()` exists on `Router` **and** on `Route`. They're as separate as the dog and the cat.

## Your turn

The types are there. Write two methods on `Basket`:

1. `Total` adds up price times quantity for every item.
2. `Summary` returns text such as `"3 items, £12"`. Count the quantities, not the lines.

```hint
Both start `func (b Basket) `. Loop over `b.Items`.
```

```hint
`Summary` can call the other method with `b.Total()`. Build the text with `fmt.Sprintf("%d items, £%d", count, b.Total())`, and import `fmt`.
```

```go starter
package exercise

// Item is one line of a basket. Price is in whole pounds.
type Item struct {
	Name     string
	Price    int
	Quantity int
}

// Basket is what someone is about to buy.
type Basket struct {
	Items []Item
}

// Total returns the price of everything in the basket.

// Summary describes the basket, such as "3 items, £12".
```

```go test
package exercise

import "testing"

var basket = Basket{Items: []Item{
	{Name: "Tea", Price: 3, Quantity: 2},
	{Name: "Cake", Price: 6, Quantity: 1},
}}

func TestTotal(t *testing.T) {
	if got := basket.Total(); got != 12 {
		t.Errorf("Total() gave %d, but 2 teas at 3 and 1 cake at 6 is 12", got)
	}
}

func TestTotalOfAnEmptyBasket(t *testing.T) {
	if got := (Basket{}).Total(); got != 0 {
		t.Errorf("Total() of an empty basket gave %d, but it should give 0", got)
	}
}

func TestSummary(t *testing.T) {
	if got, want := basket.Summary(), "3 items, £12"; got != want {
		t.Errorf("Summary() gave %q, but it should give %q", got, want)
	}
}
```

```go solution
package exercise

import "fmt"

// Item is one line of a basket. Price is in whole pounds.
type Item struct {
	Name     string
	Price    int
	Quantity int
}

// Basket is what someone is about to buy.
type Basket struct {
	Items []Item
}

// Total returns the price of everything in the basket.
func (b Basket) Total() int {
	total := 0
	for _, item := range b.Items {
		total += item.Price * item.Quantity
	}

	return total
}

// Summary describes the basket, such as "3 items, £12".
func (b Basket) Summary() string {
	count := 0
	for _, item := range b.Items {
		count += item.Quantity
	}

	return fmt.Sprintf("%d items, £%d", count, b.Total())
}
```
