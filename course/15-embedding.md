# Embedding

Go has no `extends`. Instead you put one struct **inside** another, and its fields and methods come along.

```php
class User
{
    public string $name;
    public function greet(): string { /* ... */ }
}

class Admin extends User
{
    public int $level;
}
```

```go
type User struct {
	Name string
}

func (u User) Greet() string { /* ... */ }

type Admin struct {
	User
	Level int
}
```

Look at the `User` line inside `Admin`. It has a type but **no name**. That's what makes it embedding.

## What you get

```go run
package main

import "fmt"

type User struct {
	Name string
}

func (u User) Greet() string {
	return "Hi, " + u.Name
}

type Admin struct {
	User
	Level int
}

func main() {
	admin := Admin{User: User{Name: "Gizmo"}, Level: 3}

	fmt.Println(admin.Name)
	fmt.Println(admin.Greet())
	fmt.Println(admin.User.Name)
}
```

`admin.Name` is a shortcut for `admin.User.Name`. Both work.

When you build one you have to spell it out, though: `Admin{User: User{Name: "Gizmo"}}`.

```quiz
Which of these embeds `Timestamps` in `Post`?

- [ ] `Timestamps Timestamps`
- [x] `Timestamps` on a line by itself
- [ ] `extends Timestamps`
> With a name it's an ordinary field, and you'd write `post.Timestamps.CreatedAt`. Without one, `post.CreatedAt` works.
```

## It isn't inheritance

An `Admin` **has** a `User`. It isn't a kind of `User`:

```go run
package main

import "fmt"

type User struct{ Name string }

type Admin struct{ User }

func welcome(u User) { fmt.Println("Welcome", u.Name) }

func main() {
	admin := Admin{User{Name: "Gizmo"}}
	welcome(admin.User)
}
```

Change that to `welcome(admin)` and Go refuses. In PHP it would be fine. If you think of a trait rather than a parent class, you'll be closer.

## Replacing a method

Give the outer type a method with the same name, and yours wins. The inner one is still there, like `parent::`.

Make the admin's greeting end with `(admin)`. Call the user's greeting rather than writing it out again.

```go try
package main

import "fmt"

type User struct {
	Name string
}

func (u User) Greet() string {
	return "Hi, " + u.Name
}

type Admin struct {
	User
}

func main() {
	admin := Admin{User{Name: "Gizmo"}}
	fmt.Println(admin.Greet())
}
```

```want
Hi, Gizmo (admin)
```

```go answer
package main

import "fmt"

type User struct {
	Name string
}

func (u User) Greet() string {
	return "Hi, " + u.Name
}

type Admin struct {
	User
}

func (a Admin) Greet() string {
	return a.User.Greet() + " (admin)"
}

func main() {
	admin := Admin{User{Name: "Gizmo"}}
	fmt.Println(admin.Greet())
}
```

## Spot it in go-framework

Two of the most important types there work this way.

```go
type Request struct {
	*http.Request

	state *state
}
```

Laravel's request embeds Go's own. That's why `r.Header`, `r.URL` and `r.Method` all work on it: they belong to the `http.Request` inside.

```go
type Route struct {
	scope
	methods []string
	uri     string
}
```

And every `Route` embeds a `scope`, which holds the settings from its group.

```quiz
`Route` embeds `scope`, and `scope` has a field called `precognitive`. What does `route.precognitive = true` change?

- [ ] A field you can't see, declared somewhere else on `Route`
- [x] The `precognitive` field of the `scope` inside the route
- [ ] Nothing, because `scope` is private
> It's short for `route.scope.precognitive`. It looks like a field that was never declared, until you spot the embedded `scope`.
```

## Your turn

Give two types the same timestamps, without writing them twice.

1. `Timestamps` has `Created` and `Updated`, both ints. They're years, to keep it simple.
2. It has a method `Touch(year int)` that sets `Updated`. If `Created` is still 0, it sets that too.
3. `Post` embeds `Timestamps` and has a `Title`.
4. `Comment` embeds `Timestamps` and has a `Body`.

```hint
`Touch` changes the struct, so it needs a pointer receiver: `func (t *Timestamps) Touch(year int)`.
```

```hint
In `Post`, put `Timestamps` on its own line with no name, then `Title string`.
```

```go starter
package exercise

// Timestamps records when something was made and last changed.

// Touch marks it as changed in year, and made then if it's new.

// Post is a blog post.

// Comment is a reply to a post.
```

```go test
package exercise

import "testing"

func TestTouchingANewPost(t *testing.T) {
	post := Post{Title: "Hello"}
	post.Touch(2026)
	if post.Created != 2026 || post.Updated != 2026 {
		t.Errorf("after Touch(2026) a new post has Created %d and Updated %d, but both should be 2026", post.Created, post.Updated)
	}
}

func TestTouchingItAgainKeepsCreated(t *testing.T) {
	post := Post{Title: "Hello"}
	post.Touch(2024)
	post.Touch(2026)
	if post.Created != 2024 || post.Updated != 2026 {
		t.Errorf("after Touch(2024) and Touch(2026) it has Created %d and Updated %d, but it should have 2024 and 2026", post.Created, post.Updated)
	}
}

func TestCommentsHaveThemToo(t *testing.T) {
	comment := Comment{Body: "Nice", Timestamps: Timestamps{Created: 2020}}
	comment.Touch(2026)
	if comment.Created != 2020 || comment.Updated != 2026 {
		t.Errorf("the comment has Created %d and Updated %d, but it should have 2020 and 2026", comment.Created, comment.Updated)
	}
}
```

```go solution
package exercise

// Timestamps records when something was made and last changed.
type Timestamps struct {
	Created int
	Updated int
}

// Touch marks it as changed in year, and made then if it's new.
func (t *Timestamps) Touch(year int) {
	if t.Created == 0 {
		t.Created = year
	}
	t.Updated = year
}

// Post is a blog post.
type Post struct {
	Timestamps
	Title string
}

// Comment is a reply to a post.
type Comment struct {
	Timestamps
	Body string
}
```
