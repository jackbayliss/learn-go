# JSON and struct tags

In PHP, JSON becomes an array. In Go it usually becomes a struct, so you know exactly what you've got.

```php
$post = json_decode($text, true);
echo $post["title"];

echo json_encode(["title" => "Hi"]);
```

```go
var post Post
err := json.Unmarshal([]byte(text), &post)
fmt.Println(post.Title)

raw, err := json.Marshal(post)
```

The first run in this lesson downloads a bit more of Go (about 12 MB, once only).

## Tags

Here's the bit you've seen in go-framework without knowing what it was:

```go run
package main

import (
	"encoding/json"
	"fmt"
)

type Post struct {
	Title string `json:"title"`
	Views int    `json:"view_count"`
}

func main() {
	raw, err := json.Marshal(Post{Title: "Hello", Views: 3})
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(string(raw))
}
```

The text in backticks is a **tag**. It's a note on the field that other code can read, much like a PHP attribute. This one tells the JSON package which name to use.

Backticks are Go's other kind of string. Nothing inside them is special, so they're also handy for text with quotes or several lines.

```quiz
What happens to a field called `title`, with a small t, when you turn a struct into JSON?

- [ ] It's included as "title"
- [x] It's left out
- [ ] It's an error
> The JSON package lives in another package, so it can't see private fields. If your JSON comes out as `{}`, this is why.
```

## Reading JSON

```go run
package main

import (
	"encoding/json"
	"fmt"
)

type Post struct {
	Title string   `json:"title"`
	Tags  []string `json:"tags"`
	Draft bool     `json:"draft"`
}

func main() {
	text := `{"title": "Hello", "tags": ["go", "php"], "extra": 1}`

	var post Post
	if err := json.Unmarshal([]byte(text), &post); err != nil {
		fmt.Println("Bad JSON:", err)
		return
	}

	fmt.Printf("%+v\n", post)
}
```

- `&post` is there so that `Unmarshal` can fill in the real one. Forget the `&` and it returns an error.
- `draft` was missing, so it has its zero value.
- `extra` isn't in the struct, so it was ignored.

`[]byte(text)` is the same text as raw bytes, which is what most input and output works with.

Put a full read together, with its error check:

```go order
package main

import (
	"encoding/json"
	"fmt"
)

const text = `{"title": "Hello"}`

type Post struct {
	Title string `json:"title"`
}

func main() {
	var post Post
	err := json.Unmarshal([]byte(text), &post)
	if err != nil {
		fmt.Println("Bad JSON:", err)
		return
	}
	fmt.Println(post.Title)
}
```

```want
Hello
```

## Options in the tag

| Tag | Effect |
| --- | --- |
| `json:"title"` | Use this name |
| `json:"title,omitzero"` | Leave it out when it's the zero value |
| `json:"-"` | Never include it |

The last one is like `$hidden` on a model. Fix this so the password stays private and the empty nickname disappears:

```go try
package main

import (
	"encoding/json"
	"fmt"
)

type User struct {
	Name     string `json:"name"`
	Nickname string `json:"nickname"`
	Password string `json:"password"`
}

func main() {
	raw, _ := json.Marshal(User{Name: "Gizmo", Password: "secret"})
	fmt.Println(string(raw))
}
```

```want
{"name":"Gizmo"}
```

```go answer
package main

import (
	"encoding/json"
	"fmt"
)

type User struct {
	Name     string `json:"name"`
	Nickname string `json:"nickname,omitzero"`
	Password string `json:"-"`
}

func main() {
	raw, _ := json.Marshal(User{Name: "Gizmo", Password: "secret"})
	fmt.Println(string(raw))
}
```

## Spot it in go-framework

This is a form from its docs:

```go
type NewPost struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}
```

And models use a second kind of tag for the database:

```go
Votes int64 `json:"votes" db:",default"`
```

A field can carry several tags, one for each package that cares.

```quiz
How does the JSON package find out about tags and field names while the program is running?

- [x] With the `reflect` package, which inspects types
- [ ] The compiler writes JSON code for each struct
- [ ] It reads your source files
> It's Go's version of `ReflectionClass`. go-framework uses it on about 1,400 lines, but you'll rarely write it in an app.
```

## Your turn

1. Define `Task` with `ID` (int), `Title` (string) and `Done` (bool). In JSON they're `id`, `title` and `done`, and `done` is left out when false.
2. `Encode(tasks []Task) (string, error)` turns tasks into JSON text. For no tasks at all it should give `[]`, not `null`.
3. `Decode(text string) ([]Task, error)` goes the other way. It fails for bad JSON, and for any task with an empty title.

You'll use this in your to-do app.

```hint
A nil slice becomes `null`. In `Encode`, start with `if tasks == nil { tasks = []Task{} }`.
```

```hint
In `Decode`, after `Unmarshal` works, loop over the tasks and return `fmt.Errorf("task %d has no title", task.ID)` if one is empty.
```

```go starter
package exercise

// Task is something to do.

// Encode returns tasks as JSON.

// Decode reads tasks from JSON.
```

```go test
package exercise

import (
	"slices"
	"testing"
)

func TestEncode(t *testing.T) {
	got, err := Encode([]Task{{ID: 1, Title: "Learn Go"}, {ID: 2, Title: "Rest", Done: true}})
	if want := `[{"id":1,"title":"Learn Go"},{"id":2,"title":"Rest","done":true}]`; got != want || err != nil {
		t.Errorf("Encode gave\n%s\nwith the error %v, but it should give\n%s", got, err, want)
	}
}

func TestEncodeNothing(t *testing.T) {
	if got, err := Encode(nil); got != "[]" || err != nil {
		t.Errorf("Encode(nil) gave %s with the error %v, but it should give []", got, err)
	}
}

func TestDecode(t *testing.T) {
	got, err := Decode(`[{"id": 1, "title": "Learn Go", "done": true}, {"id": 2, "title": "Rest"}]`)
	if want := []Task{{ID: 1, Title: "Learn Go", Done: true}, {ID: 2, Title: "Rest"}}; !slices.Equal(got, want) || err != nil {
		t.Errorf("Decode gave %+v with the error %v, but it should give %+v", got, err, want)
	}
}

func TestDecodeRefusesBadInput(t *testing.T) {
	for _, text := range []string{`not json`, `[{"id": "one", "title": "x"}]`, `[{"id": 1}]`} {
		if got, err := Decode(text); err == nil {
			t.Errorf("Decode(%s) gave %+v and no error, but it should fail", text, got)
		}
	}
}
```

```go solution
package exercise

import (
	"encoding/json"
	"fmt"
)

// Task is something to do.
type Task struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done,omitzero"`
}

// Encode returns tasks as JSON.
func Encode(tasks []Task) (string, error) {
	if tasks == nil {
		tasks = []Task{}
	}

	raw, err := json.Marshal(tasks)
	if err != nil {
		return "", err
	}

	return string(raw), nil
}

// Decode reads tasks from JSON.
func Decode(text string) ([]Task, error) {
	var tasks []Task
	if err := json.Unmarshal([]byte(text), &tasks); err != nil {
		return nil, err
	}
	for _, task := range tasks {
		if task.Title == "" {
			return nil, fmt.Errorf("task %d has no title", task.ID)
		}
	}

	return tasks, nil
}
```
