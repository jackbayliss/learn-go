# A real program

So far you've written functions, and something else has run them. This lesson is about the program around them: what starts it, what it's given, and where its output goes.

In PHP you need a web server, PHP itself and a `vendor` folder. Go turns your whole app into **one file**. Copy that file to a server and start it, and that's the deploy.

You don't need any tools for this, because this page has the real ones built in. But you'll see their names everywhere, so here's what they match:

| In PHP | In Go |
| --- | --- |
| `composer.json` | `go.mod` |
| `composer require x/y` | `go get x/y` |
| `vendor/bin/pest` | `go test` |
| `vendor/bin/pint` | `gofmt` |
| Nothing | `go build`, which makes the one file |

**Run tests** on this page does what `go test` does, and **Tidy** is `gofmt`.

```quiz
What does a server need before it can run a program made with `go build`?

- [ ] Go, the same version as the one that built it
- [ ] Go, and the program's dependencies
- [x] Nothing but the file
> It's all in there: your code, everything it imports, and the parts of Go that run it.
```

## What a project looks like

```
todo/
  go.mod          the project's name and dependencies
  main.go         package main, with func main
  store.go        package main too
  store_test.go   its tests
```

That's a whole app. Small Go projects are often one folder with no structure at all. Make a folder when a piece is big enough to deserve a name of its own.

Two folder names mean something. Go won't let other projects import from `internal/`. And `cmd/` is the usual home for programs, when a project has several.

## Arguments

`os.Args` holds what was typed on the command line. The first one is the program itself, so skip it:

```go run
package main

import (
	"fmt"
	"os"
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		fmt.Println("usage: greet <name>")
		return
	}

	fmt.Println("Hello,", args[0])
}
```

Nobody typed a name, so you get the usage line. Pretend somebody did: put `os.Args = append(os.Args, "Gizmo")` on the first line of `main`, and run it again.

For options like `--port=8000`, there's a package called `flag`.

## Writing to anything

Here's one of the best ideas in Go. Lots of things can be written to: the screen, a file, a web response, a test. They all share one tiny interface:

```tap
type Writer interface {
	Write(p []byte) (n int, err error)
}
---
Writer => Its full name is `io.Writer`, since it lives in the `io` package.
interface => Anything with the right method will do.
Write => The one method.
p []byte => What to write, as bytes.
n int => How much was written.
err error => What went wrong, if anything.
---
What does a type need to be an `io.Writer`? => Write
```

`fmt.Fprintln` prints to whichever one you give it. The F is for "file", but it takes any `io.Writer`:

```go run
package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

func greet(out io.Writer, name string) {
	fmt.Fprintln(out, "Hello,", name)
}

func main() {
	greet(os.Stdout, "Gizmo")

	var page strings.Builder
	greet(&page, "Ann")
	fmt.Printf("%q\n", page.String())
}
```

`fmt.Printf` has one of these too. `fmt.Fprintf(out, "%d left\n", 3)` is `Printf`, with the place to write to in front.

`greet` has no idea where its words are going. So a test can pass a `strings.Builder` and read what was written. In the next lesson, you'll pass a web response.

```quiz
Why would a function take an `io.Writer` instead of calling `fmt.Println`?

- [x] So the caller decides where the output goes
- [ ] It prints faster
- [ ] `fmt.Println` only works in `main`
> The screen, a file, a browser or a test. The function stays the same.
```

Change `report` so it writes to `out`. Nothing should go straight to the screen.

```go try
package main

import (
	"fmt"
	"io"
	"strings"
)

func report(out io.Writer, sales int) {
	fmt.Printf("%d sales\n", sales)
}

func main() {
	var email strings.Builder
	report(&email, 12)

	fmt.Print("Email says: ", email.String())
}
```

```want
Email says: 12 sales
```

```go answer
package main

import (
	"fmt"
	"io"
	"strings"
)

func report(out io.Writer, sales int) {
	fmt.Fprintf(out, "%d sales\n", sales)
}

func main() {
	var email strings.Builder
	report(&email, 12)

	fmt.Print("Email says: ", email.String())
}
```

## Keep main tiny

`main` can't be tested. So good programs do nearly nothing in it:

```go
func main() {
	if err := Run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
```

`os.Exit(1)` tells the terminal that it failed. Everything interesting is in `Run`, which a test can call with any arguments it likes.

## Your turn

Write that `Run` for a small calculator:

- `add 2 3 4` prints `9`
- `mul 2 3 4` prints `24`
- No arguments: return an error that says `usage: calc <add|mul> <numbers>`
- A command it doesn't know: return an error
- Something that isn't a whole number: return an error, and print nothing

`Run(args []string, out io.Writer) error` writes the answer to `out`, followed by a new line.

```hint
Check `len(args) == 0` first. Then the command is `args[0]`, and the numbers are `args[1:]`.
```

```hint
Turn every number into an int before doing any sums, with `strconv.Atoi`. Remember that `mul` has to start from 1, not 0.
```

```go starter
package exercise

import "io"

// Run works out args, such as add 2 3, and writes the answer to out.
func Run(args []string, out io.Writer) error {
	return nil
}
```

```go test
package exercise

import (
	"strings"
	"testing"
)

func TestSums(t *testing.T) {
	for _, test := range []struct{ line, want string }{
		{"add 2 3 4", "9\n"},
		{"mul 2 3 4", "24\n"},
		{"add -5 5", "0\n"},
		{"mul 7", "7\n"},
	} {
		var out strings.Builder
		if err := Run(strings.Fields(test.line), &out); err != nil || out.String() != test.want {
			t.Errorf("calc %s wrote %q with the error %v, but it should write %q", test.line, out.String(), err, test.want)
		}
	}
}

func TestNoArgumentsShowsTheUsage(t *testing.T) {
	var out strings.Builder
	if err := Run(nil, &out); err == nil || err.Error() != "usage: calc <add|mul> <numbers>" {
		t.Errorf("no arguments gave the error %v, but it should be the usage line", err)
	}
}

func TestMistakes(t *testing.T) {
	for _, line := range []string{"divide 4 2", "add 2 three", "mul x"} {
		var out strings.Builder
		if err := Run(strings.Fields(line), &out); err == nil || out.String() != "" {
			t.Errorf("calc %s wrote %q with the error %v, but it should write nothing and fail", line, out.String(), err)
		}
	}
}
```

```go solution
package exercise

import (
	"errors"
	"fmt"
	"io"
	"strconv"
)

// Run works out args, such as add 2 3, and writes the answer to out.
func Run(args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New("usage: calc <add|mul> <numbers>")
	}

	var numbers []int
	for _, text := range args[1:] {
		number, err := strconv.Atoi(text)
		if err != nil {
			return err
		}
		numbers = append(numbers, number)
	}

	var result int
	switch args[0] {
	case "add":
		for _, number := range numbers {
			result += number
		}
	case "mul":
		result = 1
		for _, number := range numbers {
			result *= number
		}
	default:
		return fmt.Errorf("there is no command called %q", args[0])
	}

	_, err := fmt.Fprintln(out, result)

	return err
}
```
