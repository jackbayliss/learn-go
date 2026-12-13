# Project: build a router

You know enough Go to build something real. You're going to write the heart of `Route::get('/users/{user}', ...)`.

Given these routes:

```go
routes := []string{
	"GET /users",
	"GET /users/{user}",
	"POST /users",
}
```

When `GET /users/7` comes in, your code will pick the second route and work out that `user` is `7`.

It only needs slices, maps, strings, `for` and `if`. You've done all five.

## Break it down

One big problem becomes two small ones:

1. **`Match`** compares one pattern with one path. Does `/users/{user}` fit `/users/7`? If so, what's in the gaps?
2. **`Find`** goes through the routes and uses `Match` on each.

The trick for `Match` is to split both on `/` and compare the pieces side by side:

| Piece | Pattern | Path | Verdict |
| --- | --- | --- | --- |
| 0 | `users` | `users` | Same, carry on |
| 1 | `{user}` | `7` | It's a gap, so keep `user` = `7` |

```quiz
The pattern is `/users/{user}` and the path is `/users/7/edit`. Do they match?

- [ ] Yes, and `user` is `7`
- [x] No, they have a different number of pieces
- [ ] Yes, and `user` is `7/edit`
> If the two splits have different lengths, there's no match. Check that first and leave early.
```

## Warm up your fingers

You need to spot a gap and get its name. Finish this so it prints the name inside the braces.

`strings.HasPrefix(part, "{")` says whether `part` starts with `{`. `strings.Trim(part, "{}")` takes both braces off.

```go try
package main

import (
	"fmt"
	"strings"
)

func main() {
	for _, part := range strings.Split("users/{user}/posts/{post}", "/") {
		fmt.Println(part)
	}
}
```

```want
user
post
```

```go answer
package main

import (
	"fmt"
	"strings"
)

func main() {
	for _, part := range strings.Split("users/{user}/posts/{post}", "/") {
		if strings.HasPrefix(part, "{") {
			fmt.Println(strings.Trim(part, "{}"))
		}
	}
}
```

## Your turn

Write both functions. Do `Match` first and get its tests passing, then move on to `Find`.

**`Match(pattern, path)`** gives back the gaps as a map, and whether it matched. With no match, return `nil, false`.

**`Find(routes, request)`** gets a request such as `"GET /users/7"`. It gives back the route that matched and its gaps. With no match, return `"", nil`.

This one is meant to take a while. Get one test green at a time.

```hint
In `Match`: split both with `strings.Split(..., "/")`. If the lengths differ, `return nil, false`. Then make an empty map for the gaps, and loop over the pattern's pieces with `for i, part := range`.
```

```hint
Inside that loop: if `part` starts with `{`, save `params[name] = pathParts[i]`. Otherwise, if `part != pathParts[i]`, it isn't a match. After the loop, everything fitted, so `return params, true`.
```

```hint
In `Find`: cut the request at the space to get its method and path. Loop over the routes and cut each one the same way. If the methods differ, `continue`. Then `if params, ok := Match(pattern, path); ok {` and return.
```

```go starter
package exercise

// Match compares a pattern, such as /users/{user}, with a path, such as
// /users/7. It returns what filled each gap, and whether they match.
func Match(pattern, path string) (map[string]string, bool) {
	return nil, false
}

// Find returns the first of routes that answers request, such as
// "GET /users/7", and what filled its gaps.
func Find(routes []string, request string) (string, map[string]string) {
	return "", nil
}
```

```go test
package exercise

import (
	"maps"
	"testing"
)

func TestMatchPlainPath(t *testing.T) {
	if params, ok := Match("/users", "/users"); !ok || len(params) != 0 {
		t.Errorf("Match(/users, /users) gave %v, %t, but it should match with no gaps", params, ok)
	}
}

func TestMatchDifferentPath(t *testing.T) {
	if _, ok := Match("/users", "/posts"); ok {
		t.Error("Match(/users, /posts) said yes, but they are different")
	}
}

func TestMatchFillsOneGap(t *testing.T) {
	want := map[string]string{"user": "7"}
	if params, ok := Match("/users/{user}", "/users/7"); !ok || !maps.Equal(params, want) {
		t.Errorf("Match(/users/{user}, /users/7) gave %v, %t, but it should give %v, true", params, ok, want)
	}
}

func TestMatchFillsTwoGaps(t *testing.T) {
	want := map[string]string{"user": "7", "post": "42"}
	if params, ok := Match("/users/{user}/posts/{post}", "/users/7/posts/42"); !ok || !maps.Equal(params, want) {
		t.Errorf("Match gave %v, %t, but it should give %v, true", params, ok, want)
	}
}

func TestMatchNeedsTheSameLength(t *testing.T) {
	for _, path := range []string{"/users", "/users/7/edit"} {
		if _, ok := Match("/users/{user}", path); ok {
			t.Errorf("Match(/users/{user}, %s) said yes, but the lengths differ", path)
		}
	}
}

var routes = []string{"GET /users", "GET /users/{user}", "POST /users", "DELETE /users/{user}"}

func TestFindPicksTheRoute(t *testing.T) {
	route, params := Find(routes, "GET /users/7")
	if route != "GET /users/{user}" || params["user"] != "7" {
		t.Errorf("Find(GET /users/7) gave %q, %v, but it should give %q with user 7", route, params, "GET /users/{user}")
	}
}

func TestFindChecksTheMethod(t *testing.T) {
	if route, _ := Find(routes, "POST /users"); route != "POST /users" {
		t.Errorf("Find(POST /users) gave %q, but it should give %q", route, "POST /users")
	}
}

func TestFindNothing(t *testing.T) {
	if route, params := Find(routes, "GET /nope"); route != "" || params != nil {
		t.Errorf("Find(GET /nope) gave %q, %v, but it should give %q, nil", route, params, "")
	}
}
```

```go solution
package exercise

import "strings"

// Match compares a pattern, such as /users/{user}, with a path, such as
// /users/7. It returns what filled each gap, and whether they match.
func Match(pattern, path string) (map[string]string, bool) {
	patternParts := strings.Split(pattern, "/")
	pathParts := strings.Split(path, "/")
	if len(patternParts) != len(pathParts) {
		return nil, false
	}

	params := map[string]string{}
	for i, part := range patternParts {
		if strings.HasPrefix(part, "{") {
			params[strings.Trim(part, "{}")] = pathParts[i]
		} else if part != pathParts[i] {
			return nil, false
		}
	}

	return params, true
}

// Find returns the first of routes that answers request, such as
// "GET /users/7", and what filled its gaps.
func Find(routes []string, request string) (string, map[string]string) {
	method, path, _ := strings.Cut(request, " ")

	for _, route := range routes {
		routeMethod, pattern, _ := strings.Cut(route, " ")
		if routeMethod != method {
			continue
		}
		if params, ok := Match(pattern, path); ok {
			return route, params
		}
	}

	return "", nil
}
```
