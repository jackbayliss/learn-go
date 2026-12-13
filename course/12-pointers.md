# Pointers

This is the one people fear. It comes down to a single question: **am I giving you a copy, or the real thing?**

Here's a function that renames a user.

```go guess
package main

import "fmt"

type User struct {
	Name string
}

func rename(u User) {
	u.Name = "Changed"
}

func main() {
	user := User{Name: "Gizmo"}
	rename(user)
	fmt.Println(user.Name)
}
```

```want
Gizmo
```

It still says Gizmo. In PHP, it would have changed. Step through it to see why:

```go trace
package main

import "fmt"

type User struct {
	Name string
}

func rename(u User) {
	u.Name = "Changed"
}

func main() {
	user := User{Name: "Gizmo"}
	rename(user)
	fmt.Println(user.Name)
}
```

```steps
user := User{ => `main` makes a user.
main user = {Name: Gizmo}

rename(user) => `main` calls `rename` and hands over `user`.
main user = {Name: Gizmo}

func rename => Go has **copied** it. There are two users now: `user` and `u`.
main user = {Name: Gizmo}
rename u = {Name: Gizmo}

u.Name = "Changed" => This changes `u`, and only `u`.
main user = {Name: Gizmo}
rename u = {Name: Changed}

fmt.Println => `rename` has finished, so `u` is gone. `user` was never touched.
main user = {Name: Gizmo}
prints Gizmo
```

PHP passes objects so that both sides share one. **Go copies.** `rename` got its own copy, changed that, and threw it away.

## Sharing the real thing

To share, you send the address instead:

```go run
package main

import "fmt"

type User struct {
	Name string
}

func rename(u *User) {
	u.Name = "Changed"
}

func main() {
	user := User{Name: "Gizmo"}
	rename(&user)
	fmt.Println(user.Name)
}
```

Two small marks changed:

| Mark | Where | Meaning |
| --- | --- | --- |
| `&user` | When you call it | "the address of user" |
| `*User` | In the type | "an address where a User lives" |

```go trace
package main

import "fmt"

type User struct {
	Name string
}

func rename(u *User) {
	u.Name = "Changed"
}

func main() {
	user := User{Name: "Gizmo"}
	rename(&user)
	fmt.Println(user.Name)
}
```

```steps
user := User{ => The same start: `main` makes a user.
main user = {Name: Gizmo}

rename(&user) => The `&` means it hands over where `user` lives, not a copy of it.
main user = {Name: Gizmo}

func rename => There's still only **one** user. `u` is an arrow pointing at it.
main user = {Name: Gizmo}
rename u = → main user

u.Name = "Changed" => Go follows the arrow and changes what's there.
main user = {Name: Changed}
rename u = → main user

fmt.Println => `u` is gone, but the change it made is still here.
main user = {Name: Changed}
prints Changed
```

Think of a document. Passing `user` is handing over a photocopy. Passing `&user` is sharing the link, so edits show up for everyone.

```quiz
`func save(p *Post)` needs calling with `post`, which is a `Post`. How?

- [ ] `save(post)`
- [ ] `save(*post)`
- [x] `save(&post)`
> `&` makes an address from a value. The function asked for an address with `*Post`.
```

## It works for plain values too

With a struct, `u.Name` just works through the pointer. With a number there's no field to reach for, so `*` gets you to the value itself:

```go run
package main

import "fmt"

func double(n *int) {
	*n = *n * 2
}

func main() {
	score := 21
	double(&score)
	fmt.Println(score)
}
```

So `*` has two jobs. In a **type**, `*int` means "pointer to an int". In front of a **variable**, `*n` means "the value it points at".

## Setting two things at once

Go can fill several variables on one line. It works out the whole right side first, so this swaps them:

```go run
package main

import "fmt"

func main() {
	first, second := "Ann", "Bob"
	first, second = second, first

	fmt.Println(first, second)
}
```

In PHP you'd write `[$first, $second] = [$second, $first]`. It works through pointers too, with a `*` on each one.

## Fix the copy

`birthday` is changing a copy. Make it change the real user. You need two small edits.

```go try
package main

import "fmt"

type User struct {
	Name string
	Age  int
}

func birthday(u User) {
	u.Age++
}

func main() {
	gizmo := User{Name: "Gizmo", Age: 30}
	birthday(gizmo)
	fmt.Println(gizmo.Age)
}
```

```want
31
```

```go answer
package main

import "fmt"

type User struct {
	Name string
	Age  int
}

func birthday(u *User) {
	u.Age++
}

func main() {
	gizmo := User{Name: "Gizmo", Age: 30}
	birthday(&gizmo)
	fmt.Println(gizmo.Age)
}
```

## A pointer can be nil

The zero value of a pointer is `nil`: it points at nothing. That makes it handy for "there might not be one", like `?User` in PHP.

```go run
package main

import "fmt"

type User struct {
	Name string
}

func find(id int) *User {
	if id == 7 {
		return &User{Name: "Gizmo"}
	}

	return nil
}

func main() {
	if user := find(7); user != nil {
		fmt.Println(user.Name)
	}

	fmt.Println(find(8).Name)
}
```

The last line crashes: it asked nothing for its name. This is Go's "call to a member function on null". Check for `nil` first.

```quiz
Why would `r.User()` in a web framework return `*User` rather than `User`?

- [x] Because a guest has no user, and a pointer can be nil
- [ ] Because pointers are always faster
- [ ] Because structs can't be returned from functions
> go-framework does exactly this: `r.User[models.User]()` gives nil for a guest.
```

## Your turn

Write three functions:

1. `Rename` changes a user's name. It should change the real one.
2. `Swap` swaps the values of two ints, through their pointers.
3. `NameOf` returns the user's name, or `"Guest"` when the pointer is nil.

```hint
The first lines are `func Rename(u *User, name string)`, `func Swap(a *int, b *int)` and `func NameOf(u *User) string`.
```

```hint
For `Swap`, Go can set two things at once: `*a, *b = *b, *a`.
```

```go starter
package exercise

// User is someone who can log in.
type User struct {
	Name string
}

// Rename changes the user's name.

// Swap swaps the values that a and b point at.

// NameOf returns the user's name, or "Guest" when there is no user.
```

```go test
package exercise

import "testing"

func TestRenameChangesTheRealUser(t *testing.T) {
	user := User{Name: "Gizmo"}
	Rename(&user, "Sam")
	if user.Name != "Sam" {
		t.Errorf("after Rename the name is %q, but it should be %q", user.Name, "Sam")
	}
}

func TestSwap(t *testing.T) {
	a, b := 1, 2
	Swap(&a, &b)
	if a != 2 || b != 1 {
		t.Errorf("after Swap(1, 2) they are %d and %d, but they should be 2 and 1", a, b)
	}
}

func TestNameOfUser(t *testing.T) {
	if got := NameOf(&User{Name: "Gizmo"}); got != "Gizmo" {
		t.Errorf("NameOf gave %q, but it should give %q", got, "Gizmo")
	}
}

func TestNameOfNobody(t *testing.T) {
	if got := NameOf(nil); got != "Guest" {
		t.Errorf("NameOf(nil) gave %q, but it should give %q", got, "Guest")
	}
}
```

```go solution
package exercise

// User is someone who can log in.
type User struct {
	Name string
}

// Rename changes the user's name.
func Rename(u *User, name string) {
	u.Name = name
}

// Swap swaps the values that a and b point at.
func Swap(a *int, b *int) {
	*a, *b = *b, *a
}

// NameOf returns the user's name, or "Guest" when there is no user.
func NameOf(u *User) string {
	if u == nil {
		return "Guest"
	}

	return u.Name
}
```
