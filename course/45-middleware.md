# Middleware

You've written this in Laravel:

```php
public function handle(Request $request, Closure $next): Response
{
    $response = $next($request);

    $response->headers->set('X-Frame-Options', 'SAMEORIGIN');

    return $response;
}
```

And this is go-framework's, from `middleware/security.go`, with one of its two headers:

```go
type SecurityHeaders struct{}

func (SecurityHeaders) Handle(r *web.Request, next web.Next) *web.Response {
	res := next(r)
	if res.Header.Get("X-Frame-Options") == "" {
		res.Header.Set("X-Frame-Options", "SAMEORIGIN")
	}

	return res
}
```

It's the same shape. It only works because a response is a value you can still change, which is what you built last time.

## Out the way you came in

Code before `next` runs on the way in. Code after it runs on the way out. With two of them, what's the order?

```go guess
package main

import "fmt"

type Handler func() string

func log(name string, next Handler) Handler {
	return func() string {
		fmt.Println("into", name)
		body := next()
		fmt.Println("out of", name)

		return body
	}
}

func main() {
	home := func() string {
		fmt.Println("home")

		return "Welcome"
	}

	log("session", log("auth", home))()
}
```

```want
into session
into auth
home
out of auth
out of session
```

People call it an onion. The outside layer is the first in and the last out. So a session can load itself before everything, and save itself after everything.

## Saying no

A middleware can also answer by itself and never call `next`. That's how auth works.

This one refuses the wrong token, but look closely at **when**. Fix it so nothing gets deleted:

```go try
package main

import "fmt"

func auth(token string, next func() string) string {
	body := next()
	if token != "secret" {
		return "401 Unauthenticated."
	}

	return body
}

func main() {
	destroy := func() string {
		fmt.Println("(post deleted)")

		return "200 OK"
	}

	fmt.Println(auth("wrong", destroy))
}
```

```want
401 Unauthenticated.
```

```go answer
package main

import "fmt"

func auth(token string, next func() string) string {
	if token != "secret" {
		return "401 Unauthenticated."
	}

	return next()
}

func main() {
	destroy := func() string {
		fmt.Println("(post deleted)")

		return "200 OK"
	}

	fmt.Println(auth("wrong", destroy))
}
```

The visitor saw a 401 both times. Only one of them kept the post.

## Why an interface?

In the functions lesson, a middleware was a function. go-framework makes it an interface:

```go
type Next func(r *Request) *Response

type Middleware interface {
	Handle(r *Request, next Next) *Response
}
```

That lets a middleware be a struct, and a struct can hold settings:

```go
route.Middleware(middleware.CacheHeaders{Public: true, MaxAge: time.Hour})
```

In Laravel you'd write `cache.headers:public;max_age=3600` in a string. Here the compiler checks it.

For a quick one you still want a plain function, so there's a type that turns a function into a `Middleware`:

```tap
type MiddlewareFunc func(r *Request, next Next) *Response

func (f MiddlewareFunc) Handle(r *Request, next Next) *Response {
	return f(r, next)
}
---
type MiddlewareFunc => A new type...
func(r *Request, next Next) *Response => ...which is any function of this shape.
f MiddlewareFunc => The function itself.
Handle => The method that `Middleware` asks for.
return f(r, next) => It calls itself, and that's all.
---
What turns a plain function into a `Middleware`? => Handle
```

## The trap in Through

`Through` wraps a handler in a list of middleware. Here's a version that never ends:

```go
for _, m := range slices.Backward(middleware) {
	h = func(r *Request) *Response {
		return m.Handle(r, h)
	}
}
```

```quiz
What goes wrong when that new function runs?

- [ ] `m` is always the last middleware
- [x] By then `h` is the new function, so it calls itself forever
- [ ] `slices.Backward` gives the wrong order
> A closure holds the variable, not a copy of what was in it. So keep the old one first, with `next := h`, and pass `next`.
```

## Your turn

Everything from the last lesson is in the editor. Add:

1. **`MiddlewareFunc`'s `Handle`**, as above.
2. **`Through`**. The first middleware in the list ends up on the outside.
3. **`RequireToken`**. It needs the header `Authorization: Bearer` and then its `Token`. Without it, answer 401 with `{"message":"Unauthenticated."}`, and don't call `next`.
4. **`SecurityHeaders`**. It sets `X-Frame-Options` to `SAMEORIGIN`, unless the handler already chose something.

```hint
`Through` is four lines of real work: loop with `slices.Backward`, `next := Next(h)`, set `h` to a new function that returns `m.Handle(r, next)`, and after the loop return `h`.
```

```hint
Why `Next(h)`? A `Handler` and a `Next` are the same shape but different types, and Go never converts for you.
```

```hint
For the token: `if r.Header.Get("Authorization") != "Bearer "+m.Token {`, then return `JSON(map[string]string{"message": "Unauthenticated."}).WithStatus(http.StatusUnauthorized)`.
```

```go starter
package exercise

import (
	"encoding/json"
	"maps"
	"net/http"
)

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
	return nil
}

// Through wraps the handler in middleware, with the first on the outside.
func (h Handler) Through(middleware ...Middleware) Handler {
	return h
}

// RequireToken refuses requests that don't have the token.
type RequireToken struct {
	Token string
}

// Handle checks the token before it calls next.
func (m RequireToken) Handle(r *Request, next Next) *Response {
	return next(r)
}

// SecurityHeaders stops other sites from showing your pages in a frame.
type SecurityHeaders struct{}

// Handle adds the header on the way out.
func (SecurityHeaders) Handle(r *Request, next Next) *Response {
	return next(r)
}

/* From the last lesson */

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

```go test
package exercise

import (
	"net/http/httptest"
	"slices"
	"testing"
)

func send(h Handler, token string) *httptest.ResponseRecorder {
	r := httptest.NewRequest("GET", "/", nil)
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)

	return w
}

func TestAFunctionAsMiddleware(t *testing.T) {
	var shout Middleware = MiddlewareFunc(func(r *Request, next Next) *Response {
		return next(r).WithHeader("X-Shout", "HELLO")
	})

	res := shout.Handle(&Request{}, func(r *Request) *Response { return Text("home") })
	if res == nil || res.Header.Get("X-Shout") != "HELLO" {
		t.Error("Handle should call the function and return its response")
	}
}

func TestThroughRunsThemInOrder(t *testing.T) {
	var steps []string
	step := func(name string) Middleware {
		return MiddlewareFunc(func(r *Request, next Next) *Response {
			steps = append(steps, "into "+name)
			res := next(r)
			steps = append(steps, "out of "+name)

			return res
		})
	}
	home := Handler(func(r *Request) *Response {
		steps = append(steps, "home")

		return Text("Welcome")
	})

	w := send(home.Through(step("session"), step("auth")), "")
	want := []string{"into session", "into auth", "home", "out of auth", "out of session"}
	if !slices.Equal(steps, want) {
		t.Errorf("the steps were\n%v\nbut they should be\n%v", steps, want)
	}
	if w.Body.String() != "Welcome" {
		t.Errorf("the body is %q, but it should be %q", w.Body, "Welcome")
	}
}

func TestThroughNothing(t *testing.T) {
	if w := send(Handler(func(r *Request) *Response { return Text("Welcome") }).Through(), ""); w.Body.String() != "Welcome" {
		t.Errorf("with no middleware the body is %q, but it should be %q", w.Body, "Welcome")
	}
}

func TestRequireToken(t *testing.T) {
	ran := 0
	secret := Handler(func(r *Request) *Response {
		ran++

		return Text("Secret")
	}).Through(RequireToken{Token: "abc"})

	for _, token := range []string{"", "wrong"} {
		if w := send(secret, token); w.Code != 401 || w.Body.String() != `{"message":"Unauthenticated."}` {
			t.Errorf("the token %q gave %d %s, but it should give 401 %s", token, w.Code, w.Body, `{"message":"Unauthenticated."}`)
		}
	}
	if ran != 0 {
		t.Error("the handler ran for somebody without the token. Check it before calling next")
	}
	if w := send(secret, "abc"); w.Code != 200 || w.Body.String() != "Secret" {
		t.Errorf("the right token gave %d %s, but it should give 200 Secret", w.Code, w.Body)
	}
}

func TestSecurityHeaders(t *testing.T) {
	page := Handler(func(r *Request) *Response { return Text("Page") })
	if got := send(page.Through(SecurityHeaders{}), "").Header().Get("X-Frame-Options"); got != "SAMEORIGIN" {
		t.Errorf("X-Frame-Options is %q, but it should be SAMEORIGIN", got)
	}

	strict := Handler(func(r *Request) *Response { return Text("Page").WithHeader("X-Frame-Options", "DENY") })
	if got := send(strict.Through(SecurityHeaders{}), "").Header().Get("X-Frame-Options"); got != "DENY" {
		t.Errorf("the handler chose DENY, but the browser got %q", got)
	}
}

func TestARefusalGetsTheHeadersToo(t *testing.T) {
	page := Handler(func(r *Request) *Response { return Text("Page") })
	w := send(page.Through(SecurityHeaders{}, RequireToken{Token: "abc"}), "")
	if w.Code != 401 || w.Header().Get("X-Frame-Options") != "SAMEORIGIN" {
		t.Errorf("got %d with X-Frame-Options %q, but it should be 401 with SAMEORIGIN. Is the first middleware on the outside?", w.Code, w.Header().Get("X-Frame-Options"))
	}
}
```

```go solution
package exercise

import (
	"encoding/json"
	"maps"
	"net/http"
	"slices"
)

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

// Through wraps the handler in middleware, with the first on the outside.
func (h Handler) Through(middleware ...Middleware) Handler {
	for _, m := range slices.Backward(middleware) {
		next := Next(h)
		h = func(r *Request) *Response {
			return m.Handle(r, next)
		}
	}

	return h
}

// RequireToken refuses requests that don't have the token.
type RequireToken struct {
	Token string
}

// Handle checks the token before it calls next.
func (m RequireToken) Handle(r *Request, next Next) *Response {
	if r.Header.Get("Authorization") != "Bearer "+m.Token {
		return JSON(map[string]string{"message": "Unauthenticated."}).WithStatus(http.StatusUnauthorized)
	}

	return next(r)
}

// SecurityHeaders stops other sites from showing your pages in a frame.
type SecurityHeaders struct{}

// Handle adds the header on the way out.
func (SecurityHeaders) Handle(r *Request, next Next) *Response {
	res := next(r)
	if res.Header.Get("X-Frame-Options") == "" {
		res.Header.Set("X-Frame-Options", "SAMEORIGIN")
	}

	return res
}

/* From the last lesson */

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
