# Project: build a router

You're going to write the heart of `Route::get('/users/{user}', ...)`.

Given these routes:

```go
routes := []string{
	"GET /users",
	"GET /users/{user}",
	"POST /users",
}
```

When `GET /users/7` comes in, your code will pick the second route and work out that `user` is `7`.

This is a big step up from the last few lessons, so there's a short warm-up for each piece before you put them together.

## What goes in, what comes out

The first function you'll write is `Match`. It takes two pieces of text:

- **`pattern`** is the route as you'd write it in your routes file, such as `/users/{user}`. The part in braces is a gap that anything can fill.
- **`path`** is what the visitor asked for, such as `/users/7`.

`pattern` isn't a special Go word. It's only a name, like `$pattern`, and both of these are ordinary strings:

```php
function matchRoute(
    string $pattern,
    string $path,
): array
```

```go
func Match(
	pattern string,
	path string,
) (map[string]string, bool)
```

You'd normally write the Go one on a single line. Tap the pieces:

```tap
func Match(pattern string, path string) (map[string]string, bool)
---
pattern string => The route, such as `/users/{user}`. It's text.
path string => What the visitor asked for, such as `/users/7`. It's text too.
map[string]string => The first thing that comes out: each gap's name, and what filled it.
bool => The second thing that comes out: did they match?
---
Which one holds `/users/{user}`? => pattern string
Which one holds `/users/7`? => path string
Which one says whether they matched? => bool
```

You don't type the pattern or the path in anywhere. The tests call your function with them, and check what it gives back:

| The test calls | You give back |
| --- | --- |
| `Match("/users", "/users")` | An empty map, and `true` |
| `Match("/users/{user}", "/users/7")` | A map where `user` is `7`, and `true` |
| `Match("/users/{user}", "/posts/7")` | `nil` and `false` |

## The plan

The trick is to split both on `/` and compare the pieces side by side:

| Piece | Pattern | Path | Verdict |
| --- | --- | --- | --- |
| 0 | nothing | nothing | Same, carry on |
| 1 | `users` | `users` | Same, carry on |
| 2 | `{user}` | `7` | It's a gap, so keep `user` = `7` |

Piece 0 is empty because both start with a `/`, and there's nothing before it.

```quiz
The pattern is `/users/{user}` and the path is `/users/7/edit`. Do they match?

- [ ] Yes, and `user` is `7`
- [x] No, they have a different number of pieces
- [ ] Yes, and `user` is `7/edit`
> If the two splits have different lengths, there's no match. Check that first and leave early.
```

## Warm-up 1: split a path

`strings.Split` cuts text up wherever it finds the second thing you give it, and gives back a slice. You can loop over that like any other slice.

`%q` puts quotes around each piece, so you can see an empty one.

```go guess
package main

import (
	"fmt"
	"strings"
)

func main() {
	pieces := strings.Split("/users/7", "/")

	fmt.Println(len(pieces))
	for i, piece := range pieces {
		fmt.Printf("%d %q\n", i, piece)
	}
}
```

```want
3
0 ""
1 "users"
2 "7"
```

There's the empty piece 0. You don't need to do anything about it. The pattern has one too, so they're the same.

## Warm-up 2: spot a gap

Two you met in the last lesson:

- `strings.HasPrefix(part, "{")` says whether `part` starts with `{`.
- `strings.Trim(part, "{}")` takes the braces off both ends, so `{user}` becomes `user`.

This prints every piece. Make it print only the gaps, without their braces.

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

## Warm-up 3: two lists at once

`range` goes through one list. To read a second list at the same time, use the position, `i`:

```go run
package main

import "fmt"

func main() {
	countries := []string{"France", "Japan"}
	capitals := []string{"Paris", "Tokyo"}

	for i, country := range countries {
		fmt.Println(country, "-", capitals[i])
	}
}
```

On the first turn `i` is 0, so `capitals[i]` is the first capital. On the second turn it's 1.

This only works when the lists are the same length. If `capitals` were shorter, `capitals[i]` would panic.

Now you. Print only the questions this person got wrong, by comparing each right answer with the one they gave.

```go try
package main

import "fmt"

func main() {
	right := []string{"a", "c", "b", "d"}
	given := []string{"a", "b", "b", "a"}

	for i, answer := range right {
		fmt.Println("Question", i, "should be", answer, "and they put", given[i])
	}
}
```

```want
Question 1 should be c and they put b
Question 3 should be d and they put a
```

```go answer
package main

import "fmt"

func main() {
	right := []string{"a", "c", "b", "d"}
	given := []string{"a", "b", "b", "a"}

	for i, answer := range right {
		if answer != given[i] {
			fmt.Println("Question", i, "should be", answer, "and they put", given[i])
		}
	}
}
```

## Warm-up 4: fill a map in a loop

Make an empty map before the loop, then add to it on each turn. `ages["Ann"] = 31` adds one thing to a map.

Fill `scores`, so that each name has its points. You don't need to print inside the loop any more.

```go try
package main

import "fmt"

func main() {
	names := []string{"Ann", "Bob"}
	points := []int{9, 4}

	scores := map[string]int{}
	for i, name := range names {
		fmt.Println(name, points[i])
	}

	fmt.Println(scores)
}
```

```want
map[Ann:9 Bob:4]
```

```go answer
package main

import "fmt"

func main() {
	names := []string{"Ann", "Bob"}
	points := []int{9, 4}

	scores := map[string]int{}
	for i, name := range names {
		scores[name] = points[i]
	}

	fmt.Println(scores)
}
```

`Match` does the same with the gaps. The name comes from the pattern, and the value comes from the path.

## Warm-up 5: say no early, say yes at the end

`same` should say whether two lists hold the same things. There are three moves:

1. If the lengths differ, the answer is no. Return straight away.
2. Loop over them. As soon as two things differ, the answer is no. Return straight away.
3. If the loop finishes, nothing was different. The answer is yes.

```go try
package main

import "fmt"

func same(a []string, b []string) bool {
	return true
}

func main() {
	fmt.Println(same([]string{"x", "y"}, []string{"x", "y"}))
	fmt.Println(same([]string{"x", "y"}, []string{"x", "z"}))
	fmt.Println(same([]string{"x", "y"}, []string{"x"}))
}
```

```want
true
false
false
```

```go answer
package main

import "fmt"

func same(a []string, b []string) bool {
	if len(a) != len(b) {
		return false
	}

	for i, item := range a {
		if item != b[i] {
			return false
		}
	}

	return true
}

func main() {
	fmt.Println(same([]string{"x", "y"}, []string{"x", "y"}))
	fmt.Println(same([]string{"x", "y"}, []string{"x", "z"}))
	fmt.Println(same([]string{"x", "y"}, []string{"x"}))
}
```

```quiz
Why does `return true` go after the loop, and not inside it?

- [ ] Go doesn't allow `return` inside a loop
- [x] Inside, it would say yes before checking the rest
- [ ] It makes no difference
> `return` ends the whole function. One matching piece doesn't mean they all match, so you can only say yes once you've seen every one.
```

That's nearly all of `Match`. The only thing missing is what to do with a gap.

## Warm-up 6: cut inside a loop

This one is for the second function, `Find`. It has to split `"GET /users"` into its method and its path, and skip routes with the wrong method.

You've met both parts: `strings.Cut` splits text in two, and `continue` skips to the next turn. Print only the paths of the `GET` routes.

```go try
package main

import (
	"fmt"
	"strings"
)

func main() {
	routes := []string{"GET /users", "POST /users", "GET /posts"}

	for _, route := range routes {
		method, path, _ := strings.Cut(route, " ")
		fmt.Println(method, path)
	}
}
```

```want
/users
/posts
```

```go answer
package main

import (
	"fmt"
	"strings"
)

func main() {
	routes := []string{"GET /users", "POST /users", "GET /posts"}

	for _, route := range routes {
		method, path, _ := strings.Cut(route, " ")
		if method != "GET" {
			continue
		}
		fmt.Println(path)
	}
}
```

## Your turn

Now put the pieces together. The steps are in the editor as comments, so write the code under each one.

**`Match(pattern, path)`** compares one pattern with one path. It gives back the gaps as a map, and whether it matched. With no match, return `nil, false`.

**`Find(routes, request)`** gets every route, and a request such as `"GET /users/7"`. It uses `Match` on each route, then gives back the one that matched and its gaps. With no match, return `"", nil`.

Do `Match` first and get its tests passing, then move on to `Find`. This one is meant to take a while, so get one test green at a time.

You'll need `import "strings"` under the `package` line.

```hint
`Match` is `same` from warm-up 5, with the splitting from warm-up 1 in front. Start with `patternParts := strings.Split(pattern, "/")` and `pathParts := strings.Split(path, "/")`, then compare their lengths.
```

```hint
Make the map with `params := map[string]string{}`, then loop with `for i, part := range patternParts {`. If `part` starts with `{`, it's a gap: save it with `params[strings.Trim(part, "{}")] = pathParts[i]`, then `continue`. After that `if`, anything left has to be the same, so `if part != pathParts[i]` it isn't a match.
```

```hint
In `Find`, cut the request first: `method, path, _ := strings.Cut(request, " ")`. Then loop over the routes and cut each one, as in warm-up 6. Give those different names, such as `routeMethod` and `pattern`. If the methods differ, `continue`.
```

```hint
The last piece of `Find` is the `if` with a semicolon: `if params, ok := Match(pattern, path); ok {` and then `return route, params`. After the loop, nothing matched.
```

```go starter
package exercise

// Match compares a pattern, such as /users/{user}, with a path, such as
// /users/7. It returns what filled each gap, and whether they match.
func Match(pattern string, path string) (map[string]string, bool) {
	// 1. Split the pattern and the path on "/".

	// 2. If they have a different number of pieces, return nil, false.

	// 3. Make an empty map for the gaps.

	// 4. Loop over the pattern's pieces:
	//    - if the piece is a gap, save its name and the path's piece
	//    - if it isn't a gap and the two pieces differ, return nil, false

	// 5. Everything matched, so return the map and true instead of this.
	return nil, false
}

// Find returns the first of routes that answers request, such as
// "GET /users/7", and what filled its gaps.
func Find(routes []string, request string) (string, map[string]string) {
	// 1. Cut the request into its method and path.

	// 2. Loop over the routes:
	//    - cut the route into its method and pattern
	//    - if the methods differ, skip it
	//    - if Match says yes, return the route and its gaps

	// 3. Nothing matched.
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
func Match(pattern string, path string) (map[string]string, bool) {
	patternParts := strings.Split(pattern, "/")
	pathParts := strings.Split(path, "/")
	if len(patternParts) != len(pathParts) {
		return nil, false
	}

	params := map[string]string{}
	for i, part := range patternParts {
		if strings.HasPrefix(part, "{") {
			params[strings.Trim(part, "{}")] = pathParts[i]
			continue
		}
		if part != pathParts[i] {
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
