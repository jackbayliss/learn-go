# Project: one name, two methods

Open `routing/router.go` in go-framework and you'll find `Precognitive` declared twice. In PHP that would be an error.

It's one of the first things that puzzles people about the framework. You're going to write them both.

```go
// for one route
route.Post("/posts").Precognitive()

// for every route in a group
route.Prefix("/admin").Precognitive().Group(func(route *Router) {
	route.Post("/users")
	route.Post("/teams")
})
```

## The four types

Nothing here is new. Read it slowly and check that you could explain each line:

```go
// scope is what a router adds to the routes registered through it.
type scope struct {
	prefix       string
	precognitive bool
}

// table is the routes that every router shares.
type table struct {
	routes []*Route
}

type Router struct {
	table *table
	scope scope
}

type Route struct {
	scope
	path string
}
```

```quiz
`Router` holds `table *table`, with a star. Why?

- [x] So every copy of the router adds to the same list of routes
- [ ] Because private types must be pointers
- [ ] So that the table can be nil
> When a router gets copied, the pointer inside it still points at the same table. One list, shared.
```

```quiz
`Router` holds `scope scope`, with no star. So what happens to the scope when you copy a router?

- [ ] Both routers share one scope
- [x] The new router gets its own scope, and changing it leaves the old one alone
- [ ] The scope is lost
> That's the whole design. Share the routes, but copy the settings.
```

## Why groups make a copy

Imagine `Prefix` changed the router it was called on. Watch the last path:

```go guess
package main

import "fmt"

type Router struct {
	prefix string
}

func (rt *Router) Prefix(prefix string) *Router {
	rt.prefix += prefix

	return rt
}

func main() {
	route := &Router{}

	admin := route.Prefix("/admin")
	fmt.Println(admin.prefix + "/users")
	fmt.Println(route.prefix + "/about")
}
```

```want
/admin/users
/admin/about
```

The about page ended up inside `/admin`. The group **leaked**.

Fix it so `Prefix` makes a new router and leaves the old one as it was.

```go try
package main

import "fmt"

type Router struct {
	prefix string
}

func (rt *Router) Prefix(prefix string) *Router {
	rt.prefix += prefix

	return rt
}

func main() {
	route := &Router{}

	admin := route.Prefix("/admin")
	fmt.Println(admin.prefix + "/users")
	fmt.Println(route.prefix + "/about")
}
```

```want
/admin/users
/about
```

```go answer
package main

import "fmt"

type Router struct {
	prefix string
}

func (rt *Router) Prefix(prefix string) *Router {
	return &Router{prefix: rt.prefix + prefix}
}

func main() {
	route := &Router{}

	admin := route.Prefix("/admin")
	fmt.Println(admin.prefix + "/users")
	fmt.Println(route.prefix + "/about")
}
```

Here it is with the shared table added. Watch which parts are shared and which are copied:

```go trace
package main

import "fmt"

type Table struct {
	routes []string
}

type Router struct {
	table  *Table
	prefix string
}

func (rt *Router) Prefix(prefix string) *Router {
	return &Router{table: rt.table, prefix: rt.prefix + prefix}
}

func (rt *Router) Post(path string) {
	rt.table.routes = append(rt.table.routes, rt.prefix+path)
}

func main() {
	route := &Router{table: &Table{}}
	admin := route.Prefix("/admin")
	admin.Post("/users")
	route.Post("/about")
	fmt.Println(route.table.routes)
}
```

```steps
route := &Router => One router and one table. The router points at the table.
route table = → shared table
route prefix = ""
shared table = []

return &Router => `Prefix` makes a **second** router. It copies the arrow, so both point at the same table. The prefix is the new router's own.
route table = → shared table
route prefix = ""
admin table = → shared table
admin prefix = "/admin"
shared table = []

admin.Post => `admin` follows its arrow and adds a route, with its own prefix in front.
route table = → shared table
route prefix = ""
admin table = → shared table
admin prefix = "/admin"
shared table = [/admin/users]

route.Post => `route` adds to the same table. Its prefix is still empty, so nothing leaked.
route table = → shared table
route prefix = ""
admin table = → shared table
admin prefix = "/admin"
shared table = [/admin/users /about]

fmt.Println => One list, holding both.
route table = → shared table
route prefix = ""
admin table = → shared table
admin prefix = "/admin"
shared table = [/admin/users /about]
prints [/admin/users /about]
```

go-framework does the same thing in a helper called `derive`:

```go
func (rt *Router) derive() *Router {
	return &Router{table: rt.table, scope: rt.scope}
}
```

A new router, the same table, and a copy of the scope.

## Your turn

`New`, `derive`, `Prefix` and `Group` are written for you. Write the other three:

1. **`(rt *Router) Post(path string) *Route`** makes a route with a copy of the router's scope, adds it to the shared table, and returns it. Its path is the router's prefix and then `path`.
2. **`(route *Route) Precognitive() *Route`** turns it on for this one route.
3. **`(rt *Router) Precognitive() *Router`** returns a new router with it turned on.

Use `Prefix` as your guide for the third.

```hint
In `Post`, build it with `route := &Route{scope: rt.scope, path: rt.scope.prefix + path}`. Then append it to `rt.table.routes`, and return it.
```

```hint
The route's version is two lines: `route.precognitive = true` and `return route`.
```

```hint
The router's version has the same shape as `Prefix`: derive, change the copy's scope, and return the copy.
```

```go starter
package exercise

// scope is what a router adds to the routes registered through it.
type scope struct {
	prefix       string
	precognitive bool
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
	path string
}

// New returns an empty router.
func New() *Router {
	return &Router{table: &table{}}
}

// derive returns a new router with the same table and a copy of the scope.
func (rt *Router) derive() *Router {
	return &Router{table: rt.table, scope: rt.scope}
}

// Prefix returns a router that puts prefix before each path.
func (rt *Router) Prefix(prefix string) *Router {
	scoped := rt.derive()
	scoped.scope.prefix += prefix

	return scoped
}

// Group calls register with the router, so you can register routes inside it.
func (rt *Router) Group(register func(route *Router)) {
	register(rt)
}

// Post registers a route.

// Precognitive turns on live validation for this route.

// Precognitive returns a router that turns it on for every route.
```

```go test
package exercise

import "testing"

func TestPostAddsTheRoute(t *testing.T) {
	router := New()
	route := router.Post("/posts")
	if route == nil || route.path != "/posts" {
		t.Fatalf("Post(/posts) gave %+v, but it should give a route with that path", route)
	}
	if len(router.table.routes) != 1 || router.table.routes[0] != route {
		t.Errorf("the table has %d routes, but it should hold the one Post returned", len(router.table.routes))
	}
}

func TestPrecognitiveOnOneRoute(t *testing.T) {
	router := New()
	posts := router.Post("/posts").Precognitive()
	users := router.Post("/users")
	if !posts.precognitive {
		t.Error("/posts called Precognitive(), but it isn't on")
	}
	if users.precognitive {
		t.Error("/users never asked for Precognitive(), but it's on")
	}
}

func TestPrecognitiveOnAGroup(t *testing.T) {
	router := New()
	router.Prefix("/admin").Precognitive().Group(func(route *Router) {
		route.Post("/users")
		route.Post("/teams")
	})

	if len(router.table.routes) != 2 {
		t.Fatalf("the table has %d routes, but the group registered 2. Do the routers share a table?", len(router.table.routes))
	}
	for i, path := range []string{"/admin/users", "/admin/teams"} {
		if route := router.table.routes[i]; route.path != path || !route.precognitive {
			t.Errorf("route %d is %q with precognitive %t, but it should be %q with true", i+1, route.path, route.precognitive, path)
		}
	}
}

func TestGroupsDoNotLeak(t *testing.T) {
	router := New()
	router.Precognitive().Post("/inside")
	if outside := router.Post("/outside"); outside.precognitive {
		t.Error("/outside isn't in the group, but it's precognitive. Did you change the router instead of a copy?")
	}
}
```

```go solution
package exercise

// scope is what a router adds to the routes registered through it.
type scope struct {
	prefix       string
	precognitive bool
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
	path string
}

// New returns an empty router.
func New() *Router {
	return &Router{table: &table{}}
}

// derive returns a new router with the same table and a copy of the scope.
func (rt *Router) derive() *Router {
	return &Router{table: rt.table, scope: rt.scope}
}

// Prefix returns a router that puts prefix before each path.
func (rt *Router) Prefix(prefix string) *Router {
	scoped := rt.derive()
	scoped.scope.prefix += prefix

	return scoped
}

// Group calls register with the router, so you can register routes inside it.
func (rt *Router) Group(register func(route *Router)) {
	register(rt)
}

// Post registers a route.
func (rt *Router) Post(path string) *Route {
	route := &Route{scope: rt.scope, path: rt.scope.prefix + path}
	rt.table.routes = append(rt.table.routes, route)

	return route
}

// Precognitive turns on live validation for this route.
func (route *Route) Precognitive() *Route {
	route.precognitive = true

	return route
}

// Precognitive returns a router that turns it on for every route.
func (rt *Router) Precognitive() *Router {
	scoped := rt.derive()
	scoped.scope.precognitive = true

	return scoped
}
```
