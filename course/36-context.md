# Context

`ctx context.Context` is the first argument of a huge number of functions in go-framework. It's on about 1,800 lines. Here's what it's for.

Someone opens a slow report, gets bored and closes the tab. Your server should stop working on it. A **context** carries that message: "stop, nobody needs this any more".

```go
func (s *Store) Posts(ctx context.Context) ([]Post, error)
```

Read it as: "fetch the posts, and give up if `ctx` says so."

## Cancelling

```go run
package main

import (
	"context"
	"fmt"
	"time"
)

func report(ctx context.Context) error {
	for page := range 10 {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(100 * time.Millisecond):
			fmt.Println("page", page)
		}
	}

	return nil
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 350*time.Millisecond)
	defer cancel()

	fmt.Println(report(ctx))
}
```

| Code | Meaning |
| --- | --- |
| `context.Background()` | An empty one, to start from |
| `context.WithTimeout(ctx, d)` | A new one that cancels itself after `d` |
| `context.WithCancel(ctx)` | A new one that you cancel by calling `cancel()` |
| `ctx.Done()` | A channel that closes when it's cancelled |
| `ctx.Err()` | Why: "context canceled" or "context deadline exceeded" |

Always `defer cancel()`. It tidies up, even when the work finished in time.

```quiz
Does cancelling a context stop a goroutine by force?

- [ ] Yes, straight away
- [x] No, the code has to check `ctx` and stop itself
- [ ] Only when there's a timeout
> It's a polite message, not a kill. Code that never looks at `ctx` carries on regardless.
```

## Handing it down

You rarely check a context yourself. You pass it on, and the database, the HTTP client and the queue all check it for you:

```tap
func Show(ctx context.Context, id int) (*Post, error) {
	return model.Find[Post](ctx, id)
}
---
ctx => The context. It's always the first argument, and always called `ctx`.
context.Context => Its type, from the `context` package.
*Post, error => What comes back. The error says if it was cancelled.
(ctx, id) => Passes the same context on, so cancelling it reaches the database.
---
Which part makes sure a cancelled request stops the query? => (ctx, id)
```

They form a family. Cancel one, and every context made from it is cancelled too:

```go guess
package main

import (
	"context"
	"fmt"
)

func main() {
	parent, cancel := context.WithCancel(context.Background())
	child, stop := context.WithCancel(parent)
	defer stop()

	fmt.Println(child.Err())
	cancel()
	fmt.Println(child.Err())
}
```

```want
<nil>
context canceled
```

Fix this one. `load` was given a context, but it makes its own, so the cancel never reaches `fetch`.

```go try
package main

import (
	"context"
	"fmt"
)

func fetch(ctx context.Context) string {
	if ctx.Err() != nil {
		return "stopped"
	}

	return "fetched everything for nobody"
}

func load(ctx context.Context) string {
	return fetch(context.Background())
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	fmt.Println(load(ctx))
}
```

```want
stopped
```

```go answer
package main

import (
	"context"
	"fmt"
)

func fetch(ctx context.Context) string {
	if ctx.Err() != nil {
		return "stopped"
	}

	return "fetched everything for nobody"
}

func load(ctx context.Context) string {
	return fetch(ctx)
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	fmt.Println(load(ctx))
}
```

## Carrying things along

A context can also hold a value, which follows the request around:

```go run
package main

import (
	"context"
	"fmt"
)

type userKey struct{}

func WithUser(ctx context.Context, name string) context.Context {
	return context.WithValue(ctx, userKey{}, name)
}

func User(ctx context.Context) (string, bool) {
	name, ok := ctx.Value(userKey{}).(string)

	return name, ok
}

func main() {
	ctx := WithUser(context.Background(), "Gizmo")

	fmt.Println(User(ctx))
	fmt.Println(User(context.Background()))
}
```

The key is a private type, so no other package can use the same one by accident. You already know every part of `ctx.Value(userKey{}).(string)`: a lookup that gives an `any`, and then a type assertion.

go-framework does this with keys such as `captureKey{}`.

```quiz
What belongs in a context's values?

- [ ] Any argument you're tired of passing
- [x] Things about this one request, such as the user or a trace id
- [ ] Your app's settings
> Nothing in a function's first line tells you what it expects in there. So use it for the request's own details, and pass the rest as ordinary arguments.
```

## Your turn

1. `Sleep(ctx context.Context, wait time.Duration) error` waits, then returns nil. If `ctx` is cancelled first, it stops at once and returns `ctx.Err()`.
2. `Retry(ctx context.Context, attempts int, wait time.Duration, work func(context.Context) error) error` calls `work` until it returns nil.
   - It sleeps for `wait` between goes, but not after the last one.
   - If every go fails, it returns the last error.
   - If `ctx` is cancelled while it waits, it stops and returns `ctx.Err()`.

It's Laravel's `retry()`, with a stop button.

```hint
`Sleep` is one `select` with two cases: `<-ctx.Done()` and `<-time.After(wait)`.
```

```hint
In `Retry`, declare `var err error` before the loop. Each turn after the first starts by calling `Sleep(ctx, wait)`, and returns if that gives an error.
```

```go starter
package exercise

import (
	"context"
	"time"
)

// Sleep waits, unless ctx is cancelled first.
func Sleep(ctx context.Context, wait time.Duration) error {
	time.Sleep(wait)

	return nil
}

// Retry calls work until it succeeds, up to attempts times.
func Retry(ctx context.Context, attempts int, wait time.Duration, work func(context.Context) error) error {
	return work(ctx)
}
```

```go test
package exercise

import (
	"context"
	"errors"
	"testing"
	"time"
)

var errBusy = errors.New("busy")

func TestSleepWaits(t *testing.T) {
	start := time.Now()
	if err := Sleep(t.Context(), 50*time.Millisecond); err != nil || time.Since(start) < 45*time.Millisecond {
		t.Errorf("Sleep gave the error %v after %s, but it should give nil after 50ms", err, time.Since(start).Round(time.Millisecond))
	}
}

func TestSleepStopsWhenCancelled(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Millisecond)
	defer cancel()

	start := time.Now()
	if err := Sleep(ctx, 2*time.Second); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("Sleep gave the error %v, but it should give ctx.Err()", err)
	}
	if took := time.Since(start); took > time.Second {
		t.Errorf("Sleep carried on for %s after it was cancelled", took.Round(time.Millisecond))
	}
}

func TestRetryUntilItWorks(t *testing.T) {
	goes := 0
	err := Retry(t.Context(), 5, time.Millisecond, func(context.Context) error {
		if goes++; goes < 3 {
			return errBusy
		}

		return nil
	})
	if err != nil || goes != 3 {
		t.Errorf("Retry gave the error %v after %d goes, but the third go works", err, goes)
	}
}

func TestRetryGivesUp(t *testing.T) {
	goes, start := 0, time.Now()
	err := Retry(t.Context(), 3, 200*time.Millisecond, func(context.Context) error { goes++; return errBusy })
	if err != errBusy || goes != 3 {
		t.Errorf("Retry gave the error %v after %d goes, but it should give %v after 3", err, goes, errBusy)
	}
	if took := time.Since(start); took < 390*time.Millisecond || took > 590*time.Millisecond {
		t.Errorf("3 goes took %s, but there are two waits of 200ms between them", took.Round(time.Millisecond))
	}
}

func TestRetryStopsWhenCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	goes := 0
	err := Retry(ctx, 5, 2*time.Second, func(context.Context) error { goes++; cancel(); return errBusy })
	if !errors.Is(err, context.Canceled) || goes != 1 {
		t.Errorf("Retry gave the error %v after %d goes, but it was cancelled after the first", err, goes)
	}
}
```

```go solution
package exercise

import (
	"context"
	"time"
)

// Sleep waits, unless ctx is cancelled first.
func Sleep(ctx context.Context, wait time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(wait):
		return nil
	}
}

// Retry calls work until it succeeds, up to attempts times.
func Retry(ctx context.Context, attempts int, wait time.Duration, work func(context.Context) error) error {
	var err error
	for attempt := range attempts {
		if attempt > 0 {
			if err := Sleep(ctx, wait); err != nil {
				return err
			}
		}
		if err = work(ctx); err == nil {
			return nil
		}
	}

	return err
}
```
