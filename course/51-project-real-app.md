# Project: an app on go-framework

You've read the real framework, and built a small one. Now use it.

This is a whole app. It's the real router, the real validation and the real kernel, running on this page:

```go run
package main

import (
	"fmt"
	"net/http/httptest"

	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func show(r *web.Request) *web.Response {
	return web.JSON(map[string]string{"book": r.PathValue("book")})
}

func main() {
	route := routing.New()
	route.Get("/books/{book}", show)

	handler, err := route.Handler()
	if err != nil {
		fmt.Println(err)
		return
	}
	app := &web.Kernel{Handler: handler}

	w := httptest.NewRecorder()
	app.ServeHTTP(w, httptest.NewRequest("GET", "/books/7", nil))
	fmt.Println(w.Code, w.Body)
}
```

You could explain every line of that now. Try adding a route of your own.

Normally `laravel.New` makes the kernel, along with a database, a queue and the rest. An app this small doesn't need them.

## Forms

A form is a struct with a `Rules` method. `r.Validate` fills it in and checks it:

```tap
func (b *NewBook) Rules() validation.Rules {
	return validation.For(b,
		rule.Field(&b.Title, rule.Required, rule.Max(50)),
	)
}
---
(b *NewBook) => The form. It's a pointer, so the rules can point at its real fields.
validation.Rules => What every form gives back.
validation.For(b, => "These are the rules for this form."
&b.Title => Which field. It's the address, so there's no field name in quotes to mistype.
rule.Required => It can't be empty.
rule.Max(50) => At most 50 characters.
---
Which part says which field the rules are for? => &b.Title
Which part would you change to allow longer titles? => rule.Max(50)
```

```quiz
In PHP you'd write `'title' => 'required|max:50'`. What does `rule.Field(&b.Title, ...)` give you that the PHP one doesn't?

- [ ] It runs faster
- [x] If you mistype the field, it won't compile
- [ ] It can check more than one rule
> `b.Titel` doesn't exist, so Go stops you. In PHP, `'titel'` would quietly check a field that nobody sends.
```

When validation fails, hand the error to `web.Fail`, and the framework writes the 422 for you. Finish `store` so a missing title is refused:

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

type NewBook struct {
	Title string `json:"title"`
}

func (b *NewBook) Rules() validation.Rules {
	return validation.For(b, rule.Field(&b.Title, rule.Required))
}

func store(r *web.Request) *web.Response {
	book, _ := r.Validate[NewBook]()

	return web.JSON(book).WithStatus(201)
}

func main() {
	route := routing.New()
	route.Post("/books", store)

	handler, err := route.Handler()
	if err != nil {
		fmt.Println(err)
		return
	}
	app := &web.Kernel{Handler: handler}

	for _, body := range []string{`{"title":"Dune"}`, `{"title":""}`} {
		r := httptest.NewRequest("POST", "/books", strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Accept", "application/json")
		w := httptest.NewRecorder()
		app.ServeHTTP(w, r)
		fmt.Println(w.Code, strings.Contains(w.Body.String(), "The title field is required."))
	}
}
```

```want
201 false
422 true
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

type NewBook struct {
	Title string `json:"title"`
}

func (b *NewBook) Rules() validation.Rules {
	return validation.For(b, rule.Field(&b.Title, rule.Required))
}

func store(r *web.Request) *web.Response {
	book, err := r.Validate[NewBook]()
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(book).WithStatus(201)
}

func main() {
	route := routing.New()
	route.Post("/books", store)

	handler, err := route.Handler()
	if err != nil {
		fmt.Println(err)
		return
	}
	app := &web.Kernel{Handler: handler}

	for _, body := range []string{`{"title":"Dune"}`, `{"title":""}`} {
		r := httptest.NewRequest("POST", "/books", strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Accept", "application/json")
		w := httptest.NewRecorder()
		app.ServeHTTP(w, r)
		fmt.Println(w.Code, strings.Contains(w.Body.String(), "The title field is required."))
	}
}
```

## When there's no form to blame

Sometimes nothing is wrong with a form, but the answer is still no. `web.Abort` answers with a status, as `abort()` does in Laravel. It's the one you built:

```go
if !ok {
	return web.Abort(404)
}
```

It works in a middleware too. This one is closed until nine in the morning:

```go
func openingHours(r *web.Request, next web.Next) *web.Response {
	if time.Now().Hour() < 9 {
		return web.Abort(403)
	}

	return next(r)
}
```

To use it on a group, turn the function into a middleware with `web.MiddlewareFunc(openingHours)`. You built that one as well.

## Your turn

Build a library's API. The `Library` is written for you, and it's safe to share. Write `NewApp(library *Library) (http.Handler, error)` with these routes:

| Request | Answer |
| --- | --- |
| `GET /books` | 200 and every book |
| `GET /books/{id}` | 200 and the book, or a 404 |
| `POST /books` with a title | 201 and the new book |
| `POST /books` with no title, or one over 50 characters | 422 |
| `GET /admin/stats` | 200 and `{"books":2}`, or a 401 for anyone who isn't signed in |

`POST /books` supports live validation. For `/admin`, use a group with a middleware. Someone is signed in when their request has an `Authorization` header, whatever is in it.

```hint
Start with `GET /books`: make a router, add the route with `web.JSON(library.All())`, call `route.Handler()`, and return `&web.Kernel{Handler: handler}`. Get that test green first.
```

```hint
`web.Abort(404)` and `web.Abort(401)` give you the error responses. Read the id with `strconv.Atoi(r.PathValue("id"))`, and treat one that isn't a number as a 404.
```

```hint
The group is `route.Prefix("/admin").Middleware(web.MiddlewareFunc(signedIn)).Group(func(route *routing.Router) { ... })`. `signedIn` takes `(r *web.Request, next web.Next)`, and returns either `web.Abort(401)` or `next(r)`.
```

```go starter
package exercise

import (
	"net/http"
	"slices"
	"sync"

	"go.laravel.com/validation"
)

// Book is one book in the library.
type Book struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
}

// Library looks after the books.
type Library struct {
	mu    sync.Mutex
	books []Book
}

// Add puts a new book in the library and returns it.
func (l *Library) Add(title string) Book {
	l.mu.Lock()
	defer l.mu.Unlock()

	book := Book{ID: len(l.books) + 1, Title: title}
	l.books = append(l.books, book)

	return book
}

// All returns every book.
func (l *Library) All() []Book {
	l.mu.Lock()
	defer l.mu.Unlock()

	return slices.Clone(l.books)
}

// Find returns the book with id, and whether there is one.
func (l *Library) Find(id int) (Book, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if id < 1 || id > len(l.books) {
		return Book{}, false
	}

	return l.books[id-1], true
}

// NewBook is the form for adding a book.
type NewBook struct {
	Title string `json:"title"`
}

// Rules says what a new book needs.
func (b *NewBook) Rules() validation.Rules {
	return validation.For(b)
}

// NewApp returns the library's API.
func NewApp(library *Library) (http.Handler, error) {
	return http.NotFoundHandler(), nil
}
```

```go test
package exercise

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func start(t *testing.T) (http.Handler, *Library) {
	t.Helper()

	library := &Library{}
	library.Add("Dune")
	library.Add("Emma")
	app, err := NewApp(library)
	if err != nil {
		t.Fatalf("NewApp gave the error %v", err)
	}

	return app, library
}

// send makes a JSON request. The headers are names and values in turn.
func send(app http.Handler, method, path, body string, headers ...string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Header.Set("Accept", "application/json")
	r.Header.Set("Content-Type", "application/json")
	for i := 0; i < len(headers); i += 2 {
		r.Header.Set(headers[i], headers[i+1])
	}
	w := httptest.NewRecorder()
	app.ServeHTTP(w, r)

	return w
}

func check(t *testing.T, w *httptest.ResponseRecorder, request string, status int, want string) {
	t.Helper()

	if got := strings.TrimSpace(w.Body.String()); w.Code != status || got != want {
		t.Errorf("%s gave\n%d %s\nbut it should give\n%d %s", request, w.Code, got, status, want)
	}
}

func TestListing(t *testing.T) {
	app, _ := start(t)
	check(t, send(app, "GET", "/books", ""), "GET /books", 200, `[{"id":1,"title":"Dune"},{"id":2,"title":"Emma"}]`)
}

func TestOneBook(t *testing.T) {
	app, _ := start(t)
	check(t, send(app, "GET", "/books/2", ""), "GET /books/2", 200, `{"id":2,"title":"Emma"}`)
}

func TestMissingBooks(t *testing.T) {
	app, _ := start(t)
	for _, path := range []string{"/books/9", "/books/banana"} {
		check(t, send(app, "GET", path, ""), "GET "+path, 404, `{"message":"Not Found"}`)
	}
}

func TestAddingABook(t *testing.T) {
	app, library := start(t)
	check(t, send(app, "POST", "/books", `{"title":"Ulysses"}`), "POST /books", 201, `{"id":3,"title":"Ulysses"}`)
	if len(library.All()) != 3 {
		t.Errorf("the library has %d books after adding one to 2", len(library.All()))
	}
}

func TestBadTitles(t *testing.T) {
	app, library := start(t)
	for _, title := range []string{"", strings.Repeat("a", 51)} {
		w := send(app, "POST", "/books", `{"title":"`+title+`"}`)
		var answer struct{ Errors map[string][]string }
		if err := json.Unmarshal(w.Body.Bytes(), &answer); w.Code != 422 || err != nil || len(answer.Errors["title"]) == 0 {
			t.Errorf("a title of %d letters gave %d %s, but it should give 422 with an error for title", len(title), w.Code, w.Body)
		}
	}
	if len(library.All()) != 2 {
		t.Error("a bad title was added to the library anyway")
	}
}

func TestLiveValidation(t *testing.T) {
	app, library := start(t)
	if w := send(app, "POST", "/books", `{"title":"Ulysses"}`, "Precognition", "true"); w.Code != 204 {
		t.Errorf("a live validation request gave %d, but it should give 204. Is the route precognitive?", w.Code)
	}
	if len(library.All()) != 2 {
		t.Error("a live validation request added the book, but it was only asking")
	}
}

func TestStatsNeedYouToSignIn(t *testing.T) {
	app, _ := start(t)
	if w := send(app, "GET", "/admin/stats", ""); w.Code != 401 {
		t.Errorf("GET /admin/stats gave a guest %d, but it should give 401", w.Code)
	}
	check(t, send(app, "GET", "/admin/stats", "", "Authorization", "Bearer gizmo"), "GET /admin/stats, signed in,", 200, `{"books":2}`)
}
```

```go solution
package exercise

import (
	"net/http"
	"slices"
	"strconv"
	"sync"

	"go.laravel.com/routing"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

// Book is one book in the library.
type Book struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
}

// Library looks after the books.
type Library struct {
	mu    sync.Mutex
	books []Book
}

// Add puts a new book in the library and returns it.
func (l *Library) Add(title string) Book {
	l.mu.Lock()
	defer l.mu.Unlock()

	book := Book{ID: len(l.books) + 1, Title: title}
	l.books = append(l.books, book)

	return book
}

// All returns every book.
func (l *Library) All() []Book {
	l.mu.Lock()
	defer l.mu.Unlock()

	return slices.Clone(l.books)
}

// Find returns the book with id, and whether there is one.
func (l *Library) Find(id int) (Book, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if id < 1 || id > len(l.books) {
		return Book{}, false
	}

	return l.books[id-1], true
}

// NewBook is the form for adding a book.
type NewBook struct {
	Title string `json:"title"`
}

// Rules says what a new book needs.
func (b *NewBook) Rules() validation.Rules {
	return validation.For(b,
		rule.Field(&b.Title, rule.Required, rule.Max(50)),
	)
}

func signedIn(r *web.Request, next web.Next) *web.Response {
	if r.Header.Get("Authorization") == "" {
		return web.Abort(401)
	}

	return next(r)
}

// NewApp returns the library's API.
func NewApp(library *Library) (http.Handler, error) {
	route := routing.New()

	route.Get("/books", func(r *web.Request) *web.Response {
		return web.JSON(library.All())
	})
	route.Get("/books/{id}", func(r *web.Request) *web.Response {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			return web.Abort(404)
		}
		book, ok := library.Find(id)
		if !ok {
			return web.Abort(404)
		}

		return web.JSON(book)
	})
	route.Post("/books", func(r *web.Request) *web.Response {
		form, err := r.Validate[NewBook]()
		if err != nil {
			return web.Fail(err)
		}

		return web.JSON(library.Add(form.Title)).WithStatus(201)
	}).Precognitive()

	route.Prefix("/admin").Middleware(web.MiddlewareFunc(signedIn)).Group(func(route *routing.Router) {
		route.Get("/stats", func(r *web.Request) *web.Response {
			return web.JSON(map[string]int{"books": len(library.All())})
		})
	})

	handler, err := route.Handler()
	if err != nil {
		return nil, err
	}

	return &web.Kernel{Handler: handler}, nil
}
```
