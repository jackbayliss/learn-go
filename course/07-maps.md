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

```go guess
package main

import "fmt"

func main() {
	ages := map[string]int{"Ann": 31}

	fmt.Println(ages["Ann"])
	fmt.Println(ages["Zed"])
}
```

```want
31
0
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

```tap
if age, ok := ages["Zed"]; ok {
---
if => An ordinary `if`.
age, ok => Two new variables. `age` is the value, and `ok` says whether it was there.
:= => Makes both of them.
ages["Zed"] => Looks up "Zed" in the map.
; => Setup on the left, question on the right.
ok => The question: was it there?
---
Which part decides whether the block runs? => ok
Which part looks in the map? => ages["Zed"]
```

People call this **comma ok**. It's Go's `isset`, and it's the same `if` with a semicolon you met earlier. go-framework does this kind of check on nearly a thousand lines.

```quiz
`stock := map[string]int{"pens": 0}`. What does `n, ok := stock["pens"]` give?

- [x] `0` and `true`
- [ ] `0` and `false`
- [ ] It panics
> "pens" is in the map, so `ok` is true. Its value just happens to be 0.
```

This says cake costs 0, which is wrong: there isn't any. Water really is free, though. Use comma ok to tell them apart.

```go try
package main

import "fmt"

func show(prices map[string]int, item string) {
	fmt.Println(item, "costs", prices[item])
}

func main() {
	prices := map[string]int{"tea": 3, "water": 0}

	show(prices, "tea")
	show(prices, "water")
	show(prices, "cake")
}
```

```want
tea costs 3
water costs 0
no cake today
```

```go answer
package main

import "fmt"

func show(prices map[string]int, item string) {
	if price, ok := prices[item]; ok {
		fmt.Println(item, "costs", price)
	} else {
		fmt.Println("no", item, "today")
	}
}

func main() {
	prices := map[string]int{"tea": 3, "water": 0}

	show(prices, "tea")
	show(prices, "water")
	show(prices, "cake")
}
```

Put this one together. It looks up two people, and only one is there:

```go order
package main

import "fmt"

func main() {
	ages := map[string]int{"Ann": 31}
	for _, name := range []string{"Ann", "Zed"} {
		age, ok := ages[name]
		if !ok {
			fmt.Println("No", name)
			continue
		}
		fmt.Println(name, age)
	}
}
```

```want
Ann 31
No Zed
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

## Put it in order

Print each name and score in alphabetical order, every time. You need to loop over the sorted keys instead of the map.

```go try
package main

import "fmt"

func main() {
	scores := map[string]int{"Cat": 7, "Ann": 9, "Bob": 4}

	for name, score := range scores {
		fmt.Println(name, score)
	}
}
```

```want
Ann 9
Bob 4
Cat 7
```

```go answer
package main

import (
	"fmt"
	"maps"
	"slices"
)

func main() {
	scores := map[string]int{"Cat": 7, "Ann": 9, "Bob": 4}

	for _, name := range slices.Sorted(maps.Keys(scores)) {
		fmt.Println(name, scores[name])
	}
}
```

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
