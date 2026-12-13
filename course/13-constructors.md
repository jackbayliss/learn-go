# Constructors

Go has no `__construct`. You write an ordinary function, and by habit its name starts with `New`.

```php
class Counter
{
    public function __construct(
        private int $count = 0,
    ) {}

    public function add(): void
    {
        $this->count++;
    }
}

$counter = new Counter();
```

```go
type Counter struct {
	count int
}

func NewCounter() *Counter {
	return &Counter{}
}

func (c *Counter) Add() {
	c.count++
}

counter := NewCounter()
```

It returns a pointer, `*Counter`, so everyone who holds it shares the same counter.

## Methods that change things need a `*`

The receiver follows the same rule as the last lesson. `(c Counter)` gets a copy, and `(c *Counter)` gets the real one.

```go guess
package main

import "fmt"

type Counter struct {
	count int
}

func (c Counter) AddToCopy() { c.count++ }
func (c *Counter) Add()      { c.count++ }

func main() {
	counter := &Counter{}

	counter.AddToCopy()
	counter.AddToCopy()
	fmt.Println(counter.count)

	counter.Add()
	fmt.Println(counter.count)
}
```

```want
0
1
```

```quiz
`func (a Account) Deposit(n int) { a.balance += n }` compiles. What's wrong with it?

- [x] It adds the money to a copy, and the real balance never changes
- [ ] Private fields can't be changed
- [ ] Nothing, it works
> It needs `(a *Account)`. Go won't warn you, so this is a classic bug.
```

The rule most Go code follows: if **any** method needs the `*`, use it on all of them. In go-framework, about 3,500 methods have a pointer receiver and 800 don't.

## When you need a constructor

Often you don't. `Counter{}` works on its own, because zero is a fine place to start.

You need one when the zero value **isn't** enough. A map is the usual reason, because writing to a nil map panics:

```go run
package main

import "fmt"

type Cart struct {
	items map[string]int
}

func NewCart() *Cart {
	return &Cart{items: map[string]int{}}
}

func (c *Cart) Add(name string) {
	c.items[name]++
}

func main() {
	cart := NewCart()
	cart.Add("tea")
	cart.Add("tea")
	fmt.Println(cart.items)
}
```

Change `NewCart()` to `&Cart{}` in `main` and run it, to see what the constructor was saving you from.

## Chaining

In Laravel you write `response()->json($post)->header(...)`. Go chains the same way: each method returns the thing it was called on.

Make `Where` return the query, so the chain works. You need to change its first line and add a `return`.

```go try
package main

import "fmt"

type Query struct {
	wheres []string
}

func (q *Query) Where(clause string) {
	q.wheres = append(q.wheres, clause)
}

func main() {
	query := &Query{}
	query.Where("active").Where("admin")
	fmt.Println(query.wheres)
}
```

```want
[active admin]
```

```go answer
package main

import "fmt"

type Query struct {
	wheres []string
}

func (q *Query) Where(clause string) *Query {
	q.wheres = append(q.wheres, clause)

	return q
}

func main() {
	query := &Query{}
	query.Where("active").Where("admin")
	fmt.Println(query.wheres)
}
```

## Spot it in go-framework

This is real, from `web/response.go`:

```go
func (res *Response) WithStatus(status int) *Response {
	res.Status = status

	return res
}
```

You now know why each piece is there. The `*` on the receiver changes the real response. Returning `res` is what lets you chain.

## Your turn

Build that response. Three things to write:

1. `NewResponse(body string)` returns a `*Response` with that body, a status of 200, and an empty header map.
2. `WithStatus(status int)` sets the status and returns the response.
3. `WithHeader(key string, value string)` sets a header and returns the response.

```hint
`NewResponse` ends with `return &Response{Status: 200, ...}`. Don't forget `Header: map[string]string{}`.
```

```hint
Both methods start `func (res *Response) `, and both end with `return res`.
```

```go starter
package exercise

// Response is what goes back to the browser.
type Response struct {
	Status int
	Header map[string]string
	Body   string
}

// NewResponse returns a 200 response with body.

// WithStatus sets the status and returns the response.

// WithHeader sets a header and returns the response.
```

```go test
package exercise

import "testing"

func TestNewResponse(t *testing.T) {
	res := NewResponse("Hi")
	if res.Body != "Hi" || res.Status != 200 {
		t.Errorf("NewResponse gave %+v, but it should have the body %q and status 200", *res, "Hi")
	}
	if res.Header == nil {
		t.Error("Header is nil, so adding one would panic. Make the map in NewResponse")
	}
}

func TestWithStatusChangesTheRealResponse(t *testing.T) {
	res := NewResponse("Hi")
	res.WithStatus(404)
	if res.Status != 404 {
		t.Errorf("the status is %d after WithStatus(404). Does the method have a * on its receiver?", res.Status)
	}
}

func TestChaining(t *testing.T) {
	res := NewResponse("Made").WithStatus(201).WithHeader("Location", "/posts/1").WithHeader("X-Test", "yes")
	if res.Status != 201 || res.Header["Location"] != "/posts/1" || res.Header["X-Test"] != "yes" {
		t.Errorf("the chain gave %+v, but it should have status 201 and both headers", *res)
	}
}
```

```go solution
package exercise

// Response is what goes back to the browser.
type Response struct {
	Status int
	Header map[string]string
	Body   string
}

// NewResponse returns a 200 response with body.
func NewResponse(body string) *Response {
	return &Response{Status: 200, Header: map[string]string{}, Body: body}
}

// WithStatus sets the status and returns the response.
func (res *Response) WithStatus(status int) *Response {
	res.Status = status

	return res
}

// WithHeader sets a header and returns the response.
func (res *Response) WithHeader(key string, value string) *Response {
	res.Header[key] = value

	return res
}
```
