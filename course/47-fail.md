# Fail

Every go-framework handler has this in it, usually more than once:

```go
post, err := model.FromRoute[models.Post](r)
if err != nil {
	return web.Fail(err)
}
```

You don't say whether it's a 404 or a 500. `Fail` works it out from the error. In Laravel that's what the exception handler does when something is thrown.

You're going to write it, and the piece that catches panics too.

## The error chooses

Any error can pick its own status. It only needs a `StatusCode` method:

```go
type HasStatus interface {
	error
	StatusCode() int
}
```

That interface has another interface inside it. "Anything that's an error, and also has a `StatusCode`."

Tea has run out, and this answers 500. Give `OutOfStock` the method, so it answers 409:

```go try
package main

import (
	"errors"
	"fmt"
)

type HasStatus interface {
	error
	StatusCode() int
}

type OutOfStock struct {
	Item string
}

func (e *OutOfStock) Error() string {
	return e.Item + " is out of stock"
}

func StatusOf(err error) int {
	if chosen, ok := errors.AsType[HasStatus](err); ok {
		return chosen.StatusCode()
	}

	return 500
}

func main() {
	err := fmt.Errorf("ordering: %w", &OutOfStock{Item: "Tea"})

	fmt.Println(StatusOf(err))
}
```

```want
409
```

```go answer
package main

import (
	"errors"
	"fmt"
)

type HasStatus interface {
	error
	StatusCode() int
}

type OutOfStock struct {
	Item string
}

func (e *OutOfStock) Error() string {
	return e.Item + " is out of stock"
}

func (e *OutOfStock) StatusCode() int {
	return 409
}

func StatusOf(err error) int {
	if chosen, ok := errors.AsType[HasStatus](err); ok {
		return chosen.StatusCode()
	}

	return 500
}

func main() {
	err := fmt.Errorf("ordering: %w", &OutOfStock{Item: "Tea"})

	fmt.Println(StatusOf(err))
}
```

`StatusOf` has never heard of `OutOfStock`. You can ask `AsType` for an interface, and it finds the first error in the chain that fits. That's how a package can add errors that the framework has never seen.

## Who sees what

There are two messages in an error, and they're for different people:

```go guess
package main

import (
	"errors"
	"fmt"
)

type Error struct {
	Status  int
	Message string
}

func (e *Error) Error() string {
	return e.Message
}

func main() {
	err := fmt.Errorf("loading post 7: %w", &Error{Status: 404, Message: "Not Found"})
	fmt.Println(err)

	if found, ok := errors.AsType[*Error](err); ok {
		fmt.Println(found.Message)
	}
}
```

```want
loading post 7: Not Found
Not Found
```

The whole text is for you, in the log. The inner message is for the visitor.

```quiz
Your database is down, and the error says `dial tcp 10.0.0.5:5432: connection refused`. Nothing in it has a status. What should the visitor see?

- [ ] The error, so they can report it
- [x] `Server Error`, and nothing else
- [ ] A 404
> It tells a stranger where your database lives. A 4xx is about **their** request, so explain it. A 5xx is about **your** code, so keep it to yourself.
```

## Fail doesn't do much

Here's the surprise. `Fail` only writes the error down:

```go
func Fail(err error) *Response {
	return &Response{Status: StatusOf(err), Header: http.Header{}, err: err}
}
```

The real work happens just after your handler returns, in a method called `Respond`. It's the one place that every answer passes through:

```tap
func (h Handler) Respond(r *Request) (res *Response) {
	defer func() {
		if value := recover(); value != nil {
			res = render(fmt.Errorf("panic: %v", value))
		}
	}()

	res = h(r)
---
(res *Response) => A named result, so the deferred function can change it.
defer func() => Runs last, however the handler ends.
recover() => What the handler panicked with, or `nil`.
render( => Turns an error into something a visitor can read.
res = h(r) => Runs the handler.
---
Which part lets the deferred function replace the answer? => (res *Response)
Which line might panic? => res = h(r)
```

`Through` now passes `h.Respond` to each middleware, where it used to pass `h`. So when `next(r)` comes back, the error is already a finished 404 or 500. No middleware ever has to handle a panic.

```quiz
Your `SecurityHeaders` middleware does `res := next(r)` and then sets a header. The handler panics. What happens?

- [ ] The middleware never finishes, so there's no header
- [x] `next` gives it a finished 500, and it adds the header as usual
- [ ] The server stops
> Each layer runs through `Respond`, so the panic is caught one step down. Error pages get their security headers too.
```

## The first one that isn't empty

An error might have its own message. If it doesn't, you want the usual words for its status. In PHP that's `$message ?: 'Not Found'`.

`cmp.Or` gives back the first of its values that isn't empty, and `http.StatusText` knows the usual words:

```go run
package main

import (
	"cmp"
	"fmt"
	"net/http"
)

func main() {
	fmt.Println(http.StatusText(404))

	fmt.Println(cmp.Or("No such post", http.StatusText(404)))
	fmt.Println(cmp.Or("", http.StatusText(404)))
}
```

## Your turn

`Through` and `ServeHTTP` use `Respond` already. Write what's missing:

1. **`Error`** needs its `Error` and `StatusCode` methods. With no `Message`, its text is the usual one for the status, from `http.StatusText`.
2. **`StatusOf(err)`** is the status of the first error in the chain that has one, or 500.
3. **`Fail(err)`** and **`Abort(status)`**. `Abort` is `Fail` with an `*Error`.
4. **`render(err)`** gives JSON such as `{"message":"Not Found"}` with the right status. A 5xx always says `Server Error`. Anything else says what the error that chose the status says.
5. **`Respond(r)`** runs the handler. It turns a panic, or a response from `Fail`, into what `render` gives. A `nil` becomes `NoContent()`.

```hint
For the message, `cmp.Or(e.Message, http.StatusText(e.Status))` gives the first one that isn't empty. `cmp` is a package to import.
```

```hint
In `render`, start with `message := "Server Error"`. Then `if chosen, ok := errors.AsType[HasStatus](err); ok && status < 500`, use `chosen.Error()`.
```

```hint
After `res = h(r)` in `Respond` there are two checks: `if res == nil { return NoContent() }` and `if res.err != nil { return render(res.err) }`. Then `return res`.
```

```go starter
package exercise

import (
	"encoding/json"
	"maps"
	"net/http"
	"slices"
)

// HasStatus is an error that chooses its own status.
type HasStatus interface {
	error
	StatusCode() int
}

// Error is an error with a status, and a message for the visitor.
type Error struct {
	Status  int
	Message string
}

// Error returns the message, or the usual text for the status.

// StatusCode returns the status.

// StatusOf returns the status that err should be answered with.

// Fail returns the response for err.

// Abort returns a failed response with this status.

// render turns err into something that a visitor can read.

// Respond runs the handler and always returns a finished response.
func (h Handler) Respond(r *Request) (res *Response) {
	return h(r)
}

// Response is an answer that hasn't been sent yet.
type Response struct {
	Status int
	Header http.Header
	Body   []byte

	err error
}

// Through wraps the handler in middleware, with the first on the outside.
func (h Handler) Through(middleware ...Middleware) Handler {
	for _, m := range slices.Backward(middleware) {
		next := h.Respond
		h = func(r *Request) *Response {
			return m.Handle(r, next)
		}
	}

	return h
}

// ServeHTTP runs the handler and sends what it returned.
func (h Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	res := h.Respond(&Request{Request: r})

	maps.Copy(w.Header(), res.Header)
	w.WriteHeader(res.Status)
	w.Write(res.Body)
}

/* From the last lessons */

// Next runs the rest of the middleware, and then the handler.
type Next func(r *Request) *Response

// Middleware runs around a handler.
type Middleware interface {
	Handle(r *Request, next Next) *Response
}

// MiddlewareFunc makes a plain function a Middleware.
type MiddlewareFunc func(r *Request, next Next) *Response

// Handle calls the function.
func (f MiddlewareFunc) Handle(r *Request, next Next) *Response {
	return f(r, next)
}

// Request is a request from a browser. It has everything Go's own has.
type Request struct {
	*http.Request
}

// Handler answers a request.
type Handler func(r *Request) *Response

// Text returns a plain text response.
func Text(text string) *Response {
	return &Response{
		Status: http.StatusOK,
		Header: http.Header{"Content-Type": {"text/plain; charset=utf-8"}},
		Body:   []byte(text),
	}
}

// JSON returns value as a JSON response.
func JSON(value any) *Response {
	body, err := json.Marshal(value)
	if err != nil {
		return Fail(err)
	}

	return &Response{
		Status: http.StatusOK,
		Header: http.Header{"Content-Type": {"application/json"}},
		Body:   body,
	}
}

// NoContent returns an empty response.
func NoContent() *Response {
	return &Response{Status: http.StatusNoContent, Header: http.Header{}}
}

// WithStatus changes the status and returns the response.
func (res *Response) WithStatus(status int) *Response {
	res.Status = status

	return res
}

// WithHeader sets a header and returns the response.
func (res *Response) WithHeader(key, value string) *Response {
	res.Header.Set(key, value)

	return res
}
```

```go test
package exercise

import (
	"errors"
	"fmt"
	"net/http/httptest"
	"testing"
)

type outOfStock struct{}

func (outOfStock) Error() string   { return "Tea is out of stock" }
func (outOfStock) StatusCode() int { return 409 }

func TestErrorText(t *testing.T) {
	for _, test := range []struct {
		err  *Error
		want string
	}{
		{&Error{Status: 404}, "Not Found"},
		{&Error{Status: 404, Message: "No such post"}, "No such post"},
	} {
		if got := test.err.Error(); got != test.want {
			t.Errorf("%+v reads %q, but it should read %q", *test.err, got, test.want)
		}
	}
}

func TestStatusOf(t *testing.T) {
	for _, test := range []struct {
		name string
		err  error
		want int
	}{
		{"an Error", &Error{Status: 403}, 403},
		{"a wrapped Error", fmt.Errorf("loading: %w", &Error{Status: 404}), 404},
		{"somebody else's error with a StatusCode", fmt.Errorf("ordering: %w", outOfStock{}), 409},
		{"any other error", errors.New("disk full"), 500},
	} {
		if got := StatusOf(test.err); got != test.want {
			t.Errorf("StatusOf %s gave %d, but it should give %d", test.name, got, test.want)
		}
	}
}

func check(t *testing.T, name string, h Handler, status int, body string) *httptest.ResponseRecorder {
	t.Helper()

	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	if w.Code != status || w.Body.String() != body {
		t.Errorf("%s gave %d %s, but it should give %d %s", name, w.Code, w.Body, status, body)
	}

	return w
}

func TestWhatTheVisitorSees(t *testing.T) {
	for _, test := range []struct {
		name   string
		err    error
		status int
		body   string
	}{
		{"a wrapped 404", fmt.Errorf("loading post 7: %w", &Error{Status: 404}), 404, `{"message":"Not Found"}`},
		{"a 404 with a message", &Error{Status: 404, Message: "No such post"}, 404, `{"message":"No such post"}`},
		{"somebody else's error", fmt.Errorf("ordering: %w", outOfStock{}), 409, `{"message":"Tea is out of stock"}`},
		{"a secret", errors.New("dial tcp 10.0.0.5:5432: connection refused"), 500, `{"message":"Server Error"}`},
		{"a 503 with a secret", &Error{Status: 503, Message: "10.0.0.5 is down"}, 503, `{"message":"Server Error"}`},
	} {
		check(t, test.name, func(r *Request) *Response { return Fail(test.err) }, test.status, test.body)
	}
}

func TestAbort(t *testing.T) {
	check(t, "Abort(403)", func(r *Request) *Response { return Abort(403) }, 403, `{"message":"Forbidden"}`)
}

func TestAPanicIsA500(t *testing.T) {
	check(t, "a panic", func(r *Request) *Response { panic("a bug") }, 500, `{"message":"Server Error"}`)
}

func TestOrdinaryAnswers(t *testing.T) {
	check(t, "Text", func(r *Request) *Response { return Text("Hello") }, 200, "Hello")
	check(t, "a nil response", func(r *Request) *Response { return nil }, 204, "")
	check(t, "JSON that can't be made", func(r *Request) *Response { return JSON(make(chan int)) }, 500, `{"message":"Server Error"}`)
}

func TestMiddlewareSeesAFinishedResponse(t *testing.T) {
	seen := 0
	stamp := MiddlewareFunc(func(r *Request, next Next) *Response {
		res := next(r)
		seen = res.Status

		return res.WithHeader("X-Stamp", "yes")
	})

	w := check(t, "a panic inside middleware", Handler(func(r *Request) *Response { panic("a bug") }).Through(stamp), 500, `{"message":"Server Error"}`)
	if seen != 500 || w.Header().Get("X-Stamp") != "yes" {
		t.Errorf("the middleware saw the status %d and set X-Stamp to %q, but it should see 500 and set it to %q", seen, w.Header().Get("X-Stamp"), "yes")
	}
}
```

```go solution
package exercise

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"slices"
)

// HasStatus is an error that chooses its own status.
type HasStatus interface {
	error
	StatusCode() int
}

// Error is an error with a status, and a message for the visitor.
type Error struct {
	Status  int
	Message string
}

// Error returns the message, or the usual text for the status.
func (e *Error) Error() string {
	return cmp.Or(e.Message, http.StatusText(e.Status))
}

// StatusCode returns the status.
func (e *Error) StatusCode() int {
	return e.Status
}

// StatusOf returns the status that err should be answered with.
func StatusOf(err error) int {
	if chosen, ok := errors.AsType[HasStatus](err); ok {
		return chosen.StatusCode()
	}

	return http.StatusInternalServerError
}

// Fail returns the response for err.
func Fail(err error) *Response {
	return &Response{Status: StatusOf(err), Header: http.Header{}, err: err}
}

// Abort returns a failed response with this status.
func Abort(status int) *Response {
	return Fail(&Error{Status: status})
}

// render turns err into something that a visitor can read.
func render(err error) *Response {
	status, message := StatusOf(err), "Server Error"
	if chosen, ok := errors.AsType[HasStatus](err); ok && status < 500 {
		message = chosen.Error()
	}

	return JSON(map[string]string{"message": message}).WithStatus(status)
}

// Respond runs the handler and always returns a finished response.
func (h Handler) Respond(r *Request) (res *Response) {
	defer func() {
		if value := recover(); value != nil {
			res = render(fmt.Errorf("panic: %v", value))
		}
	}()

	res = h(r)
	if res == nil {
		return NoContent()
	}
	if res.err != nil {
		return render(res.err)
	}

	return res
}

// Response is an answer that hasn't been sent yet.
type Response struct {
	Status int
	Header http.Header
	Body   []byte

	err error
}

// Through wraps the handler in middleware, with the first on the outside.
func (h Handler) Through(middleware ...Middleware) Handler {
	for _, m := range slices.Backward(middleware) {
		next := h.Respond
		h = func(r *Request) *Response {
			return m.Handle(r, next)
		}
	}

	return h
}

// ServeHTTP runs the handler and sends what it returned.
func (h Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	res := h.Respond(&Request{Request: r})

	maps.Copy(w.Header(), res.Header)
	w.WriteHeader(res.Status)
	w.Write(res.Body)
}

/* From the last lessons */

// Next runs the rest of the middleware, and then the handler.
type Next func(r *Request) *Response

// Middleware runs around a handler.
type Middleware interface {
	Handle(r *Request, next Next) *Response
}

// MiddlewareFunc makes a plain function a Middleware.
type MiddlewareFunc func(r *Request, next Next) *Response

// Handle calls the function.
func (f MiddlewareFunc) Handle(r *Request, next Next) *Response {
	return f(r, next)
}

// Request is a request from a browser. It has everything Go's own has.
type Request struct {
	*http.Request
}

// Handler answers a request.
type Handler func(r *Request) *Response

// Text returns a plain text response.
func Text(text string) *Response {
	return &Response{
		Status: http.StatusOK,
		Header: http.Header{"Content-Type": {"text/plain; charset=utf-8"}},
		Body:   []byte(text),
	}
}

// JSON returns value as a JSON response.
func JSON(value any) *Response {
	body, err := json.Marshal(value)
	if err != nil {
		return Fail(err)
	}

	return &Response{
		Status: http.StatusOK,
		Header: http.Header{"Content-Type": {"application/json"}},
		Body:   body,
	}
}

// NoContent returns an empty response.
func NoContent() *Response {
	return &Response{Status: http.StatusNoContent, Header: http.Header{}}
}

// WithStatus changes the status and returns the response.
func (res *Response) WithStatus(status int) *Response {
	res.Status = status

	return res
}

// WithHeader sets a header and returns the response.
func (res *Response) WithHeader(key, value string) *Response {
	res.Header.Set(key, value)

	return res
}
```
