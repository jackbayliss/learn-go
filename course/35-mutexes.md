# Mutexes

In PHP, each request has its own memory. Nothing you put in a variable can be touched by somebody else's request.

In Go, **every request shares the same program**. Two goroutines can change the same variable at the same moment, and then strange things happen.

Three people each take out £10:

```go guess
package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	balance := 100

	var wg sync.WaitGroup
	for range 3 {
		wg.Go(func() {
			seen := balance
			time.Sleep(100 * time.Millisecond) // something slow
			balance = seen - 10
		})
	}
	wg.Wait()

	fmt.Println(balance)
}
```

```want
90
```

The bank only noticed one of them. It's called a **race**. Watch it happen with two people:

```go trace
package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	balance := 100

	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() {
			seen := balance
			time.Sleep(100 * time.Millisecond)
			balance = seen - 10
		})
	}
	wg.Wait()

	fmt.Println(balance)
}
```

```steps
balance := 100 => One balance, shared by everyone.
shared balance = 100

seen := balance => Ann looks at the balance.
shared balance = 100
Ann seen = 100

seen := balance => So does Bob, before Ann has changed it.
shared balance = 100
Ann seen = 100
Bob seen = 100

balance = seen - 10 => Ann saves 100 - 10.
shared balance = 90
Ann seen = 100
Bob seen = 100

balance = seen - 10 => Bob also saves 100 - 10. Ann's withdrawal is lost.
shared balance = 90
Bob seen = 100

fmt.Println => Two withdrawals, and only £10 gone.
shared balance = 90
prints 90
```

Even `balance -= 10` has this problem. It looks like one step, but it's three: read, subtract, write.

## One at a time

A **mutex** is a lock on the bathroom door. Whoever locks it goes in, and everyone else waits outside.

```go run
package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	var mu sync.Mutex
	balance := 100

	var wg sync.WaitGroup
	for range 3 {
		wg.Go(func() {
			mu.Lock()
			defer mu.Unlock()

			seen := balance
			time.Sleep(10 * time.Millisecond)
			balance = seen - 10
		})
	}
	wg.Wait()

	fmt.Println(balance)
}
```

`mu` is short for "mutual exclusion", and it's what everyone calls it. Its zero value is an unlocked lock, so you never have to set one up.

Put `defer mu.Unlock()` on the very next line. Then it's unlocked whichever way you leave, even after a panic.

```quiz
One function locks a mutex, and returns early without unlocking it. What happens to the next goroutine that wants it?

- [x] It waits forever
- [ ] It gets in after a while
- [ ] Go unlocks it when the function ends
> Go never unlocks it for you. That's why `defer` goes straight after `Lock`.
```

## Where the lock lives

Put the mutex in the struct, next to what it guards:

```go
type MemoryStore struct {
	mu     sync.Mutex
	values map[string]entry
	locks  map[string]entry
}
```

That's go-framework's in-memory cache, from `cache/memory.go`. By habit, the lock goes directly above the fields it protects. Every method that touches them locks first.

Maps need this more than anything. Two goroutines writing to one map doesn't just give a wrong answer. It can **crash the whole program**.

```quiz
`func (c Counter) Add()` locks `c.mu`, then adds one. The receiver has no `*`. What's wrong?

- [ ] Nothing
- [x] It copies the lock, so each call has a lock of its own
- [ ] A mutex can't be in a struct
> Everyone gets their own bathroom door. A type with a mutex in it always needs pointer receivers.
```

Make this counter safe. It needs a mutex in the struct, and a lock in `Hit`.

```go try
package main

import (
	"fmt"
	"sync"
	"time"
)

type Counter struct {
	hits int
}

func (c *Counter) Hit() {
	seen := c.hits
	time.Sleep(time.Millisecond)
	c.hits = seen + 1
}

func main() {
	counter := &Counter{}

	var wg sync.WaitGroup
	for range 20 {
		wg.Go(counter.Hit)
	}
	wg.Wait()

	fmt.Println(counter.hits)
}
```

```want
20
```

```go answer
package main

import (
	"fmt"
	"sync"
	"time"
)

type Counter struct {
	mu   sync.Mutex
	hits int
}

func (c *Counter) Hit() {
	c.mu.Lock()
	defer c.mu.Unlock()

	seen := c.hits
	time.Sleep(time.Millisecond)
	c.hits = seen + 1
}

func main() {
	counter := &Counter{}

	var wg sync.WaitGroup
	for range 20 {
		wg.Go(counter.Hit)
	}
	wg.Wait()

	fmt.Println(counter.hits)
}
```

## Channel or mutex?

| Use | When |
| --- | --- |
| A channel | You're **handing something over**, such as a job or a result |
| A mutex | Several goroutines **use the same thing**, such as a cache |

Both are good Go. go-framework has about 60 mutexes.

There are relatives you'll come across:

- `sync.RWMutex` lets many readers in at once, but only one writer.
- `sync.Once` runs something a single time, however many ask.
- `sync/atomic` does simple counting without a lock.

Races are hard to see by reading, so Go can look for you. Projects run their tests with `go test -race`, which watches for two goroutines touching the same thing and points at both lines.

```quiz
Which of these needs a mutex?

- [ ] A variable made inside a handler and only used there
- [x] A map on a struct that every request uses
- [ ] A constant
> Ask who else can reach it. If every request shares it and any of them changes it, lock it.
```

## Your turn

Build a cache that's safe to share, with Laravel's `remember`.

1. `NewCache() *Cache`
2. `Get(key string) (string, bool)`
3. `Put(key string, value string)`
4. `Remember(key string, create func() string) string` returns the saved value. If there isn't one, it calls `create`, saves the answer and returns it.

`create` is slow, so it must run **once** per key, even when twenty goroutines ask at the same moment.

Watch out for one trap: a goroutine that holds the lock and tries to lock it again waits for itself, forever.

```hint
The struct is `mu sync.Mutex` and `values map[string]string`. Every method starts with `c.mu.Lock()` and `defer c.mu.Unlock()`.
```

```hint
`Remember` holds the lock the whole time, including while `create` runs. So it can't call `c.Get` or `c.Put`, since those lock too. Use `c.values` directly.
```

```go starter
package exercise

// Cache keeps values in memory. It's safe to share between goroutines.
type Cache struct {
}

// NewCache returns an empty cache.

// Get returns the value for key, and whether there is one.

// Put saves a value.

// Remember returns the value for key, calling create to make it the first
// time.
```

```go test
package exercise

import (
	"strconv"
	"sync"
	"testing"
	"time"
)

func TestPutAndGet(t *testing.T) {
	cache := NewCache()
	cache.Put("name", "Gizmo")
	if got, ok := cache.Get("name"); got != "Gizmo" || !ok {
		t.Errorf("Get gave %q, %t, but it should give %q, true", got, ok, "Gizmo")
	}
	if got, ok := cache.Get("age"); got != "" || ok {
		t.Errorf("Get of a missing key gave %q, %t, but it should give %q, false", got, ok, "")
	}
}

func TestRememberSavesTheAnswer(t *testing.T) {
	cache, calls := NewCache(), 0
	report := func() string { calls++; return "big report" }
	if first, second := cache.Remember("report", report), cache.Remember("report", report); first != "big report" || second != "big report" {
		t.Errorf("Remember gave %q then %q", first, second)
	}
	if calls != 1 {
		t.Errorf("it made the report %d times, but once is enough", calls)
	}
	if got, ok := cache.Get("report"); got != "big report" || !ok {
		t.Errorf("after Remember, Get gave %q, %t", got, ok)
	}
}

func TestManyAtOnceCreateItOnce(t *testing.T) {
	cache := NewCache()
	calls := make(chan bool, 100)

	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			cache.Remember("report", func() string {
				calls <- true
				time.Sleep(20 * time.Millisecond)

				return "big report"
			})
		})
	}
	wg.Wait()
	if len(calls) != 1 {
		t.Errorf("20 goroutines made the report %d times. Does Remember hold the lock while it's created?", len(calls))
	}
}

func TestManyWriters(t *testing.T) {
	cache := NewCache()

	var wg sync.WaitGroup
	for n := range 200 {
		wg.Go(func() { cache.Put(strconv.Itoa(n), "x") })
	}
	wg.Wait()
	for n := range 200 {
		if _, ok := cache.Get(strconv.Itoa(n)); !ok {
			t.Fatalf("key %d is missing after 200 goroutines wrote one each", n)
		}
	}
}
```

```go solution
package exercise

import "sync"

// Cache keeps values in memory. It's safe to share between goroutines.
type Cache struct {
	mu     sync.Mutex
	values map[string]string
}

// NewCache returns an empty cache.
func NewCache() *Cache {
	return &Cache{values: map[string]string{}}
}

// Get returns the value for key, and whether there is one.
func (c *Cache) Get(key string) (string, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	value, ok := c.values[key]

	return value, ok
}

// Put saves a value.
func (c *Cache) Put(key string, value string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.values[key] = value
}

// Remember returns the value for key, calling create to make it the first
// time.
func (c *Cache) Remember(key string, create func() string) string {
	c.mu.Lock()
	defer c.mu.Unlock()

	if value, ok := c.values[key]; ok {
		return value
	}
	c.values[key] = create()

	return c.values[key]
}
```
