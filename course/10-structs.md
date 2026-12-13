# Structs

Go has no classes. Instead it has two separate things: **structs** hold data, and **methods** do work. This lesson is the data half.

```php
class User
{
    public string $name;
    public int $age;
}

$user = new User();
$user->name = "Gizmo";
$user->age = 30;
```

```go
type User struct {
	Name string
	Age  int
}

user := User{Name: "Gizmo", Age: 30}
```

There's no `new`. You write the type, then the fields in braces.

## Reading and changing fields

It's a dot, not an arrow:

```go run
package main

import "fmt"

type User struct {
	Name string
	Age  int
}

func main() {
	user := User{Name: "Gizmo", Age: 30}
	user.Age = 31

	fmt.Println(user.Name, user.Age)
	fmt.Printf("%+v\n", user)
}
```

`%+v` prints a struct with its field names. It's your `dd()`.

The capital letters matter here too. `Name` is public, and `name` would be private to the package.

## Leaving fields out

Any field you skip gets its zero value:

```quiz
`user := User{Name: "Ann"}`. What is `user.Age`?

- [ ] `nil`
- [x] `0`
- [ ] It won't compile without an age
> No constructor, no required fields. An `int` you don't set is 0.
```

go-framework leans on this. `web.Response` has a comment saying "Zero defaults to 200 OK", so leaving out the status is fine.

## A slice of structs

This is the shape you'll use constantly, like a collection of models:

```go run
package main

import "fmt"

type User struct {
	Name string
	Age  int
}

func main() {
	users := []User{
		{Name: "Ann", Age: 31},
		{Name: "Bob", Age: 17},
	}

	for _, user := range users {
		fmt.Println(user.Name, user.Age >= 18)
	}
}
```

You don't have to repeat `User` on each line, because the slice already says what it holds.

## Make your own

Define the missing `Product` type so this works.

```go try
package main

import "fmt"

func main() {
	tea := Product{Name: "Tea", Price: 2.5}
	fmt.Printf("%s: £%.2f\n", tea.Name, tea.Price)
}
```

```want
Tea: £2.50
```

```go answer
package main

import "fmt"

type Product struct {
	Name  string
	Price float64
}

func main() {
	tea := Product{Name: "Tea", Price: 2.5}
	fmt.Printf("%s: £%.2f\n", tea.Name, tea.Price)
}
```

## Spot it in go-framework

You saw `(rt *Router)` in the functions lesson. This is what a `Router` is:

```go
type Router struct {
	table *table
	scope scope
}
```

It's a struct with two private fields. The `*` is two lessons away. Everything else on there you can read.

## Your turn

1. Define a `Book` struct with a `Title` (text), an `Author` (text) and `Pages` (a whole number).
2. Write `Longest`, which takes a slice of books and returns the one with the most pages.

If the slice is empty, return an empty `Book{}`.

```hint
The struct goes at the top level, outside any function: `type Book struct {`, then one field per line.
```

```hint
In `Longest`, start with `var longest Book`. Its `Pages` is 0, so any real book beats it. Loop, and replace it when you find more pages.
```

```go starter
package exercise

// Book is a book in a library.

// Longest returns the book with the most pages.
```

```go test
package exercise

import "testing"

func TestLongestBook(t *testing.T) {
	books := []Book{
		{Title: "Short", Author: "Ann", Pages: 90},
		{Title: "Epic", Author: "Bob", Pages: 1200},
		{Title: "Middle", Author: "Cat", Pages: 300},
	}
	if got := Longest(books); got != books[1] {
		t.Errorf("Longest gave %+v, but it should give %+v", got, books[1])
	}
}

func TestLongestOfNoBooks(t *testing.T) {
	if got := Longest(nil); got != (Book{}) {
		t.Errorf("Longest of no books gave %+v, but it should give an empty Book", got)
	}
}
```

```go solution
package exercise

// Book is a book in a library.
type Book struct {
	Title  string
	Author string
	Pages  int
}

// Longest returns the book with the most pages.
func Longest(books []Book) Book {
	var longest Book
	for _, book := range books {
		if book.Pages > longest.Pages {
			longest = book
		}
	}

	return longest
}
```
