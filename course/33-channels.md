# Channels

Goroutines need a way to talk. A **channel** is a pipe: one puts a value in, and another takes it out.

```go run
package main

import "fmt"

func main() {
	messages := make(chan string)

	go func() { messages <- "Hello from the other side" }()

	fmt.Println(<-messages)
}
```

The arrow shows which way the value moves:

| Code | Meaning |
| --- | --- |
| `make(chan string)` | Make a pipe for strings |
| `messages <- "hi"` | Put a value **in** |
| `<-messages` | Take a value **out** |

There's no `WaitGroup` this time. Taking from the channel did the waiting.

## Both sides have to meet

A plain channel holds nothing. Whoever arrives first **stops and waits** for the other, like handing over a parcel.

```go trace
package main

import "fmt"

func main() {
	orders := make(chan string)

	go func() {
		orders <- "tea"
		orders <- "cake"
	}()

	first := <-orders
	second := <-orders
	fmt.Println(first, second)
}
```

```steps
orders := make => An empty pipe.
main doing = running

go func() { => A second goroutine starts. Call it the waiter.
main doing = running
waiter doing = running

first := <-orders => `main` wants an order, but there isn't one yet. It stops here.
main doing = waiting to take
waiter doing = running

orders <- "tea" => The waiter hands over "tea". `main` was waiting, so it wakes up.
main first = "tea"
main doing = running
waiter doing = running

orders <- "cake" => The waiter has "cake" ready, but nobody's taking it yet. Now the **waiter** stops.
main first = "tea"
main doing = running
waiter doing = waiting to hand over

second := <-orders => `main` takes it, and the waiter is free to finish.
main first = "tea"
main second = "cake"
main doing = running

fmt.Println => Both arrived, in the order they were sent.
main first = "tea"
main second = "cake"
prints tea cake
```

```quiz
`ch := make(chan int)`, then `ch <- 5` on the next line, all in `main` with no other goroutines. What happens?

- [ ] The 5 waits in the channel
- [x] The program is stuck, because nobody is there to take it
- [ ] The 5 is thrown away
> Go notices that everything is waiting, and stops with "all goroutines are asleep - deadlock!" It means someone's waiting for a parcel that isn't coming.
```

See it for yourself, then fix it. Send on a goroutine, so `main` is free to receive.

```go try
package main

import "fmt"

func main() {
	ch := make(chan int)
	ch <- 5
	fmt.Println(<-ch)
}
```

```want
5
```

```go answer
package main

import "fmt"

func main() {
	ch := make(chan int)
	go func() { ch <- 5 }()
	fmt.Println(<-ch)
}
```

## A bit of room

Give `make` a number, and the channel can hold that many before anyone has to wait. It's called a **buffer**:

```go guess
package main

import "fmt"

func main() {
	ch := make(chan string, 2)
	ch <- "first"
	ch <- "second"

	fmt.Println(len(ch))
	fmt.Println(<-ch)
	fmt.Println(len(ch))
}
```

```want
2
first
1
```

First in, first out. A third `ch <-` before taking one would have got stuck.

## Saying you've finished

`close(ch)` means "nothing more is coming". Then you can use `range` to take everything until it's closed:

```go run
package main

import "fmt"

func main() {
	numbers := make(chan int)

	go func() {
		for n := range 3 {
			numbers <- n * 10
		}
		close(numbers)
	}()

	for n := range numbers {
		fmt.Println("got", n)
	}
	fmt.Println("closed")
}
```

Delete the `close(numbers)` line and run it. The loop waits forever for a fourth number.

```quiz
Who should close a channel?

- [x] The side that sends
- [ ] The side that receives
- [ ] Both, to be safe
> Only the sender knows when there's no more. Sending on a closed channel panics, and so does closing one twice.
```

## Reading the arrows in a type

Functions often say which way they'll use a channel:

```tap
func work(jobs <-chan int, results chan<- string)
---
jobs => The first channel.
<-chan int => You can only take ints **out** of it. The arrow comes out of `chan`.
results => The second channel.
chan<- string => You can only put strings **in**. The arrow goes into `chan`.
---
Which one can this function read from? => <-chan int
Which one would it send its answers to? => chan<- string
```

The compiler holds you to it. `jobs <- 1` inside that function won't compile.

## A team of workers

This is the pattern to remember. One channel of jobs, and several goroutines taking from it. Each job goes to exactly one of them:

```go run
package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	jobs := make(chan int)

	var wg sync.WaitGroup
	for worker := range 3 {
		wg.Go(func() {
			for job := range jobs {
				time.Sleep(100 * time.Millisecond)
				fmt.Println("worker", worker, "did job", job)
			}
		})
	}

	for job := range 9 {
		jobs <- job
	}
	close(jobs)
	wg.Wait()
}
```

You've just read a queue worker. Closing `jobs` is what tells each worker to go home.

## Your turn

Write two functions:

1. `Send(items []string) <-chan string` returns a channel straight away, sends every item on it from a goroutine, then closes it.
2. `Process(jobs []int, workers int, work func(int) int) int` runs `work` on every job, with `workers` goroutines sharing them out, and returns the **sum** of the results.

Never run more than `workers` at once. For the sum, send each result on a second channel and add them up in one place.

```hint
`Send` makes the channel, starts `go func() { ... }()` with a loop and a `close` inside, and returns the channel.
```

```hint
`Process` needs a channel for jobs and a channel for results. Send the jobs from their **own** goroutine, or you'll be stuck sending while everyone's stuck handing you results.
```

```hint
You need to close the results once every worker is done, so that your adding-up loop ends: `go func() { wg.Wait(); close(results) }()`.
```

```go starter
package exercise

// Send returns a channel that gives each item and is then closed.
func Send(items []string) <-chan string {
	ch := make(chan string)
	close(ch)

	return ch
}

// Process runs work on every job, with workers of them at once, and returns
// the sum of the results.
func Process(jobs []int, workers int, work func(int) int) int {
	return 0
}
```

```go test
package exercise

import (
	"slices"
	"sync"
	"testing"
	"time"
)

func TestSend(t *testing.T) {
	var got []string
	for item := range Send([]string{"a", "b", "c"}) {
		got = append(got, item)
	}
	if want := []string{"a", "b", "c"}; !slices.Equal(got, want) {
		t.Errorf("Send gave %v, but it should give %v", got, want)
	}
}

func TestProcessAddsUpEveryResult(t *testing.T) {
	if got := Process([]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, 3, func(n int) int { return n * n }); got != 385 {
		t.Errorf("the squares of 1 to 10 added up to %d, but it should be 385", got)
	}
}

func TestProcessUsesTheRightNumberOfWorkers(t *testing.T) {
	var mu sync.Mutex
	now, most := 0, 0
	count := func(change int) {
		mu.Lock()
		defer mu.Unlock()

		now += change
		most = max(most, now)
	}
	Process(make([]int, 12), 4, func(int) int {
		count(1)
		time.Sleep(20 * time.Millisecond)
		count(-1)

		return 1
	})
	if most != 4 {
		t.Errorf("%d jobs ran at once, but there are 4 workers", most)
	}
}

func TestProcessNothing(t *testing.T) {
	if got := Process(nil, 2, func(n int) int { return n }); got != 0 {
		t.Errorf("no jobs gave %d, but it should give 0", got)
	}
}
```

```go solution
package exercise

import "sync"

// Send returns a channel that gives each item and is then closed.
func Send(items []string) <-chan string {
	ch := make(chan string)
	go func() {
		defer close(ch)
		for _, item := range items {
			ch <- item
		}
	}()

	return ch
}

// Process runs work on every job, with workers of them at once, and returns
// the sum of the results.
func Process(jobs []int, workers int, work func(int) int) int {
	queue, results := make(chan int), make(chan int)

	go func() {
		defer close(queue)
		for _, job := range jobs {
			queue <- job
		}
	}()

	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for job := range queue {
				results <- work(job)
			}
		})
	}
	go func() {
		wg.Wait()
		close(results)
	}()

	sum := 0
	for result := range results {
		sum += result
	}

	return sum
}
```
