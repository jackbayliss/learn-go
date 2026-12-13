# The full router

You've built two halves of a router already. In Part 1 you matched paths. In Part 2 you made groups that share a table and copy a scope.

Now they meet your handlers and middleware:

```go
route := New()
route.Get("/users/{user}", show)

route.Prefix("/admin").Middleware(RequireToken{Token: "abc"}).Group(func(route *Router) {
	route.Get("/stats", stats)
	route.Post("/users", create)
})

app, err := route.Handler()
```

## You won't need your Match

Go's own `http.ServeMux` matches paths, and go-framework uses it. But it has one habit that will surprise anyone from Laravel:

```go guess
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /users/{user}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "user ", r.PathValue("user"))
	})
	mux.HandleFunc("GET /users/new", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "the form")
	})

	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest("GET", "/users/new", nil))
	fmt.Println(w.Body)
}
```

```want
the form
```

Laravel takes the **first** route that fits, so `/users/{user}` would have won. Go takes the **most specific** one, and the order you write them in doesn't matter.

```quiz
Two routes fit `/posts/new` equally well, and neither is more specific: `GET /posts/{id}` and `GET /posts/{slug}`. What does Go do?

- [ ] It uses the first one
- [ ] It picks one at random
- [x] It refuses to register the second
> They're the same pattern with different names. Go would rather stop you now than guess later.
```

## Turning a panic into an error

Refusing means a **panic**. That's harsh when somebody has 200 routes and two typos. You'd fix one, run it, and find the other.

So go-framework catches each panic and keeps it as an error. This is `register` from `routing/table.go`, with the part that tidies the message left out:

```go
func register(mux *http.ServeMux, pattern string, handler http.Handler) (err error) {
	defer func() {
		if value := recover(); value != nil {
			err = errors.New(fmt.Sprint(value))
		}
	}()

	mux.Handle(pattern, handler)

	return nil
}
```

Read it slowly. It's the defer lesson, doing a real job.

```quiz
`register` ends with `return nil`. When `mux.Handle` panics, what does the caller get?

- [ ] `nil`, because of that last line
- [x] The error, because the deferred function sets the named result
- [ ] The panic
> A panic skips the rest of the function, so `return nil` never runs. The deferred function does, and `err` is what comes back.
```

Try it on something smaller. Make `check` return the problem instead of crashing:

```go try
package main

import (
	"fmt"
	"net/http"
)

func check(pattern string) (err error) {
	http.NewServeMux().Handle(pattern, http.NotFoundHandler())

	return nil
}

func main() {
	for _, pattern := range []string{"GET /users", "GET users"} {
		fmt.Println(pattern, check(pattern) == nil)
	}
}
```

```want
GET /users true
GET users false
```

```go answer
package main

import (
	"fmt"
	"net/http"
)

func check(pattern string) (err error) {
	defer func() {
		if value := recover(); value != nil {
			err = fmt.Errorf("%v", value)
		}
	}()

	http.NewServeMux().Handle(pattern, http.NotFoundHandler())

	return nil
}

func main() {
	for _, pattern := range []string{"GET /users", "GET users"} {
		fmt.Println(pattern, check(pattern) == nil)
	}
}
```

## Copy the middleware too

`Prefix` was safe to copy, because it's text. Middleware is a slice, and you know what `append` can do to a slice that two people share.

```quiz
Two groups are made from one router, and each adds its own middleware. Which line keeps them apart?

- [ ] `scoped.scope.middleware = append(rt.scope.middleware, middleware...)`
- [x] `scoped.scope.middleware = slices.Concat(rt.scope.middleware, middleware)`
- [ ] Either, because the scope was copied
> Copying a struct copies the slice's window, not the items behind it. `Concat` always makes a new list. This is the line go-framework uses.
```

## Try the real one

This page has the real go-framework built in, so you can use the router you're about to copy. The first run has to download it, so give it a moment. After that it's quick.

```go run
package main

import (
	"fmt"

	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func page(r *web.Request) *web.Response { return web.Text("Hello") }

func main() {
	route := routing.New()
	route.Get("/about", page)
	route.Prefix("/admin").Group(func(route *routing.Router) {
		route.Get("/stats", page)
	})

	for _, r := range route.Routes() {
		fmt.Println(r.Methods, r.URI)
	}

	route.Get("/about", page)
	_, err := route.Handler()
	fmt.Println(err)
}
```

The second `/about` didn't crash anything. You got an error that says which routes clash, and that's the part you're building next.

## Your turn

The types, `New`, `derive` and `Group` are written, and so is everything from before. Add:

1. **`Get` and `Post`** make a `Route` with a copy of the router's scope, add it to the table, and return it. Its path is the prefix and then `path`. Its method is `"GET"` or `"POST"`, which Go also calls `http.MethodGet` and `http.MethodPost`.
2. **`Prefix` and `Middleware` on `Router`** return a new router. The old one doesn't change.
3. **`Middleware` on `Route`** adds to that one route, after what it got from its group.
4. **`register`**, as above.
5. **`Handler`** registers every route on a new mux, with its handler wrapped in its middleware. If any go wrong, return **all** the errors together, each starting with the route, such as `GET /users: `.

```hint
`Get` and `Post` only differ by one word. Write `add(method, path string, handler Handler) *Route` and have both call it.
```

```hint
In `Handler`, loop over `rt.table.routes`. The pattern is `route.method + " " + route.path`, and what you register is `route.handler.Through(route.middleware...)`. Your `Handler` type has a `ServeHTTP`, so a mux takes it as it is.
```

```hint
Collect problems with `problems = append(problems, fmt.Errorf("%s: %w", pattern, err))`. After the loop, `if len(problems) > 0 { return nil, errors.Join(problems...) }`.
```

```go starter
package exercise

import (
	"encoding/json"
	"maps"
	"net/http"
	"slices"
)

// scope is what a router adds to the routes registered through it.
type scope struct {
	prefix     string
	middleware []Middleware
}

// table is the routes that every router shares.
type table struct {
	routes []*Route
}

// Router registers routes.
type Router struct {
	table *table
	scope scope
}

// Route is one registered route.
type Route struct {
	scope
	method  string
	path    string
	handler Handler
}

// New returns an empty router.
func New() *Router {
	return &Router{table: &table{}}
}

// derive returns a new router with the same table and a copy of the scope.
func (rt *Router) derive() *Router {
	return &Router{table: rt.table, scope: rt.scope}
}

// Group calls register with the router, so you can register routes inside it.
func (rt *Router) Group(register func(route *Router)) {
	register(rt)
}

// Get registers a route for GET requests.

// Post registers a route for POST requests.

// Prefix returns a router that puts prefix before each path.

// Middleware returns a router that adds middleware to each route.

// Middleware adds middleware to this route.

// register adds a pattern to mux, and returns an error where mux would panic.

// Handler returns everything registered so far as one handler.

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
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func says(text string) Handler {
	return func(r *Request) *Response { return Text(text) }
}

// mark adds name to the response's X-Trail header on the way out.
func mark(name string) Middleware {
	return MiddlewareFunc(func(r *Request, next Next) *Response {
		res := next(r)

		return res.WithHeader("X-Trail", strings.TrimSpace(name+" "+res.Header.Get("X-Trail")))
	})
}

func start(t *testing.T, route *Router) http.Handler {
	t.Helper()

	app, err := route.Handler()
	if err != nil {
		t.Fatalf("Handler gave the error %v", err)
	}

	return app
}

func check(t *testing.T, app http.Handler, method, path string, status int, body, trail string) {
	t.Helper()

	w := httptest.NewRecorder()
	app.ServeHTTP(w, httptest.NewRequest(method, path, nil))
	if w.Code != status || body != "" && w.Body.String() != body {
		t.Errorf("%s %s gave %d %q, but it should give %d %q", method, path, w.Code, w.Body, status, body)
	}
	if got := w.Header().Get("X-Trail"); got != trail {
		t.Errorf("%s %s went through the middleware %q, but it should go through %q", method, path, got, trail)
	}
}

func TestRoutes(t *testing.T) {
	route := New()
	route.Get("/users", says("list"))
	route.Post("/users", says("created"))
	route.Get("/users/{user}", func(r *Request) *Response { return Text("user " + r.PathValue("user")) })

	app := start(t, route)
	check(t, app, "GET", "/users", 200, "list", "")
	check(t, app, "POST", "/users", 200, "created", "")
	check(t, app, "GET", "/users/7", 200, "user 7", "")
	check(t, app, "GET", "/nope", 404, "", "")
	check(t, app, "POST", "/users/7", 405, "", "")
}

func TestGroups(t *testing.T) {
	route := New()
	route.Prefix("/admin").Middleware(mark("auth")).Group(func(route *Router) {
		route.Get("/stats", says("stats"))
		route.Prefix("/users").Middleware(mark("log")).Get("/{user}", says("user"))
	})
	route.Get("/about", says("about"))

	app := start(t, route)
	check(t, app, "GET", "/admin/stats", 200, "stats", "auth")
	check(t, app, "GET", "/admin/users/7", 200, "user", "auth log")
	check(t, app, "GET", "/about", 200, "about", "")
}

func TestMiddlewareOnOneRoute(t *testing.T) {
	route := New()
	group := route.Middleware(mark("auth"))
	group.Get("/one", says("one")).Middleware(mark("cache"), mark("log"))
	group.Get("/two", says("two"))

	app := start(t, route)
	check(t, app, "GET", "/one", 200, "one", "auth cache log")
	check(t, app, "GET", "/two", 200, "two", "auth")
}

func TestGroupsDoNotShareMiddleware(t *testing.T) {
	route := New()
	base := route.Middleware(mark("a")).Middleware(mark("b")).Middleware(mark("c"))
	web := base.Middleware(mark("csrf"))
	api := base.Middleware(mark("throttle"))
	web.Get("/web", says("web"))
	api.Get("/api", says("api"))

	app := start(t, route)
	check(t, app, "GET", "/web", 200, "web", "a b c csrf")
	check(t, app, "GET", "/api", 200, "api", "a b c throttle")
}

func TestEveryMistakeIsReported(t *testing.T) {
	route := New()
	route.Get("/fine", says("fine"))
	route.Get("/users/{id", says("no closing brace"))
	route.Post("/posts", says("first"))
	route.Post("/posts", says("again"))

	app, err := route.Handler()
	if err == nil {
		t.Fatal("two of those routes are broken, but Handler gave no error")
	}
	if app != nil {
		t.Error("Handler should return nil along with its error")
	}
	for _, want := range []string{"GET /users/{id: ", "POST /posts: "} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the error doesn't mention %q:\n%v", want, err)
		}
	}
}
```

```go solution
package exercise

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"slices"
)

// scope is what a router adds to the routes registered through it.
type scope struct {
	prefix     string
	middleware []Middleware
}

// table is the routes that every router shares.
type table struct {
	routes []*Route
}

// Router registers routes.
type Router struct {
	table *table
	scope scope
}

// Route is one registered route.
type Route struct {
	scope
	method  string
	path    string
	handler Handler
}

// New returns an empty router.
func New() *Router {
	return &Router{table: &table{}}
}

// derive returns a new router with the same table and a copy of the scope.
func (rt *Router) derive() *Router {
	return &Router{table: rt.table, scope: rt.scope}
}

// Group calls register with the router, so you can register routes inside it.
func (rt *Router) Group(register func(route *Router)) {
	register(rt)
}

// Get registers a route for GET requests.
func (rt *Router) Get(path string, handler Handler) *Route {
	return rt.add(http.MethodGet, path, handler)
}

// Post registers a route for POST requests.
func (rt *Router) Post(path string, handler Handler) *Route {
	return rt.add(http.MethodPost, path, handler)
}

func (rt *Router) add(method, path string, handler Handler) *Route {
	route := &Route{scope: rt.scope, method: method, path: rt.scope.prefix + path, handler: handler}
	rt.table.routes = append(rt.table.routes, route)

	return route
}

// Prefix returns a router that puts prefix before each path.
func (rt *Router) Prefix(prefix string) *Router {
	scoped := rt.derive()
	scoped.scope.prefix += prefix

	return scoped
}

// Middleware returns a router that adds middleware to each route.
func (rt *Router) Middleware(middleware ...Middleware) *Router {
	scoped := rt.derive()
	scoped.scope.middleware = slices.Concat(rt.scope.middleware, middleware)

	return scoped
}

// Middleware adds middleware to this route.
func (route *Route) Middleware(middleware ...Middleware) *Route {
	route.middleware = slices.Concat(route.middleware, middleware)

	return route
}

// register adds a pattern to mux, and returns an error where mux would panic.
func register(mux *http.ServeMux, pattern string, handler http.Handler) (err error) {
	defer func() {
		if value := recover(); value != nil {
			err = errors.New(fmt.Sprint(value))
		}
	}()

	mux.Handle(pattern, handler)

	return nil
}

// Handler returns everything registered so far as one handler.
func (rt *Router) Handler() (http.Handler, error) {
	mux := http.NewServeMux()

	var problems []error
	for _, route := range rt.table.routes {
		pattern := route.method + " " + route.path
		if err := register(mux, pattern, route.handler.Through(route.middleware...)); err != nil {
			problems = append(problems, fmt.Errorf("%s: %w", pattern, err))
		}
	}
	if len(problems) > 0 {
		return nil, errors.Join(problems...)
	}

	return mux, nil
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
