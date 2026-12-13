# Follow a request through go-framework

You've built the pieces. Now go and read the real ones.

You're going to follow one request, `GET /users/7`, from the moment it arrives to the moment it leaves. Open each link as you go. They all point at one version from December 2026, so the line numbers will stay right.

You won't understand every line, and you don't have to. Look for the shape you already know, and let the rest go past.

## Six stops

**1. The front door.** [`laravel.go`, line 698](https://github.com/laravel/go-framework/blob/e20056d861742a5057210381ad24f81381c5c50f/laravel.go#L698)

```go
func (a *App) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	a.kernel.ServeHTTP(w, r)
}
```

A whole Laravel app is an `http.Handler`, the same as your mux was.

**2. The kernel.** [`web/kernel.go`, line 131](https://github.com/laravel/go-framework/blob/e20056d861742a5057210381ad24f81381c5c50f/web/kernel.go#L131)

This is your `ServeHTTP`, grown up. It wraps Go's request, runs the handler, and writes the response. Find the line `res = k.Handler.Respond(r)`. Most of what's around it is logging and tidying up.

**3. Global middleware.** [`laravel.go`, line 611](https://github.com/laravel/go-framework/blob/e20056d861742a5057210381ad24f81381c5c50f/laravel.go#L611)

```go
Handler:    handler.Through(m.Global...),
```

You wrote `Through`. Here it wraps the **router itself**, so these run before anyone knows which route it is.

**4. Finding the route.** [`routing/table.go`, line 342](https://github.com/laravel/go-framework/blob/e20056d861742a5057210381ad24f81381c5c50f/routing/table.go#L342)

`dispatch` picks the route. This is the one part you haven't built, and you're about to.

**5. The route's middleware, then your handler.** [`routing/table.go`, line 244](https://github.com/laravel/go-framework/blob/e20056d861742a5057210381ad24f81381c5c50f/routing/table.go#L244)

`pipeline` calls `Through` again, with the route's own middleware. Inside all of that is `route.handler(r)`, which is the code somebody wrote for their app.

**6. Back out.** [`web/web.go`, line 76](https://github.com/laravel/go-framework/blob/e20056d861742a5057210381ad24f81381c5c50f/web/web.go#L76)

`Respond` runs at every layer on the way back, and turns a `Fail` or a panic into a page. Then the kernel writes it.

Close the tabs and put it together from memory:

```go order
package main

import "fmt"

func main() {
	fmt.Println("the kernel wraps the request")
	fmt.Println("global middleware, going in")
	fmt.Println("the router finds the route")
	fmt.Println("the route's middleware, going in")
	fmt.Println("your handler")
	fmt.Println("the route's middleware, coming out")
	fmt.Println("global middleware, coming out")
	fmt.Println("the kernel writes the response")
}
```

```want
the kernel wraps the request
global middleware, going in
the router finds the route
the route's middleware, going in
your handler
the route's middleware, coming out
global middleware, coming out
the kernel writes the response
```

```quiz
`route.Without(SomeMiddleware{})` takes a middleware off one route. Why can't it take off a **global** one?

- [ ] Global middleware is private
- [x] Global middleware has already run before the route is known
- [ ] It can
> You could have worked that out from the order above. That's what knowing the path of a request gives you.
```

## Watch it happen

That was from memory. This is the real go-framework, running on this page. The two middleware print a line on the way in and on the way out:

```go run
package main

import (
	"fmt"
	"net/http/httptest"

	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func watch(name string) web.Middleware {
	return web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
		fmt.Println(name, "going in")
		res := next(r)
		fmt.Println(name, "coming out")

		return res
	})
}

func main() {
	route := routing.New()
	route.Middleware(watch("  route middleware")).Get("/users/{user}", func(r *web.Request) *web.Response {
		fmt.Println("    your handler")

		return web.Text("User " + r.PathValue("user"))
	})

	handler, err := route.Handler()
	if err != nil {
		fmt.Println(err)
		return
	}
	app := &web.Kernel{Handler: handler.Through(watch("global middleware"))}

	for _, path := range []string{"/users/7", "/nope"} {
		w := httptest.NewRecorder()
		app.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		fmt.Println("GET", path, "→", w.Code)
		fmt.Println()
	}
}
```

Look at `/nope`. The global middleware saw it, and the route's didn't, because there was no route. Change `your handler` to `panic("a bug")` and run it again. The middleware still come out in order, and the visitor gets a 500.

## The one part you haven't built

Your router registered each handler on Go's mux, and the mux **ran** it. That had a cost: for a page that doesn't exist, the mux writes its own 404 straight to the browser. No JSON, no error page, and middleware can't touch it.

go-framework wants the 404 to be a response like any other. So it plays a trick on the mux:

1. It registers a `match` for each route. When a match is "served", it doesn't answer. It only says "it was me".
2. It serves the mux with a **pretend writer**, called a `probe`, which throws away whatever is written to it.
3. Then it looks at the probe. If a match left its name, run that route's handler. If not, return a 404 of its own.

```tap
func (m *match) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	w.(*probe).matched = m
}
---
m *match => The route that the mux chose.
w http.ResponseWriter => The mux thinks this is a browser.
_ *http.Request => It doesn't need the request, so it has no name.
w.(*probe) => A type assertion: "I know this is really a probe."
.matched = m => Leaves a note that says which route it was.
---
Which part knows that the writer isn't a real one? => w.(*probe)
```

It's an interface trick. The mux asks for an `http.ResponseWriter`, and anything with the three right methods will do.

```quiz
Why go to this trouble, when go-framework could match paths with its own code?

- [ ] Go's mux is the only way to match a path
- [x] Go's mux is fast, well tested, and finds conflicting routes
- [ ] It was quicker to write
> And serving the mux fills in `r.PathValue` as well, so that comes free.
```

When the path is right but the method is wrong, the mux answers 405 and sets a header called `Allow`, such as `GET, HEAD`. Your probe will have that header too, so you can tell a 405 from a 404:

```go guess
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

func main() {
	mux := http.NewServeMux()
	mux.Handle("GET /users/{user}", http.NotFoundHandler())

	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest("DELETE", "/users/7", nil))
	fmt.Println(w.Code, w.Header().Get("Allow"))
}
```

```want
405 GET, HEAD
```

## Now read a pull request

`Precognitive` was added in [pull request 675](https://github.com/laravel/go-framework/pull/675), and you built a small version of it. Read that one first. Look for `Prepend` in `routing/router.go`, and the sentinel error in `web/validate.go`.

Then use the feature it added. This asks the real framework to check a title without saving anything, but the route doesn't support that yet. Run it to see what it says, then add one call.

```go try
package main

import (
	"fmt"
	"net/http/httptest"
	"strings"

	"go.laravel.com/routing"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type NewPost struct {
	Title string `json:"title"`
}

func (p *NewPost) Rules() validation.Rules {
	return validation.For(p, rule.Field(&p.Title, rule.Required))
}

func store(r *web.Request) *web.Response {
	post, err := r.Validate[NewPost]()
	if err != nil {
		return web.Fail(err)
	}
	fmt.Println("saving", post.Title)

	return web.JSON(post).WithStatus(201)
}

func main() {
	route := routing.New()
	route.Post("/posts", store)

	handler, err := route.Handler()
	if err != nil {
		fmt.Println(err)
		return
	}

	r := httptest.NewRequest("POST", "/posts", strings.NewReader(`{"title": "Hello"}`))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Accept", "application/json")
	r.Header.Set("Precognition", "true")
	w := httptest.NewRecorder()
	app := &web.Kernel{Handler: handler}
	app.ServeHTTP(w, r)
	fmt.Println(w.Code, w.Body)
}
```

```want
204
```

```go answer
package main

import (
	"fmt"
	"net/http/httptest"
	"strings"

	"go.laravel.com/routing"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type NewPost struct {
	Title string `json:"title"`
}

func (p *NewPost) Rules() validation.Rules {
	return validation.For(p, rule.Field(&p.Title, rule.Required))
}

func store(r *web.Request) *web.Response {
	post, err := r.Validate[NewPost]()
	if err != nil {
		return web.Fail(err)
	}
	fmt.Println("saving", post.Title)

	return web.JSON(post).WithStatus(201)
}

func main() {
	route := routing.New()
	route.Post("/posts", store).Precognitive()

	handler, err := route.Handler()
	if err != nil {
		fmt.Println(err)
		return
	}

	r := httptest.NewRequest("POST", "/posts", strings.NewReader(`{"title": "Hello"}`))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Accept", "application/json")
	r.Header.Set("Precognition", "true")
	w := httptest.NewRecorder()
	app := &web.Kernel{Handler: handler}
	app.ServeHTTP(w, r)
	fmt.Println(w.Code, w.Body)
}
```

Nothing was saved, and the 204 means "that would have been fine".

When you find something to fix in there, these make a pull request easy to say yes to:

- It changes **one** thing.
- It has a test that fails without the change.
- It says what went wrong for a real person, before it says how you fixed it.

Docs and error messages count, and GitHub lets you edit those on the website. You've just learned all this, so you can see what's confusing better than the people who wrote it.

## Your turn

Build the trick. `Request`, `Response`, `Handler` and `Fail` are in the editor, and so are the `match` and `probe` types.

1. **`match`'s `ServeHTTP`** leaves its note in the probe.
2. **`probe`** needs `Header`, `Write` and `WriteHeader` to be an `http.ResponseWriter`. Only `Header` has to do something: it returns the probe's header.
3. **`find(mux, r)`** serves the mux with a new probe. It returns the match, or `nil`, and the probe's `Allow` header.
4. **`Dispatch(mux)`** returns a `Handler`:
   - If there's a match, run its handler.
   - If not, but there's an `Allow`, answer 405 as JSON, with the same `Allow` header.
   - Otherwise it's a 404, as JSON.

```hint
`Write` has to report how much it wrote, or the mux thinks it failed: `func (p *probe) Write(b []byte) (int, error) { return len(b), nil }`. `WriteHeader` can be empty.
```

```hint
In `find`: `p := &probe{header: http.Header{}}`, then `mux.ServeHTTP(p, r)`, then `return p.matched, p.header.Get("Allow")`.
```

```hint
In `Dispatch`, return a `func(r *Request) *Response`. Call `find(mux, r.Request)`, because the mux wants Go's own request. `Abort(405).WithHeader("Allow", allow)` gives you the 405, and `render` keeps the headers.
```

```go starter
package exercise

import (
	"cmp"
	"encoding/json"
	"errors"
	"maps"
	"net/http"
)

// match is what the mux holds for each route.
type match struct {
	handler Handler
}

// ServeHTTP leaves a note in the probe instead of answering.
func (m *match) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
}

// probe is a pretend browser. It keeps the match, and the headers.
type probe struct {
	header  http.Header
	matched *match
}

// Header returns the headers, as a ResponseWriter has to.

// Write throws b away.

// WriteHeader throws the status away.

// find returns the route that answers r. If there's none, it returns the
// methods that the path does answer.

// Dispatch returns a handler that runs the route that mux chooses.
func Dispatch(mux *http.ServeMux) Handler {
	return func(r *Request) *Response {
		return nil
	}
}

/* From the last part */

// Request is a request from a browser. It has everything Go's own has.
type Request struct {
	*http.Request
}

// Response is an answer that hasn't been sent yet.
type Response struct {
	Status int
	Header http.Header
	Body   []byte

	err error
}

// Handler answers a request.
type Handler func(r *Request) *Response

// Respond runs the handler and always returns a finished response.
func (h Handler) Respond(r *Request) *Response {
	res := h(r)
	if res == nil {
		return NoContent()
	}
	if res.err != nil {
		return render(res)
	}

	return res
}

// render turns a failed response into one that a visitor can read, and keeps
// its headers.
func render(failed *Response) *Response {
	message := "Server Error"
	if chosen, ok := errors.AsType[HasStatus](failed.err); ok && failed.Status < 500 {
		message = chosen.Error()
	}

	res := JSON(map[string]string{"message": message}).WithStatus(failed.Status)
	maps.Copy(res.Header, failed.Header)

	return res
}

// ServeHTTP runs the handler and sends what it returned.
func (h Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	res := h.Respond(&Request{Request: r})

	maps.Copy(w.Header(), res.Header)
	w.WriteHeader(res.Status)
	w.Write(res.Body)
}

// Fail returns the response for err.
func Fail(err error) *Response {
	return &Response{Status: StatusOf(err), Header: http.Header{}, err: err}
}

// Abort returns a failed response with this status.
func Abort(status int) *Response {
	return Fail(&Error{Status: status})
}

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
	"net/http"
	"net/http/httptest"
	"testing"
)

var _ http.ResponseWriter = (*probe)(nil)

func app() Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /users/{user}", &match{handler: func(r *Request) *Response {
		return JSON(map[string]string{"user": r.PathValue("user")})
	}})
	mux.Handle("POST /users", &match{handler: func(r *Request) *Response { return Abort(403) }})

	return Dispatch(mux)
}

func check(t *testing.T, h Handler, method, path string, status int, body string) *httptest.ResponseRecorder {
	t.Helper()

	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(method, path, nil))
	if w.Code != status || w.Body.String() != body {
		t.Errorf("%s %s gave\n%d %s\nbut it should give\n%d %s", method, path, w.Code, w.Body, status, body)
	}

	return w
}

func TestItRunsTheRoute(t *testing.T) {
	check(t, app(), "GET", "/users/7", 200, `{"user":"7"}`)
	check(t, app(), "POST", "/users", 403, `{"message":"Forbidden"}`)
}

func TestFindDoesNotRunTheHandler(t *testing.T) {
	ran := false
	mux := http.NewServeMux()
	mux.Handle("GET /", &match{handler: func(r *Request) *Response {
		ran = true

		return nil
	}})

	matched, _ := find(mux, httptest.NewRequest("GET", "/", nil))
	if matched == nil {
		t.Error("find gave no match for GET /")
	}
	if ran {
		t.Error("find ran the handler, but it should only say which route it was")
	}
}

func TestNotFoundIsJSON(t *testing.T) {
	w := check(t, app(), "GET", "/nope", 404, `{"message":"Not Found"}`)
	if got := w.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("its Content-Type is %q, but it should be application/json", got)
	}
}

func TestTheWrongMethod(t *testing.T) {
	w := check(t, app(), "DELETE", "/users/7", 405, `{"message":"Method Not Allowed"}`)
	if got := w.Header().Get("Allow"); got != "GET, HEAD" {
		t.Errorf("its Allow header is %q, but it should be %q", got, "GET, HEAD")
	}
}

func TestGlobalMiddlewareSeesThe404(t *testing.T) {
	routes := app()
	stamped := Handler(func(r *Request) *Response {
		return routes.Respond(r).WithHeader("X-Frame-Options", "SAMEORIGIN")
	})

	w := check(t, stamped, "GET", "/nope", 404, `{"message":"Not Found"}`)
	if got := w.Header().Get("X-Frame-Options"); got != "SAMEORIGIN" {
		t.Errorf("the 404 has X-Frame-Options %q, but it should have SAMEORIGIN", got)
	}
}
```

```go solution
package exercise

import (
	"cmp"
	"encoding/json"
	"errors"
	"maps"
	"net/http"
)

// match is what the mux holds for each route.
type match struct {
	handler Handler
}

// ServeHTTP leaves a note in the probe instead of answering.
func (m *match) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	w.(*probe).matched = m
}

// probe is a pretend browser. It keeps the match, and the headers.
type probe struct {
	header  http.Header
	matched *match
}

// Header returns the headers, as a ResponseWriter has to.
func (p *probe) Header() http.Header {
	return p.header
}

// Write throws b away.
func (p *probe) Write(b []byte) (int, error) {
	return len(b), nil
}

// WriteHeader throws the status away.
func (p *probe) WriteHeader(int) {}

// find returns the route that answers r. If there's none, it returns the
// methods that the path does answer.
func find(mux *http.ServeMux, r *http.Request) (*match, string) {
	p := &probe{header: http.Header{}}
	mux.ServeHTTP(p, r)

	return p.matched, p.header.Get("Allow")
}

// Dispatch returns a handler that runs the route that mux chooses.
func Dispatch(mux *http.ServeMux) Handler {
	return func(r *Request) *Response {
		matched, allow := find(mux, r.Request)
		if matched != nil {
			return matched.handler(r)
		}
		if allow != "" {
			return Abort(http.StatusMethodNotAllowed).WithHeader("Allow", allow)
		}

		return Abort(http.StatusNotFound)
	}
}

/* From the last part */

// Request is a request from a browser. It has everything Go's own has.
type Request struct {
	*http.Request
}

// Response is an answer that hasn't been sent yet.
type Response struct {
	Status int
	Header http.Header
	Body   []byte

	err error
}

// Handler answers a request.
type Handler func(r *Request) *Response

// Respond runs the handler and always returns a finished response.
func (h Handler) Respond(r *Request) *Response {
	res := h(r)
	if res == nil {
		return NoContent()
	}
	if res.err != nil {
		return render(res)
	}

	return res
}

// render turns a failed response into one that a visitor can read, and keeps
// its headers.
func render(failed *Response) *Response {
	message := "Server Error"
	if chosen, ok := errors.AsType[HasStatus](failed.err); ok && failed.Status < 500 {
		message = chosen.Error()
	}

	res := JSON(map[string]string{"message": message}).WithStatus(failed.Status)
	maps.Copy(res.Header, failed.Header)

	return res
}

// ServeHTTP runs the handler and sends what it returned.
func (h Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	res := h.Respond(&Request{Request: r})

	maps.Copy(w.Header(), res.Header)
	w.WriteHeader(res.Status)
	w.Write(res.Body)
}

// Fail returns the response for err.
func Fail(err error) *Response {
	return &Response{Status: StatusOf(err), Header: http.Header{}, err: err}
}

// Abort returns a failed response with this status.
func Abort(status int) *Response {
	return Fail(&Error{Status: status})
}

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
