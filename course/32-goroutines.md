# Goroutines

PHP does one thing at a time. To send ten emails without making someone wait, you need a queue, a worker and something to run it.

In Go you put the word `go` in front of a function call:

```go
go sendEmail(user)
```

That's a **goroutine**. The function runs on its own, and your code carries on without waiting for it.

They're so cheap that a program can have a hundred thousand of them. Go's web server starts a new one for every connection, which is why go-framework doesn't need PHP-FPM.

## It really doesn't wait

```go guess
package main

import (
	"fmt"
	"time"
)

func main() {
	go func() {
		time.Sleep(time.Second)
		fmt.Println("Email sent")
	}()

	fmt.Println("Thanks for signing up!")
}
```

```want
Thanks for signing up!
```

The email never went. When `main` ends, the program ends, and every goroutine stops with it.

You've seen `func() { ... }()` before, with `defer`. It makes a function and calls it straight away. `go func() { ... }()` does the same on a goroutine.

## Waiting for them

A `sync.WaitGroup` keeps count of what's still running. `wg.Go` starts a goroutine and counts it, and `wg.Wait` stops until they've all finished.

```tap
wg.Go(func() {
	sendEmail(user)
})
---
wg => A `sync.WaitGroup`, which counts what's still running.
.Go => Adds one to the count, starts a goroutine, and takes one off when it finishes.
func() { => The function to run on it.
sendEmail(user) => The work. The rest of your code doesn't wait for this.
---
Which part starts the goroutine? => .Go
```

Put the whole shape together. Start three, then wait:

```go order
package main

import (
	"fmt"
	"sync"
)

func main() {
	var wg sync.WaitGroup
	for range 3 {
		wg.Go(func() {
			fmt.Println("working")
		})
	}
	wg.Wait()
	fmt.Println("all done")
}
```

```want
working
working
working
all done
```

In older code you'll see three separate calls: `wg.Add(1)`, then `go`, then `defer wg.Done()`. `wg.Go` is the short way to write all that.

## Feel the difference

Each job here takes 300 milliseconds. Run it, then change `wg.Go(func() { job(n) })` to `job(n)` and run it again.

```go run
package main

import (
	"fmt"
	"sync"
	"time"
)

func job(n int) {
	time.Sleep(300 * time.Millisecond)
	fmt.Println("finished job", n)
}

func main() {
	start := time.Now()

	var wg sync.WaitGroup
	for n := range 5 {
		wg.Go(func() { job(n) })
	}
	wg.Wait()

	fmt.Println("took", time.Since(start).Round(100*time.Millisecond))
}
```

Five jobs in the time of one. Look at the order they finished in, too. **You can't rely on it**, because nothing says who goes first.

```quiz
You start three goroutines, 1 then 2 then 3. Which one prints first?

- [ ] 1
- [ ] 3
- [x] It could be any of them
> They run side by side. If the order matters, you have to arrange it yourself.
```

## Getting answers back

A goroutine can't `return` to you, because you've already moved on. The simplest fix is to make a slice first, and give each goroutine **its own place** in it:

```go run
package main

import (
	"fmt"
	"sync"
)

func main() {
	words := []string{"go", "laravel", "php"}
	lengths := make([]int, len(words))

	var wg sync.WaitGroup
	for i, word := range words {
		wg.Go(func() { lengths[i] = len(word) })
	}
	wg.Wait()

	fmt.Println(lengths)
}
```

`make([]int, 3)` gives you a slice that already has three zeros in it. Each goroutine fills in one, so they never touch the same thing and the order is always right.

```quiz
Several goroutines each fill in one place of a slice. Why read the slice only after `wg.Wait()`?

- [x] Before then, some places may not be filled in yet
- [ ] Slices are locked until you wait
- [ ] It's only a habit
> Until every goroutine has finished, you'd be reading half an answer.
```

This one reads too early. Move one line to fix it.

```go try
package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	prices := make([]int, 3)

	var wg sync.WaitGroup
	for i := range prices {
		wg.Go(func() {
			time.Sleep(50 * time.Millisecond)
			prices[i] = (i + 1) * 10
		})
	}
	fmt.Println(prices)
	wg.Wait()
}
```

```want
[10 20 30]
```

```go answer
package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	prices := make([]int, 3)

	var wg sync.WaitGroup
	for i := range prices {
		wg.Go(func() {
			time.Sleep(50 * time.Millisecond)
			prices[i] = (i + 1) * 10
		})
	}
	wg.Wait()
	fmt.Println(prices)
}
```

## Your turn

You're loading a dashboard. Each card takes a moment to load, and there are lots of them.

Write `LoadAll`. It runs every function in `cards` **at the same time**, and returns their results in the order they were given.

```hint
Make the results first: `results := make([]string, len(cards))`. Then loop with `for i, card := range cards`.
```

```hint
Inside the loop: `wg.Go(func() { results[i] = card() })`. After the loop, wait, then return.
```

```go starter
package exercise

// LoadAll runs every card at the same time, and returns their results in the
// order they were given.
func LoadAll(cards []func() string) []string {
	return nil
}
```

```go test
package exercise

import (
	"fmt"
	"slices"
	"testing"
	"time"
)

func TestResultsAreInOrder(t *testing.T) {
	cards := []func() string{
		func() string { time.Sleep(60 * time.Millisecond); return "users" },
		func() string { time.Sleep(20 * time.Millisecond); return "orders" },
		func() string { return "sales" },
	}
	if got, want := LoadAll(cards), []string{"users", "orders", "sales"}; !slices.Equal(got, want) {
		t.Errorf("LoadAll gave %v, but it should give %v", got, want)
	}
}

func TestTheyRunAtTheSameTime(t *testing.T) {
	var cards []func() string
	for i := range 20 {
		cards = append(cards, func() string { time.Sleep(50 * time.Millisecond); return fmt.Sprint(i) })
	}

	start := time.Now()
	got := LoadAll(cards)
	if len(got) != 20 {
		t.Fatalf("LoadAll gave %d results for 20 cards", len(got))
	}
	if took := time.Since(start); took > 500*time.Millisecond {
		t.Errorf("20 cards of 50ms each took %s, so they ran one after another", took.Round(time.Millisecond))
	}
}

func TestNoCards(t *testing.T) {
	if got := LoadAll(nil); len(got) != 0 {
		t.Errorf("LoadAll(nil) gave %v, but it should give nothing", got)
	}
}
```

```go solution
package exercise

import "sync"

// LoadAll runs every card at the same time, and returns their results in the
// order they were given.
func LoadAll(cards []func() string) []string {
	results := make([]string, len(cards))

	var wg sync.WaitGroup
	for i, card := range cards {
		wg.Go(func() { results[i] = card() })
	}
	wg.Wait()

	return results
}
```
