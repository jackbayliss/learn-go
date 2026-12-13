# Maps

A map is the other half of a PHP array: keys and values.

```php
$ages = ["Ann" => 31, "Bob" => 45];
$ages["Cat"] = 28;
unset($ages["Bob"]);
echo $ages["Ann"];
```

```go
ages := map[string]int{"Ann": 31, "Bob": 45}
ages["Cat"] = 28
delete(ages, "Bob")
fmt.Println(ages["Ann"])
```

`map[string]int` reads as "a map from strings to ints". The key type is in the brackets, and the value type comes after.

```quiz
Which type holds prices (decimals) by product name?

- [x] `map[string]float64`
- [ ] `map[float64]string`
- [ ] `[]string{float64}`
> Keys go in the brackets. You look up by name, so `string` is the key.
```

## Asking for a key that isn't there

```go run
package main

import "fmt"

func main() {
	ages := map[string]int{"Ann": 31}

	fmt.Println(ages["Ann"])
	fmt.Println(ages["Zed"])
}
```

No error and no null. You get the zero value, which is `0` for an int.

So is Zed missing, or a newborn? To find out, ask for a second value:

```go run
package main

import "fmt"

func main() {
	ages := map[string]int{"Ann": 31}

	if age, ok := ages["Zed"]; ok {
		fmt.Println("Zed is", age)
	} else {
		fmt.Println("No Zed in here")
	}
}
```

People call this **comma ok**. It's Go's `isset`, and it's the same `if` with a semicolon you met earlier. go-framework does this kind of check on nearly a thousand lines.

```quiz
`stock := map[string]int{"pens": 0}`. What does `n, ok := stock["pens"]` give?

- [x] `0` and `true`
- [ ] `0` and `false`
- [ ] It panics
> "pens" is in the map, so `ok` is true. Its value just happens to be 0.
```

## An empty map needs making

An empty slice worked straight away. A map doesn't. Run this:

```go run
package main

import "fmt"

func main() {
	var ages map[string]int
	ages["Ann"] = 31
	fmt.Println(ages)
}
```

Reading from a `nil` map is fine, but writing to one panics. Change the first line to `ages := map[string]int{}` and run it again. You may also see `make(map[string]int)`, which does the same.

## Looping, in no order at all

PHP keeps the order you added things. **Go doesn't.** It deliberately mixes it up, so nobody relies on it.

```go run
package main

import (
	"fmt"
	"maps"
	"slices"
)

func main() {
	ages := map[string]int{"Ann": 31, "Bob": 45, "Cat": 28}

	for name, age := range ages {
		fmt.Println(name, age)
	}

	fmt.Println("Sorted:", slices.Sorted(maps.Keys(ages)))
}
```

Run it a few times and watch the order change. When order matters, sort the keys as the last line does.

## Your turn

Write `Count`, which counts how many times each word appears.

For `"go", "php", "go"` it returns a map where `go` is 2 and `php` is 1.

```hint
Make the map first: `counts := map[string]int{}`. Then loop over the words and return the map at the end.
```

```hint
A missing key gives 0, so you don't need to check for it. `counts[word]++` adds one, even the first time.
```

```go starter
package exercise

// Count returns how many times each word appears.
func Count(words []string) map[string]int {
	return nil
}
```

```go test
package exercise

import (
	"maps"
	"testing"
)

func TestCountsEachWord(t *testing.T) {
	want := map[string]int{"go": 2, "php": 1}
	if got := Count([]string{"go", "php", "go"}); !maps.Equal(got, want) {
		t.Errorf("Count of go, php, go gave %v, but it should give %v", got, want)
	}
}

func TestCountOfNothing(t *testing.T) {
	if got := Count(nil); got == nil || len(got) != 0 {
		t.Errorf("Count of no words gave %#v, but it should give an empty map that isn't nil", got)
	}
}
```

```go solution
package exercise

// Count returns how many times each word appears.
func Count(words []string) map[string]int {
	counts := map[string]int{}
	for _, word := range words {
		counts[word]++
	}

	return counts
}
```
