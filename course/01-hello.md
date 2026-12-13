# Hello, Go

You know PHP, and this is Go. There's nothing to install.

Here is a whole program. Press **Run**.

```go run
package main

import "fmt"

func main() {
	fmt.Println("Hello, Gizmo!")
}
```

That used the real Go compiler, running in your browser. Now change the message and run it again.

## What each line does

```tap
package main

import "fmt"

func main() {
	fmt.Println("Hello, Gizmo!")
}
---
package main => Every file starts by naming its package. `main` is special: it makes a program you can run.
import "fmt" => Brings in the `fmt` package, which prints and formats text. People say "fumpt".
func main() => Where the program starts. Go calls it for you.
fmt => The package that the next word lives in.
Println => The function to call. It prints a line.
"Hello, Gizmo!" => What to print. Text always has double quotes.
---
Which part does Go call for you? => func main()
Which part makes `fmt` available in this file? => import "fmt"
```

Here it is next to PHP:

```php
<?php

echo "Hello, Gizmo!\n";
```

```go
package main

import "fmt"

func main() {
	fmt.Println("Hello, Gizmo!")
}
```

In PHP, code at the top of a file just runs. In Go, code has to live inside a function.

## Small things that will trip you up

- **No semicolons.** A new line ends the statement.
- **Double quotes only** for text. `'a'` means a single character.
- **The `{` goes on the same line.** Putting it on its own line is an error, not a style choice.
- **Comments** are the same: `// like this`.

```quiz
In PHP you can write 'Hello' or "Hello". What does Go do with 'Hello'?

- [ ] Treats it the same as "Hello"
- [x] Refuses to compile
- [ ] Prints it without working out variables inside
> Single quotes hold exactly one character, such as 'H'. Use double quotes for text.
```

## Capital letters mean public

Look at `fmt.Println` again. The capital `P` matters.

Go has no `public` or `private` words. If a name starts with a **capital letter**, other packages can use it. If it starts with a small letter, they can't.

```php
public function greet() {}
private function secret() {}
```

```go
func Greet() {}
func secret() {}
```

```quiz
A package has a function called `parseDate`. Can your code call it from a different package?

- [ ] Yes, any function can be called
- [x] No, because it starts with a small letter
- [ ] Only if you import it by name
> The small `p` makes it private to its own package. `ParseDate` would be public.
```

## Fix it

This has two PHP habits in it. Run it, read what Go says, and fix them.

```go try
package main

import "fmt"

func main() {
	fmt.println('Good morning')
}
```

```want
Good morning
```

```go answer
package main

import "fmt"

func main() {
	fmt.Println("Good morning")
}
```

## Your turn

The editor has a function called `Hello`. Right now it gives back an empty string.

Change it to return the text `Hello, Go!`. Then press **Run tests**, or Ctrl+Enter.

The tests call your function and check what comes back, so this file doesn't need a `main`.

```hint
`return` works as it does in PHP. Only the text inside the quotes needs to change.
```

```hint
Check the comma, the space and the exclamation mark. The test wants exactly `Hello, Go!`.
```

```go starter
package exercise

// Hello returns a greeting.
func Hello() string {
	return ""
}
```

```go test
package exercise

import "testing"

func TestHelloSaysHelloToGo(t *testing.T) {
	if got := Hello(); got != "Hello, Go!" {
		t.Errorf("Hello() gave %q, but it should give %q", got, "Hello, Go!")
	}
}
```

```go solution
package exercise

// Hello returns a greeting.
func Hello() string {
	return "Hello, Go!"
}
```
