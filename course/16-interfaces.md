# Interfaces

An interface is a list of methods, as in PHP. The difference is that **nobody says `implements`**.

```php
interface Sender
{
    public function send(string $message): string;
}

class Email implements Sender
{
    public function send(string $message): string
    {
        return "Email: " . $message;
    }
}
```

```go
type Sender interface {
	Send(message string) string
}

type Email struct{}

func (e Email) Send(message string) string {
	return "Email: " + message
}
```

`Email` has a `Send` method with the right shape, so it **is** a `Sender`. Nothing declares it. Go checks when you use it.

This is why you couldn't find "the Precognitive interface". In Go code, the link between a type and an interface is never written down.

## Using one

```go run
package main

import "fmt"

type Sender interface {
	Send(message string) string
}

type Email struct{}

func (e Email) Send(message string) string { return "Email: " + message }

type Text struct{ Number string }

func (t Text) Send(message string) string { return "Text to " + t.Number + ": " + message }

func notify(sender Sender) {
	fmt.Println(sender.Send("Your order shipped"))
}

func main() {
	notify(Email{})
	notify(Text{Number: "07700 900123"})
}
```

`notify` neither knows nor cares what it's given, as long as it can `Send`.

```quiz
You write a type `Slack` with a method `Send(message string) string`. What else does it need before you can pass it to `notify`?

- [ ] `implements Sender`
- [ ] An import of `Sender`
- [x] Nothing
> Having the method is enough. `Slack` doesn't even need to know that `Sender` exists.
```

## Small is good

Go interfaces are tiny, and often have one method. One of the most famous is built in, and you've already used it:

```go
type Stringer interface {
	String() string
}
```

When you gave `Money` a `String()` method, `fmt` started using it. Now you know how it found out.

## Fit the interface

`Pigeon` should be a `Sender`, but Go says it isn't. Read the error, and give it what it's missing.

```go try
package main

import "fmt"

type Sender interface {
	Send(message string) string
}

type Pigeon struct{}

func (p Pigeon) Fly(message string) string {
	return "Coo: " + message
}

func main() {
	var sender Sender = Pigeon{}
	fmt.Println(sender.Send("Hello"))
}
```

```want
Coo: Hello
```

```go answer
package main

import "fmt"

type Sender interface {
	Send(message string) string
}

type Pigeon struct{}

func (p Pigeon) Send(message string) string {
	return "Coo: " + message
}

func main() {
	var sender Sender = Pigeon{}
	fmt.Println(sender.Send("Hello"))
}
```

## The pointer trap

If the method has a `*` receiver, only a **pointer** fits the interface. This won't compile. Add one character to fix it.

```go try
package main

import "fmt"

type Sender interface {
	Send(message string) string
}

type Email struct {
	sent int
}

func (e *Email) Send(message string) string {
	e.sent++

	return fmt.Sprintf("Email %d: %s", e.sent, message)
}

func main() {
	var sender Sender = Email{}
	fmt.Println(sender.Send("Hello"))
}
```

```want
Email 1: Hello
```

```go answer
package main

import "fmt"

type Sender interface {
	Send(message string) string
}

type Email struct {
	sent int
}

func (e *Email) Send(message string) string {
	e.sent++

	return fmt.Sprintf("Email %d: %s", e.sent, message)
}

func main() {
	var sender Sender = &Email{}
	fmt.Println(sender.Send("Hello"))
}
```

## Spot it in go-framework

Here is the whole middleware system, from `web/web.go`:

```go
type Middleware interface {
	Handle(r *Request, next Next) *Response
}
```

```tap
type Middleware interface {
	Handle(r *Request, next Next) *Response
}
---
type Middleware => A new type, called `Middleware`.
interface => It's a list of methods, not data.
Handle => The one method you need to have.
r *Request => It has to take a request...
next Next => ...and the next step in the chain, like `$next` in Laravel.
*Response => It has to give back a response.
---
What must your type have to be a `Middleware`? => Handle
Which part is Laravel's `$next`? => next Next
```

And here's a type from `web/precognition.go`:

```go
type HandlePrecognitiveRequests struct{}

func (HandlePrecognitiveRequests) Handle(r *Request, next Next) *Response {
```

```quiz
`Middleware` needs `Handle(r *Request, next Next) *Response`. `HandlePrecognitiveRequests` has a method just like that. Is it a `Middleware`?

- [x] Yes, because it has a `Handle` method with the same shape
- [ ] No, nothing says so
- [ ] Only if it embeds `Middleware`
> Same name, same inputs, same output. That's the whole test. It has no receiver name because it never uses one.
```

## Your turn

Build a little payment system:

1. An interface `Gateway` with one method: `Charge(pence int) bool`. It says whether the payment worked.
2. A type `Card` with an int field `Limit`. It can be charged anything up to and including its limit.
3. A type `Voucher` with an int field `Balance`. Charging it **takes the money off**, but only if there's enough.
4. `Pay(gateways []Gateway, pence int) bool` tries each one in order and stops at the first that works.

```hint
`Card` never changes, so `func (c Card) Charge(pence int) bool` is fine, and its body is one line.
```

```hint
`Voucher` changes its balance, so it needs `func (v *Voucher) Charge(pence int) bool`. If there isn't enough, return false before taking anything off.
```

```go starter
package exercise

// Gateway takes payments.

// Card pays anything up to its limit.

// Voucher pays from its balance until it runs out.

// Pay charges the first gateway that accepts the payment.
```

```go test
package exercise

import "testing"

// refuses is a Gateway made only for these tests. It never mentions Gateway,
// because it doesn't have to.
type refuses struct{ asked int }

func (r *refuses) Charge(pence int) bool {
	r.asked++

	return false
}

func TestCardUpToItsLimit(t *testing.T) {
	card := Card{Limit: 1000}
	if !card.Charge(1000) {
		t.Error("a card with a limit of 1000 refused 1000")
	}
	if card.Charge(1001) {
		t.Error("a card with a limit of 1000 accepted 1001")
	}
}

func TestVoucherRunsOut(t *testing.T) {
	voucher := &Voucher{Balance: 500}
	if !voucher.Charge(300) || voucher.Balance != 200 {
		t.Errorf("after charging 300 of 500 the balance is %d, but it should be 200", voucher.Balance)
	}
	if voucher.Charge(300) || voucher.Balance != 200 {
		t.Errorf("a voucher with 200 left should refuse 300 and keep its 200, but it has %d", voucher.Balance)
	}
}

func TestPayUsesTheFirstThatWorks(t *testing.T) {
	first, last := &refuses{}, &refuses{}
	voucher := &Voucher{Balance: 500}
	if !Pay([]Gateway{first, voucher, last}, 400) {
		t.Error("Pay gave false, but the voucher could have paid")
	}
	if first.asked != 1 || voucher.Balance != 100 || last.asked != 0 {
		t.Errorf("Pay should ask the first, charge the voucher and stop, but first was asked %d times, the voucher has %d, and the last was asked %d times", first.asked, voucher.Balance, last.asked)
	}
}

func TestPayWhenNothingWorks(t *testing.T) {
	if Pay([]Gateway{&refuses{}, Card{Limit: 10}}, 400) {
		t.Error("Pay gave true, but nothing could pay")
	}
}
```

```go solution
package exercise

// Gateway takes payments.
type Gateway interface {
	Charge(pence int) bool
}

// Card pays anything up to its limit.
type Card struct {
	Limit int
}

// Charge reports whether the card could pay.
func (c Card) Charge(pence int) bool {
	return pence <= c.Limit
}

// Voucher pays from its balance until it runs out.
type Voucher struct {
	Balance int
}

// Charge takes pence off the balance, if there's enough.
func (v *Voucher) Charge(pence int) bool {
	if pence > v.Balance {
		return false
	}
	v.Balance -= pence

	return true
}

// Pay charges the first gateway that accepts the payment.
func Pay(gateways []Gateway, pence int) bool {
	for _, gateway := range gateways {
		if gateway.Charge(pence) {
			return true
		}
	}

	return false
}
```
