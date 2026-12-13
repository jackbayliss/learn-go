# A web server

Go has a real web server built in. There's no nginx, no PHP-FPM and no framework here. This is a whole website:

```go
package main

import (
	"fmt"
	"net/http"
)

func main() {
	http.HandleFunc("GET /hello/{name}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Hello,", r.PathValue("name"))
	})

	http.ListenAndServe(":8000", nil)
}
```

Your browser can't open a port, so these lessons send pretend requests instead. They go through exactly the same code.

## The handler

```tap
func show(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Hello,", r.PathValue("name"))
}
---
w http.ResponseWriter => Where you write the answer. It's an `io.Writer`, so `Fprintln` works on it.
r *http.Request => What they asked for: the method, path, headers and body.
fmt.Fprintln(w, => Writes to the response instead of the screen.
r.PathValue("name") => What filled the `{name}` gap in the route.
---
Where does the answer go? => w http.ResponseWriter
Which part is Laravel's `$request->route('name')`? => r.PathValue("name")
```

A handler returns nothing. You write to `w` as you go, which is the main thing go-framework changes: there, you return a `*Response`.

Run this one. `httptest` makes the pretend request, and records what came back:

```go run
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

func show(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Hello,", r.PathValue("name"))
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /hello/{name}", show)

	for _, path := range []string{"/hello/Gizmo", "/nope"} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		fmt.Println(w.Code, w.Body)
	}
}
```

`mux` is short for multiplexer, which is a grand word for a router. It's the one go-framework uses underneath, and you built a small one in Part 1.

```quiz
Your handler ends without writing anything to `w`. What does the browser get?

- [ ] An error
- [x] An empty page with status 200
- [ ] Nothing, so it waits forever
> 200 is the starting point. That's why forgetting a `return` after an error is a classic mistake: the rest of the handler still runs.
```

## Status, headers, body

They have to go out **in that order**: headers, then the status, then the body. Once you write any of the body, the rest has already been sent.

```go guess
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

func main() {
	w := httptest.NewRecorder()

	fmt.Fprint(w, "Made it")
	w.WriteHeader(http.StatusCreated)

	fmt.Println(w.Code)
}
```

```want
200
```

Writing the body sent a 200, and the 201 came too late. Swap the two lines and run it again.

Put a good one together. Headers first:

```go order
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

func main() {
	w := httptest.NewRecorder()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	fmt.Fprint(w, `{"id": 1}`)
	fmt.Println(w.Result().Header.Get("Content-Type"))
	fmt.Println(w.Code, w.Body)
}
```

```want
application/json
201 {"id": 1}
```

## Statuses have names

`http.StatusCreated` is only a name for the number 201. You can write `201` if you prefer, but the names are easier to read. These are the ones you'll use:

| Name | Number | When |
| --- | --- | --- |
| `http.StatusOK` | 200 | It worked |
| `http.StatusCreated` | 201 | You made something |
| `http.StatusNoContent` | 204 | It worked, and there's nothing to say |
| `http.StatusBadRequest` | 400 | They sent something you can't read |
| `http.StatusUnauthorized` | 401 | They need to sign in |
| `http.StatusNotFound` | 404 | There's no such thing |
| `http.StatusMethodNotAllowed` | 405 | Right path, wrong method |
| `http.StatusUnprocessableEntity` | 422 | You can read it, but it breaks your rules |
| `http.StatusInternalServerError` | 500 | Your code went wrong |

## JSON in and out

You could use `Marshal`, but for the web there's a shortcut. An encoder writes straight to the response, and a decoder reads straight from the request:

```go
json.NewEncoder(w).Encode(task)

err := json.NewDecoder(r.Body).Decode(&task)
```

Most projects wrap the first in a little helper, so every answer looks the same:

```go
func respond(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
```

You're going to want that one.

## Forgetting to stop

This handler answers twice. Add the missing word.

```go try
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

func show(w http.ResponseWriter, r *http.Request) {
	if r.PathValue("id") != "7" {
		http.Error(w, "No such user", http.StatusNotFound)
	}

	fmt.Fprintln(w, "Secret page for user 7")
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /users/{id}", show)

	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest("GET", "/users/8", nil))
	fmt.Print(w.Code, " ", w.Body)
}
```

```want
404 No such user
```

```go answer
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

func show(w http.ResponseWriter, r *http.Request) {
	if r.PathValue("id") != "7" {
		http.Error(w, "No such user", http.StatusNotFound)
		return
	}

	fmt.Fprintln(w, "Secret page for user 7")
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /users/{id}", show)

	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest("GET", "/users/8", nil))
	fmt.Print(w.Code, " ", w.Body)
}
```

`http.Error` writes a message and a status, but it can't end **your** function. In go-framework this mistake can't happen, because you `return web.Fail(err)`.

```quiz
`http.Handler` is an interface with one method: `ServeHTTP(w ResponseWriter, r *Request)`. A `mux` has that method. So what is a `mux`?

- [x] A handler too, so it can go anywhere a handler can
- [ ] A kind of server
- [ ] Something special that Go treats differently
> It's the interface rule again. A router is a handler that picks another handler. go-framework's whole `App` is one as well.
```

## Your turn

Write `NewServer() http.Handler`, with three routes:

1. `GET /up` answers `OK`.
2. `GET /double/{number}` answers with JSON, such as `{"result":42}` for 21. If it isn't a whole number, answer 400 with `{"error":"not a number"}`.
3. `POST /greet` reads JSON like `{"name":"Gizmo"}` and answers 201 with `{"message":"Hello, Gizmo"}`. For bad JSON or an empty name, answer 422 with `{"error":"name is required"}`.

The JSON answers need the header `Content-Type: application/json`.

```hint
Make a `mux`, add three `mux.HandleFunc` calls, and return it. Copy the `respond` helper from above.
```

```hint
`map[string]int{"result": n * 2}` and `map[string]string{"error": "not a number"}` both turn into the right JSON, so you don't need a struct for the answers.
```

```hint
For the POST, declare `var form struct{ Name string }`. JSON names match even when the capitals differ, so this one doesn't need a tag.
```

```go starter
package exercise

import "net/http"

// NewServer returns the app, ready to answer requests.
func NewServer() http.Handler {
	return http.NewServeMux()
}
```

```go test
package exercise

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func check(t *testing.T, method, path, body string, status int, want string) {
	t.Helper()

	w := httptest.NewRecorder()
	NewServer().ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
	if got := strings.TrimSpace(w.Body.String()); w.Code != status || got != want {
		t.Errorf("%s %s %s gave\n%d %s\nbut it should give\n%d %s", method, path, body, w.Code, got, status, want)
	}
	if strings.HasPrefix(want, "{") && w.Result().Header.Get("Content-Type") != "application/json" {
		t.Errorf("%s %s has the Content-Type %q, but it should be application/json", method, path, w.Result().Header.Get("Content-Type"))
	}
}

func TestUp(t *testing.T) {
	check(t, "GET", "/up", "", 200, "OK")
}

func TestDouble(t *testing.T) {
	check(t, "GET", "/double/21", "", 200, `{"result":42}`)
	check(t, "GET", "/double/-4", "", 200, `{"result":-8}`)
}

func TestDoubleOfAWord(t *testing.T) {
	check(t, "GET", "/double/lots", "", 400, `{"error":"not a number"}`)
}

func TestGreet(t *testing.T) {
	check(t, "POST", "/greet", `{"name":"Gizmo"}`, 201, `{"message":"Hello, Gizmo"}`)
}

func TestGreetNobody(t *testing.T) {
	check(t, "POST", "/greet", `{"name":""}`, 422, `{"error":"name is required"}`)
	check(t, "POST", "/greet", `not json`, 422, `{"error":"name is required"}`)
}
```

```go solution
package exercise

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)

// NewServer returns the app, ready to answer requests.
func NewServer() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /up", up)
	mux.HandleFunc("GET /double/{number}", double)
	mux.HandleFunc("POST /greet", greet)

	return mux
}

func up(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "OK")
}

func double(w http.ResponseWriter, r *http.Request) {
	number, err := strconv.Atoi(r.PathValue("number"))
	if err != nil {
		respond(w, http.StatusBadRequest, map[string]string{"error": "not a number"})
		return
	}

	respond(w, http.StatusOK, map[string]int{"result": number * 2})
}

func greet(w http.ResponseWriter, r *http.Request) {
	var form struct{ Name string }
	if err := json.NewDecoder(r.Body).Decode(&form); err != nil || form.Name == "" {
		respond(w, http.StatusUnprocessableEntity, map[string]string{"error": "name is required"})
		return
	}

	respond(w, http.StatusCreated, map[string]string{"message": "Hello, " + form.Name})
}

func respond(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
```
