# Select

You're waiting for an answer, but you won't wait forever. `select` waits for several channels at once and goes with **whichever is ready first**.

```go guess
package main

import (
	"fmt"
	"time"
)

func main() {
	answer := make(chan string)
	go func() {
		time.Sleep(time.Second)
		answer <- "Here's your data"
	}()

	select {
	case data := <-answer:
		fmt.Println(data)
	case <-time.After(200 * time.Millisecond):
		fmt.Println("Too slow, giving up")
	}
}
```

```want
Too slow, giving up
```

It looks like a `switch`, but every case is a channel. `time.After` gives you a channel that gets a value once that long has passed.

Change the first sleep to 100 milliseconds and run it again.

```quiz
Two cases in a `select` are ready at the same moment. Which one runs?

- [ ] The first one written
- [x] Go picks one at random
- [ ] Both
> Only ever one. It's random on purpose, so that one busy channel can't starve the others.
```

## Not waiting at all

Add a `default`, and `select` never waits. It means "if nothing's ready, do this instead":

```go guess
package main

import "fmt"

func main() {
	queue := make(chan string, 2)

	for _, job := range []string{"a", "b", "c"} {
		select {
		case queue <- job:
			fmt.Println("queued", job)
		default:
			fmt.Println("full, dropped", job)
		}
	}
}
```

```want
queued a
queued b
full, dropped c
```

A case can put a value in as well as take one out.

## Telling everyone to stop

Here's a neat trick. Reading from a **closed** channel never waits. So closing one channel can tell any number of goroutines to stop:

```go run
package main

import (
	"fmt"
	"time"
)

func main() {
	stop := make(chan struct{})

	go func() {
		ticker := time.NewTicker(100 * time.Millisecond)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				fmt.Println("tick")
			case <-stop:
				fmt.Println("stopping")
				return
			}
		}
	}()

	time.Sleep(350 * time.Millisecond)
	close(stop)
	time.Sleep(50 * time.Millisecond)
}
```

`chan struct{}` is a channel of nothing. You'll see it whenever the message itself doesn't matter, only that it happened.

That `for` with a `select` inside is the heart of anything that runs in the background: a scheduler, a worker, a websocket.

## Spot it in go-framework

This is from `queue/worker.go`. While a long job runs, it keeps telling the queue "I'm still on it":

```tap
for {
	select {
	case <-ctx.Done():
		return
	case <-ticker.C:
		held, err := job.Renew(ctx)
---
for { => Go round until something inside stops it.
select { => Wait for whichever of these happens first.
<-ctx.Done() => Ready when the job has finished or been cancelled. You'll meet `ctx` properly soon.
return => Stop the goroutine.
<-ticker.C => Ready every few seconds, when the ticker ticks.
held, err => Whether this worker still has the job, and what went wrong if it couldn't ask.
job.Renew(ctx) => Tells the queue that the job is still being worked on.
---
Which part fires again and again? => <-ticker.C
Which part ends the loop? => return
```

```quiz
A goroutine does something every few seconds until it's told to stop. Why use a ticker in a `select`, and not `time.Sleep`?

- [x] While it's asleep, it couldn't notice that it should stop
- [ ] Sleep uses too much memory
- [ ] Sleep isn't allowed in a goroutine
> `select` sleeps until either thing happens. So it stops at once when asked.
```

## Break out

This loop should stop when `done` is closed, but `break` only leaves the `select`. You met the fix in "The rest of the language".

```go try
package main

import "fmt"

func main() {
	done := make(chan struct{})
	close(done)

	for turn := range 3 {
		select {
		case <-done:
			fmt.Println("stop")
			break
		}
		fmt.Println("still going", turn)
	}

	fmt.Println("finished")
}
```

```want
stop
finished
```

```go answer
package main

import "fmt"

func main() {
	done := make(chan struct{})
	close(done)

loop:
	for turn := range 3 {
		select {
		case <-done:
			fmt.Println("stop")
			break loop
		}
		fmt.Println("still going", turn)
	}

	fmt.Println("finished")
}
```

## Your turn

1. `WithTimeout(wait time.Duration, work func() string) (string, bool)` runs `work` on a goroutine. If it answers in time, return its answer and true. Otherwise return `""` and false.
2. `Fastest(servers []func() string) string` asks every server at once, and returns the first answer.

Neither may leave a goroutine stuck forever. Once you've stopped listening, a send on a plain channel waits for ever, so give the channel some room.

```hint
In `WithTimeout`, make the channel with room for one: `make(chan string, 1)`. Then the goroutine can always put its answer in and finish, even if you've gone.
```

```hint
`Fastest` doesn't need `select`. Make a channel with room for every server, start them all, and `return <-answers`.
```

```go starter
package exercise

import "time"

// WithTimeout returns what work gives, or false when it takes longer than
// wait.
func WithTimeout(wait time.Duration, work func() string) (string, bool) {
	return work(), true
}

// Fastest asks every server at once and returns the first answer.
func Fastest(servers []func() string) string {
	return servers[0]()
}
```

```go test
package exercise

import (
	"runtime"
	"testing"
	"time"
)

func after(wait time.Duration, answer string) func() string {
	return func() string {
		time.Sleep(wait)

		return answer
	}
}

func TestInTime(t *testing.T) {
	if got, ok := WithTimeout(300*time.Millisecond, after(10*time.Millisecond, "data")); got != "data" || !ok {
		t.Errorf("WithTimeout gave %q, %t, but it should give %q, true", got, ok, "data")
	}
}

func TestTooSlow(t *testing.T) {
	start := time.Now()
	got, ok := WithTimeout(50*time.Millisecond, after(time.Second, "data"))
	if got != "" || ok {
		t.Errorf("WithTimeout gave %q, %t, but it should give %q, false", got, ok, "")
	}
	if took := time.Since(start); took > 500*time.Millisecond {
		t.Errorf("it waited %s for something with a 50ms limit", took.Round(time.Millisecond))
	}
}

func TestFastest(t *testing.T) {
	servers := []func() string{after(400*time.Millisecond, "London"), after(20*time.Millisecond, "Leeds"), after(200*time.Millisecond, "Paris")}
	if got := Fastest(servers); got != "Leeds" {
		t.Errorf("Fastest gave %q, but Leeds answered first", got)
	}
}

func TestNothingIsLeftBehind(t *testing.T) {
	time.Sleep(1200 * time.Millisecond)
	before := runtime.NumGoroutine()
	WithTimeout(10*time.Millisecond, after(60*time.Millisecond, "late"))
	Fastest([]func() string{after(10*time.Millisecond, "a"), after(60*time.Millisecond, "b")})
	time.Sleep(200 * time.Millisecond)
	if extra := runtime.NumGoroutine() - before; extra > 0 {
		t.Errorf("%d goroutines are still stuck, trying to send an answer nobody wants", extra)
	}
}
```

```go solution
package exercise

import "time"

// WithTimeout returns what work gives, or false when it takes longer than
// wait.
func WithTimeout(wait time.Duration, work func() string) (string, bool) {
	answer := make(chan string, 1)
	go func() { answer <- work() }()

	select {
	case got := <-answer:
		return got, true
	case <-time.After(wait):
		return "", false
	}
}

// Fastest asks every server at once and returns the first answer.
func Fastest(servers []func() string) string {
	answers := make(chan string, len(servers))
	for _, server := range servers {
		go func() { answers <- server() }()
	}

	return <-answers
}
```
