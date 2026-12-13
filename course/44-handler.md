# Request, Response and Handler

In this part you build a small go-framework. It's six lessons, and each one adds a piece. Whatever you finish is waiting in the editor for the next one.

The names are the real ones. When you open go-framework afterwards, you'll have written most of the middle of it.

It starts with one idea. An ordinary Go handler **writes** its answer. A go-framework handler **returns** it:

```go
// Go's own
func show(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Hello")
}

// go-framework's
func Show(r *web.Request) *web.Response {
	return web.Text("Hello")
}
```

That looks like a small difference. Nearly everything good about the framework comes from it.

## Why return it?

```go guess
package main

import "fmt"

type Response struct {
	Status int
	Body   string
}

func show(id string) *Response {
	if id != "7" {
		return &Response{Status: 404, Body: "No such user"}
	}

	return &Response{Status: 200, Body: "User 7"}
}

func main() {
	res := show("8")
	res.Body += "!"

	fmt.Println(res.Status, res.Body)
}
```

```want
404 No such user!
```

Two things happened there:

- **Nothing was sent.** A response is only a value, so `main` could still change it. That's what makes middleware easy.
- **You can't forget to stop.** With Go's own handlers, a missing `return` lets the rest run. Here you can't answer without returning.

```quiz
A handler has already run `fmt.Fprint(w, "Hello")`. Can code that runs later change the status to 500?

- [ ] Yes, with `w.WriteHeader(500)`
- [x] No, the 200 has already gone to the browser
- [ ] Yes, but only before the function ends
> Writing sends. Returning a value doesn't, so anything can change its mind until the very end.
```

## Building one up

You'll want to write this:

```go
return JSON(post).WithStatus(201)
```

For that to work, `WithStatus` has to give back the response it changed. This version doesn't. Fix it:

```go try
package main

import "fmt"

type Response struct {
	Status int
	Body   string
}

func Text(body string) *Response {
	return &Response{Status: 200, Body: body}
}

func (res *Response) WithStatus(status int) {
	res.Status = status
}

func main() {
	res := Text("Made it").WithStatus(201)

	fmt.Println(res.Status, res.Body)
}
```

```want
201 Made it
```

```go answer
package main

import "fmt"

type Response struct {
	Status int
	Body   string
}

func Text(body string) *Response {
	return &Response{Status: 200, Body: body}
}

func (res *Response) WithStatus(status int) *Response {
	res.Status = status

	return res
}

func main() {
	res := Text("Made it").WithStatus(201)

	fmt.Println(res.Status, res.Body)
}
```

It's `return $this;`, and it works here because `res` is a pointer. Everyone in the chain is holding the same response.

```quiz
`http.Header` is a map underneath. What happens if you make a `&Response{Status: 200}` and call `res.Header.Set("X-Test", "yes")`?

- [ ] It works, because the zero value is ready to use
- [x] It panics, because the map was never made
- [ ] Nothing, and the header is ignored
> You can read from a nil map, but not write to one. So everything that makes a `Response` has to give it `http.Header{}`.
```

## Back to Go's world

Go's web server knows nothing about your `Response`. It wants an `http.Handler`, which is anything with a `ServeHTTP` method.

Your `Handler` is a function type, and a type can have methods. So give it that one:

```tap
func (h Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	res := h(&Request{Request: r})
---
h Handler => Your handler, which is a function.
ServeHTTP => The one method that Go's server looks for.
w http.ResponseWriter => Where the answer has to end up.
r *http.Request => Go's own request.
h( => `h` is a function, so this calls it.
&Request{Request: r} => Your request, with Go's one inside.
---
Which part makes this fit the `http.Handler` interface? => ServeHTTP
Which part runs the code that somebody wrote for their route? => h(
```

After that line you have the whole response in your hand, and you write it out once: headers, then status, then body.

You need three things for that. `http.Header` is a map where each name has a **list** of values, so each value has its own `{}`. `maps.Copy(to, from)` copies everything from one map into another. And `w.Write` sends some bytes:

```go run
package main

import (
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
)

func main() {
	header := http.Header{"Content-Type": {"text/plain"}, "X-Test": {"yes"}}
	body := []byte("Hello")

	w := httptest.NewRecorder()
	maps.Copy(w.Header(), header)
	w.WriteHeader(http.StatusOK)
	w.Write(body)

	fmt.Println(w.Code, w.Body, w.Header())
}
```

In go-framework this job belongs to the `Kernel`, in `web/kernel.go`. It does it in one place, for every response.

## Your turn

The three types are written for you. From here on, the code looks like go-framework's, so it uses the short way to write types: `WithHeader(key, value string)` takes two strings.

Fill in the rest:

| Function | What it gives |
| --- | --- |
| `Text(text)` | 200, with the type `text/plain; charset=utf-8` |
| `JSON(value)` | 200, with the type `application/json` |
| `NoContent()` | 204 and no body |
| `res.WithStatus(status)` | The same response, with that status |
| `res.WithHeader(key, value)` | The same response, with that header |

Some values can't become JSON, such as a channel. For those, `JSON` gives a 500 that says `Server Error`.

Then write `ServeHTTP`. If a handler returns `nil`, treat it as `NoContent()`.

```hint
`Text` is one line: `return &Response{Status: http.StatusOK, Header: http.Header{"Content-Type": {"text/plain; charset=utf-8"}}, Body: []byte(text)}`. A header can have several values, which is why the type is in its own `{}`.
```

```hint
In `JSON`, use `body, err := json.Marshal(value)`. If there's an error, `return Text("Server Error").WithStatus(http.StatusInternalServerError)`.
```

```hint
`ServeHTTP` copies the headers with `maps.Copy(w.Header(), res.Header)`, then calls `w.WriteHeader(res.Status)`, then `w.Write(res.Body)`. The order matters.
```

```go starter
package exercise

import "net/http"

// Request is a request from a browser. It has everything Go's own has.
type Request struct {
	*http.Request
}

// Response is an answer that hasn't been sent yet.
type Response struct {
	Status int
	Header http.Header
	Body   []byte
}

// Handler answers a request.
type Handler func(r *Request) *Response

// Text returns a plain text response.
func Text(text string) *Response {
	return nil
}

// JSON returns value as a JSON response.
func JSON(value any) *Response {
	return nil
}

// NoContent returns an empty response.
func NoContent() *Response {
	return nil
}

// WithStatus changes the status and returns the response.
func (res *Response) WithStatus(status int) *Response {
	return res
}

// WithHeader sets a header and returns the response.
func (res *Response) WithHeader(key, value string) *Response {
	return res
}

// ServeHTTP runs the handler and sends what it returned.
func (h Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
}
```

```go test
package exercise

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

var _ http.Handler = Handler(nil)

func check(t *testing.T, res *Response, status int, contentType, body string) {
	t.Helper()

	if res == nil {
		t.Fatal("the response is nil")
	}
	if res.Status != status || string(res.Body) != body {
		t.Errorf("the response is %d %q, but it should be %d %q", res.Status, res.Body, status, body)
	}
	if got := res.Header.Get("Content-Type"); got != contentType {
		t.Errorf("its Content-Type is %q, but it should be %q", got, contentType)
	}
}

func TestText(t *testing.T) {
	check(t, Text("Hello"), 200, "text/plain; charset=utf-8", "Hello")
}

func TestJSON(t *testing.T) {
	check(t, JSON(map[string]int{"id": 1}), 200, "application/json", `{"id":1}`)
}

func TestJSONThatCannotBeMade(t *testing.T) {
	check(t, JSON(make(chan int)), 500, "text/plain; charset=utf-8", "Server Error")
}

func TestNoContent(t *testing.T) {
	check(t, NoContent(), 204, "", "")
}

func TestChaining(t *testing.T) {
	res := NoContent()
	if res == nil {
		t.Fatal("NoContent() is nil")
	}
	if res.WithStatus(202).WithHeader("X-Test", "yes") != res {
		t.Error("the chain should give back the response it started with")
	}
	if res.Status != 202 || res.Header.Get("X-Test") != "yes" {
		t.Errorf("after the chain it has status %d and X-Test %q, but it should have 202 and %q", res.Status, res.Header.Get("X-Test"), "yes")
	}
}

func TestServing(t *testing.T) {
	show := Handler(func(r *Request) *Response {
		return Text("You asked for "+r.URL.Path).WithStatus(201).WithHeader("X-Test", "yes")
	})

	w := httptest.NewRecorder()
	show.ServeHTTP(w, httptest.NewRequest("GET", "/posts", nil))
	if w.Code != 201 || w.Body.String() != "You asked for /posts" {
		t.Errorf("the browser got %d %q, but it should get 201 %q", w.Code, w.Body, "You asked for /posts")
	}
	if got := w.Result().Header.Get("X-Test"); got != "yes" {
		t.Errorf("the browser got X-Test %q, but it should get %q. Headers have to go out first", got, "yes")
	}
}

func TestServingNothing(t *testing.T) {
	w := httptest.NewRecorder()
	Handler(func(r *Request) *Response { return nil }).ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	if w.Code != 204 {
		t.Errorf("a handler that returned nil gave %d, but it should give 204", w.Code)
	}
}
```

```go solution
package exercise

import (
	"encoding/json"
	"maps"
	"net/http"
)

// Request is a request from a browser. It has everything Go's own has.
type Request struct {
	*http.Request
}

// Response is an answer that hasn't been sent yet.
type Response struct {
	Status int
	Header http.Header
	Body   []byte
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
		return Text("Server Error").WithStatus(http.StatusInternalServerError)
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

// ServeHTTP runs the handler and sends what it returned.
func (h Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	res := h(&Request{Request: r})
	if res == nil {
		res = NoContent()
	}

	maps.Copy(w.Header(), res.Header)
	w.WriteHeader(res.Status)
	w.Write(res.Body)
}
```
