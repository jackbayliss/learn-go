# Project: a job queue

Time to build `php artisan queue:work`. Yours will have several workers, retry what fails, and shut down without losing anything halfway.

```go
queue := NewQueue(3)
queue.Push(Job{Name: "welcome email", Run: sendEmail})

failed := queue.Work(ctx, 5)
```

It uses everything in this part: goroutines, a channel, a mutex and a context.

## The pieces

A job is a name and a function. The function gets a context, and gives back an error if it didn't work:

```go
type Job struct {
	Name string
	Run  func(ctx context.Context) error
}
```

Look at that second field. It's a function, kept in a struct.

```quiz
Five goroutines all read from one channel of jobs. How many of them get each job?

- [x] Exactly one
- [ ] All five
- [ ] It depends how fast they are
> A value goes to one receiver. That's what makes a channel a good queue.
```

## Failing without dying

One bad job mustn't take down the worker. So a panic in a job has to become an ordinary error. You wrote `Safely` in the defer lesson, and this is the same thing.

Finish `run` so the worker survives:

```go try
package main

import "fmt"

func run(job func()) (err error) {
	job()

	return nil
}

func main() {
	fmt.Println(run(func() {}))
	fmt.Println(run(func() { panic("no such template") }))
	fmt.Println("still working")
}
```

```want
<nil>
panic: no such template
still working
```

```go answer
package main

import "fmt"

func run(job func()) (err error) {
	defer func() {
		if problem := recover(); problem != nil {
			err = fmt.Errorf("panic: %v", problem)
		}
	}()

	job()

	return nil
}

func main() {
	fmt.Println(run(func() {}))
	fmt.Println(run(func() { panic("no such template") }))
	fmt.Println("still working")
}
```

## Stopping nicely

When you deploy, the worker is told to stop. It should finish the job it's on, take no more, and go home.

```quiz
A queue worker's context is cancelled while it's halfway through a job. What should it do?

- [ ] Return at once
- [x] Let that job finish, and not start another
- [ ] Finish every job left in the queue
> Returning early leaves a job half done. go-framework runs each job with `context.WithoutCancel(ctx)`, so that a stop doesn't reach into a job that's already running.
```

## Your turn

**`NewQueue(tries int) *Queue`** makes a queue that gives each job up to `tries` goes.

**`(q *Queue) Push(job Job)`** adds a job. It's safe to call from many goroutines.

**`(q *Queue) Work(ctx context.Context, workers int) map[string]error`** runs everything that was pushed, with that many workers at once. It returns once they've finished.

- A job that returns an error, or panics, is tried again until it runs out of goes.
- The map holds each job that never worked, by name, with its **last** error. If they all worked, it's empty.
- Once `ctx` is cancelled, no more jobs start. Any that are running finish first.

Take it one test at a time. They're in a sensible order.

```hint
The struct needs `mu sync.Mutex`, `jobs []Job` and `tries int`. `Push` locks and appends.
```

```hint
In `Work`, make a channel with room for every job, send them all, and close it. Then start the workers with `wg.Go`, each doing `for job := range jobs`. Start the loop body with `if ctx.Err() != nil { return }`.
```

```hint
Write a helper, `attempt(ctx, job) (err error)`, that recovers from panics. Call it up to `q.tries` times, and stop when it gives nil.
```

```hint
Several workers write to the `failed` map, so it needs a lock around it. A second `sync.Mutex`, declared inside `Work`, will do.
```

```go starter
package exercise

import "context"

// Job is some work to do later.
type Job struct {
	Name string
	Run  func(ctx context.Context) error
}

// Queue holds jobs until something works through them.
type Queue struct {
}

// NewQueue returns an empty queue that gives each job up to tries goes.

// Push adds a job.

// Work runs every job, with workers of them at once. It returns the jobs that
// never succeeded, with the last error from each.
```

```go test
package exercise

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"
)

// counter keeps track of how many jobs are running, safely.
type counter struct {
	mu                sync.Mutex
	now, most, number int
}

func (c *counter) start() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.now++
	c.number++
	c.most = max(c.most, c.now)
}

func (c *counter) stop() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.now--
}

func TestEveryJobRuns(t *testing.T) {
	queue, jobs := NewQueue(1), &counter{}
	for i := range 10 {
		queue.Push(Job{Name: fmt.Sprint(i), Run: func(context.Context) error { jobs.start(); return nil }})
	}
	if failed := queue.Work(t.Context(), 3); jobs.number != 10 || len(failed) != 0 {
		t.Errorf("%d of 10 jobs ran, and %v failed", jobs.number, failed)
	}
}

func TestWorkersShareTheJobs(t *testing.T) {
	queue, jobs := NewQueue(1), &counter{}
	for i := range 12 {
		queue.Push(Job{Name: fmt.Sprint(i), Run: func(context.Context) error {
			jobs.start()
			defer jobs.stop()
			time.Sleep(20 * time.Millisecond)

			return nil
		}})
	}
	if queue.Work(t.Context(), 4); jobs.most != 4 {
		t.Errorf("%d jobs ran at once, but there are 4 workers", jobs.most)
	}
}

func TestAFailingJobIsTriedAgain(t *testing.T) {
	queue, goes := NewQueue(3), 0
	queue.Push(Job{Name: "flaky", Run: func(context.Context) error {
		if goes++; goes < 3 {
			return errors.New("not yet")
		}

		return nil
	}})
	if failed := queue.Work(t.Context(), 1); goes != 3 || len(failed) != 0 {
		t.Errorf("it had %d goes and %v failed, but the third go works", goes, failed)
	}
}

func TestAJobThatNeverWorks(t *testing.T) {
	queue, goes := NewQueue(2), 0
	queue.Push(Job{Name: "broken", Run: func(context.Context) error { goes++; return fmt.Errorf("failure %d", goes) }})
	queue.Push(Job{Name: "fine", Run: func(context.Context) error { return nil }})
	failed := queue.Work(t.Context(), 1)
	if goes != 2 || len(failed) != 1 || failed["broken"] == nil || failed["broken"].Error() != "failure 2" {
		t.Errorf("after %d goes the failures are %v, but it should be just broken, with %q", goes, failed, "failure 2")
	}
}

func TestAPanicIsJustAFailure(t *testing.T) {
	queue := NewQueue(1)
	queue.Push(Job{Name: "bug", Run: func(context.Context) error { panic("no such template") }})
	if failed := queue.Work(t.Context(), 1); failed["bug"] == nil || !strings.Contains(failed["bug"].Error(), "no such template") {
		t.Errorf("the failures are %v, but bug should be there with what it said", failed)
	}
}

func TestStoppingFinishesTheCurrentJob(t *testing.T) {
	queue := NewQueue(1)
	ctx, cancel := context.WithCancel(t.Context())
	started, finished := 0, 0
	for i := range 5 {
		queue.Push(Job{Name: fmt.Sprint(i), Run: func(context.Context) error {
			started++
			cancel()
			time.Sleep(20 * time.Millisecond)
			finished++

			return nil
		}})
	}
	if queue.Work(ctx, 1); started != 1 || finished != 1 {
		t.Errorf("after a stop, %d jobs started and %d finished, but it should be the first one only", started, finished)
	}
}

func TestPushFromManyGoroutines(t *testing.T) {
	queue, jobs := NewQueue(1), &counter{}

	var wg sync.WaitGroup
	for i := range 100 {
		wg.Go(func() {
			queue.Push(Job{Name: fmt.Sprint(i), Run: func(context.Context) error { jobs.start(); return nil }})
		})
	}
	wg.Wait()
	if queue.Work(t.Context(), 8); jobs.number != 100 {
		t.Errorf("%d of 100 jobs ran. Does Push lock?", jobs.number)
	}
}
```

```go solution
package exercise

import (
	"context"
	"fmt"
	"sync"
)

// Job is some work to do later.
type Job struct {
	Name string
	Run  func(ctx context.Context) error
}

// Queue holds jobs until something works through them.
type Queue struct {
	tries int

	mu   sync.Mutex
	jobs []Job
}

// NewQueue returns an empty queue that gives each job up to tries goes.
func NewQueue(tries int) *Queue {
	return &Queue{tries: tries}
}

// Push adds a job.
func (q *Queue) Push(job Job) {
	q.mu.Lock()
	defer q.mu.Unlock()

	q.jobs = append(q.jobs, job)
}

// take empties the queue and returns what was in it.
func (q *Queue) take() []Job {
	q.mu.Lock()
	defer q.mu.Unlock()

	jobs := q.jobs
	q.jobs = nil

	return jobs
}

// Work runs every job, with workers of them at once. It returns the jobs that
// never succeeded, with the last error from each.
func (q *Queue) Work(ctx context.Context, workers int) map[string]error {
	waiting := q.take()
	jobs := make(chan Job, len(waiting))
	for _, job := range waiting {
		jobs <- job
	}
	close(jobs)

	var mu sync.Mutex
	failed := map[string]error{}

	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for job := range jobs {
				if ctx.Err() != nil {
					return
				}
				if err := q.run(ctx, job); err != nil {
					mu.Lock()
					failed[job.Name] = err
					mu.Unlock()
				}
			}
		})
	}
	wg.Wait()

	return failed
}

// run gives job all its goes, and returns the last error if none of them
// worked.
func (q *Queue) run(ctx context.Context, job Job) error {
	var err error
	for range q.tries {
		if err = attempt(context.WithoutCancel(ctx), job); err == nil {
			return nil
		}
	}

	return err
}

// attempt runs job once, and turns a panic into an error.
func attempt(ctx context.Context, job Job) (err error) {
	defer func() {
		if problem := recover(); problem != nil {
			err = fmt.Errorf("panic: %v", problem)
		}
	}()

	return job.Run(ctx)
}
```
