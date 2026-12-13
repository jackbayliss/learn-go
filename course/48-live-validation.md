# Live validation

You're filling in a form. You leave the title box, and it tells you straight away that the title is too long. You haven't pressed Save.

Laravel calls this **Precognition**. The clever part is that the rules aren't copied into JavaScript. The browser asks your real handler "what would you say about this?", and the handler answers without saving anything.

It's what `.Precognitive()` turns on, from the end of Part 2. Now you'll build what it does.

## The question

A live check is the same request as the real one, with two more headers:

```tap
POST /posts
Precognition: true
Precognition-Validate-Only: title

{"title": "Hello", "body": ""}
---
POST /posts => The same address as the real form.
Precognition: true => "I'm only asking. Don't save."
Precognition-Validate-Only: title => "And I only want to hear about the title."
{"title": "Hello", "body": ""} => The whole form so far, finished or not.
---
Which part stops it complaining about the empty body? => Precognition-Validate-Only: title
Which part makes it a live check? => Precognition: true
```

## The trick

The handler is an ordinary one. It doesn't know about live checks:

```go
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StorePost]()
	if err != nil {
		return web.Fail(err)
	}

	// save the post
}
```

So if a live check **passes**, what stops it from saving?

```go guess
package main

import (
	"errors"
	"fmt"
)

var errPassed = errors.New("precognitive validation passed")

func validate(title string, live bool) error {
	if title == "" {
		return errors.New("title is required")
	}
	if live {
		return errPassed
	}

	return nil
}

func store(title string, live bool) string {
	if err := validate(title, live); err != nil {
		if errors.Is(err, errPassed) {
			return "204"
		}

		return "422 " + err.Error()
	}

	return "201 saved"
}

func main() {
	fmt.Println(store("", true))
	fmt.Println(store("Hello", true))
	fmt.Println(store("Hello", false))
}
```

```want
422 title is required
204
201 saved
```

`validate` gives back an error **even when everything is fine**. The handler does what it always does with an error: it stops. Then `Fail` recognises that particular error, and answers "all good".

That's the whole feature. An error that means success.

```quiz
A handler sends an email, and then calls `r.Validate`. What happens once its route is precognitive?

- [ ] Nothing changes
- [x] It sends an email every time somebody leaves a box
- [ ] The email waits until the form is saved
> Everything before `Validate` runs on each live check. Validate first, and then do things.
```

```quiz
Somebody sends `Precognition: true` to a route that never turned it on. What would be the worst answer?

- [ ] 400, with a message
- [ ] 404
- [x] Run it as usual, and save the form
> They said they were only asking. go-framework answers 400 with "This route does not support Precognition."
```

## Only the fields they asked for

The header can name several fields, with commas between them. This reports every problem. Make it skip the fields that aren't in `only`:

```go try
package main

import "fmt"

func main() {
	problems := map[string]string{"title": "is required", "body": "is required", "slug": "is taken"}
	only := "title,slug"

	for _, field := range []string{"title", "body", "slug"} {
		fmt.Println(field, problems[field])
	}
}
```

```want
title is required
slug is taken
```

```go answer
package main

import (
	"fmt"
	"slices"
	"strings"
)

func main() {
	problems := map[string]string{"title": "is required", "body": "is required", "slug": "is taken"}
	only := "title,slug"

	for _, field := range []string{"title", "body", "slug"} {
		if !slices.Contains(strings.Split(only, ","), field) {
			continue
		}
		fmt.Println(field, problems[field])
	}
}
```

You'll need to import `slices` and `strings` for that one.

## A form that knows its rules

Yours will look like this. It's a simpler version of go-framework's `Rules` method:

```go
type StorePost struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

func (f *StorePost) Rules() []Field {
	return []Field{
		{Name: "title", Value: f.Title, Rules: []Rule{Required, Max(10)}},
		{Name: "body", Value: f.Body, Rules: []Rule{Required}},
	}
}
```

A `Rule` is a function. It gives back what's wrong, or `""`. `Required` is a rule, and `Max(10)` **makes** one, because a closure remembers the 10.

```quiz
`form.Rules()` reads `f.Title`. So when do you have to call it?

- [ ] Before reading the JSON
- [x] After reading the JSON into the form
- [ ] It doesn't matter
> The values are copied into the list when `Rules` runs. Too early, and every field is still empty.
```

## Your turn

The rules and the errors are written. Three things are missing:

1. **`Validate(form)` on `Request`**
   - Read the JSON body into `form`. If it's broken, return an `*Error` with status 400.
   - Check each field, unless it's a live check and the header names other fields.
   - With problems, return an `*InputError`. Each message reads like `The title field is required.`
   - A live check that passes returns `errPrecognitionPassed`. An ordinary one returns `nil`.
2. **`Fail`** answers `errPrecognitionPassed` with a 204 and the header `Precognition-Success: true`.
3. **`HandlePrecognitiveRequests`** sets `r.precognitive` if the request has `Precognition: true`, and calls `next`. Every response gets `Vary: Precognition`. A live one also gets `Precognition: true`.

`Vary` tells caches that the answer depends on that header, so nobody is given somebody else's live check.

```hint
Do the middleware first, as it's the shortest: `r.precognitive = r.Header.Get("Precognition") == "true"`, then `res := next(r)`, then the headers.
```

```hint
For the fields, write a small method: `func (r *Request) checks(name string) bool`. It's true when `only := r.Header.Get("Precognition-Validate-Only")` is empty, or the request isn't precognitive, or `only` has the name in it.
```

```hint
Collect into `problems := map[string][]string{}`. For each rule, `if problem := rule(field.Value); problem != ""`, append `"The " + field.Name + " field " + problem + "."`. Then `if len(problems) > 0`, return `&InputError{Errors: problems}`.
```

```go starter
package exercise

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strconv"
)

// errPrecognitionPassed stops a handler when a live check finds no problems.
var errPrecognitionPassed = errors.New("precognitive validation passed")

// Request is a request from a browser. It has everything Go's own has.
type Request struct {
	*http.Request

	precognitive bool
}

// Validate reads the request's JSON into form and checks its rules. On a live
// check it always returns an error, so that the handler stops.
func (r *Request) Validate(form Form) error {
	return nil
}

// Fail returns the response for err.
func Fail(err error) *Response {
	return &Response{Status: StatusOf(err), Header: http.Header{}, err: err}
}

// HandlePrecognitiveRequests turns on live validation.
type HandlePrecognitiveRequests struct{}

// Handle marks the live checks, and labels the responses.
func (HandlePrecognitiveRequests) Handle(r *Request, next Next) *Response {
	return next(r)
}

// Form is input that knows its own rules.
type Form interface {
	Rules() []Field
}

// Field is one input and the rules for it.
type Field struct {
	Name  string
	Value string
	Rules []Rule
}

// Rule returns what's wrong with a value, or "".
type Rule func(value string) string

// Required refuses an empty value.
func Required(value string) string {
	if value == "" {
		return "is required"
	}

	return ""
}

// Max returns a rule that refuses more than n characters.
func Max(n int) Rule {
	return func(value string) string {
		if len([]rune(value)) > n {
			return "must not be greater than " + strconv.Itoa(n) + " characters"
		}

		return ""
	}
}

// InputError is what's wrong with a form, under the name of each field.
type InputError struct {
	Errors map[string][]string
}

// Error returns a message for the whole form.
func (e *InputError) Error() string {
	return "The given data was invalid."
}

// StatusCode returns 422.
func (e *InputError) StatusCode() int {
	return http.StatusUnprocessableEntity
}

// render turns err into something that a visitor can read.
func render(err error) *Response {
	status, body := StatusOf(err), map[string]any{"message": "Server Error"}
	if chosen, ok := errors.AsType[HasStatus](err); ok && status < 500 {
		body["message"] = chosen.Error()
	}
	if invalid, ok := errors.AsType[*InputError](err); ok {
		body["errors"] = invalid.Errors
	}

	return JSON(body).WithStatus(status)
}

/* From the last lessons */

// HasStatus is an error that chooses its own status.
type HasStatus interface {
	error
	StatusCode() int
}

// Error is an error with a status, and a message for the visitor.
type Error struct {
	Status  int
	Message string
}

// Error returns the message, or the usual text for the status.
func (e *Error) Error() string {
	return cmp.Or(e.Message, http.StatusText(e.Status))
}

// StatusCode returns the status.
func (e *Error) StatusCode() int {
	return e.Status
}

// StatusOf returns the status that err should be answered with.
func StatusOf(err error) int {
	if chosen, ok := errors.AsType[HasStatus](err); ok {
		return chosen.StatusCode()
	}

	return http.StatusInternalServerError
}

// Respond runs the handler and always returns a finished response.
func (h Handler) Respond(r *Request) (res *Response) {
	defer func() {
		if value := recover(); value != nil {
			res = render(fmt.Errorf("panic: %v", value))
		}
	}()

	res = h(r)
	if res == nil {
		return NoContent()
	}
	if res.err != nil {
		return render(res.err)
	}

	return res
}

// Response is an answer that hasn't been sent yet.
type Response struct {
	Status int
	Header http.Header
	Body   []byte

	err error
}

// Through wraps the handler in middleware, with the first on the outside.
func (h Handler) Through(middleware ...Middleware) Handler {
	for _, m := range slices.Backward(middleware) {
		next := h.Respond
		h = func(r *Request) *Response {
			return m.Handle(r, next)
		}
	}

	return h
}

// ServeHTTP runs the handler and sends what it returned.
func (h Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	res := h.Respond(&Request{Request: r})

	maps.Copy(w.Header(), res.Header)
	w.WriteHeader(res.Status)
	w.Write(res.Body)
}

// Next runs the rest of the middleware, and then the handler.
type Next func(r *Request) *Response

// Middleware runs around a handler.
type Middleware interface {
	Handle(r *Request, next Next) *Response
}

// Handler answers a request.
type Handler func(r *Request) *Response

// JSON returns value as a JSON response.
func JSON(value any) *Response {
	body, err := json.Marshal(value)
	if err != nil {
		return Fail(err)
	}

	return &Response{
		Status: http.StatusOK,
		Header: http.Header{"Content-Type": {"application/json"}},
		Body:   body,
	}
}

// NoContent returns an empty response.
func NoContent() *Response {
	return &Response{Status: http.StatusNoContent, Header: http.Header{}}
}

// WithStatus changes the status and returns the response.
func (res *Response) WithStatus(status int) *Response {
	res.Status = status

	return res
}

// WithHeader sets a header and returns the response.
func (res *Response) WithHeader(key, value string) *Response {
	res.Header.Set(key, value)

	return res
}
```

```go test
package exercise

import (
	"net/http/httptest"
	"strings"
	"testing"
)

type storePost struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

func (f *storePost) Rules() []Field {
	return []Field{
		{Name: "title", Value: f.Title, Rules: []Rule{Required, Max(10)}},
		{Name: "body", Value: f.Body, Rules: []Rule{Required}},
	}
}

// send posts body to a handler that saves posts, and reports how many it saved.
func send(body string, headers ...string) (*httptest.ResponseRecorder, int) {
	saved := 0
	store := Handler(func(r *Request) *Response {
		var form storePost
		if err := r.Validate(&form); err != nil {
			return Fail(err)
		}
		saved++

		return JSON(map[string]string{"title": form.Title}).WithStatus(201)
	})

	r := httptest.NewRequest("POST", "/posts", strings.NewReader(body))
	for _, header := range headers {
		name, value, _ := strings.Cut(header, ": ")
		r.Header.Set(name, value)
	}
	w := httptest.NewRecorder()
	store.Through(HandlePrecognitiveRequests{}).ServeHTTP(w, r)

	return w, saved
}

func check(t *testing.T, w *httptest.ResponseRecorder, status int, body string) {
	t.Helper()

	if w.Code != status || w.Body.String() != body {
		t.Errorf("got\n%d %s\nbut it should be\n%d %s", w.Code, w.Body, status, body)
	}
}

func TestSavingAGoodForm(t *testing.T) {
	w, saved := send(`{"title":"Hello","body":"Hi"}`)
	check(t, w, 201, `{"title":"Hello"}`)
	if saved != 1 {
		t.Errorf("it was saved %d times, but it should be saved once", saved)
	}
}

func TestSavingABadForm(t *testing.T) {
	w, saved := send(`{"title":"Much too long a title"}`)
	check(t, w, 422, `{"errors":{"body":["The body field is required."],"title":["The title field must not be greater than 10 characters."]},"message":"The given data was invalid."}`)
	if saved != 0 {
		t.Error("a bad form was saved")
	}
}

func TestBrokenJSON(t *testing.T) {
	if w, _ := send(`oops`); w.Code != 400 {
		t.Errorf("broken JSON gave %d, but it should give 400", w.Code)
	}
}

func TestALiveCheckThatPasses(t *testing.T) {
	w, saved := send(`{"title":"Hello","body":"Hi"}`, "Precognition: true")
	check(t, w, 204, "")
	if saved != 0 {
		t.Error("a live check saved the form. Validate should return errPrecognitionPassed")
	}
	if got := w.Header().Get("Precognition-Success"); got != "true" {
		t.Errorf("Precognition-Success is %q, but it should be true", got)
	}
}

func TestALiveCheckOfOneField(t *testing.T) {
	w, _ := send(`{"title":"Hello","body":""}`, "Precognition: true", "Precognition-Validate-Only: title")
	check(t, w, 204, "")

	w, _ = send(`{"title":"","body":""}`, "Precognition: true", "Precognition-Validate-Only: title")
	check(t, w, 422, `{"errors":{"title":["The title field is required."]},"message":"The given data was invalid."}`)
	if got := w.Header().Get("Precognition-Success"); got != "" {
		t.Errorf("the check failed, but Precognition-Success is %q", got)
	}
}

func TestALiveCheckOfTwoFields(t *testing.T) {
	w, _ := send(`{}`, "Precognition: true", "Precognition-Validate-Only: title,body")
	check(t, w, 422, `{"errors":{"body":["The body field is required."],"title":["The title field is required."]},"message":"The given data was invalid."}`)
}

func TestARealSaveChecksEverything(t *testing.T) {
	w, saved := send(`{"title":"Hello","body":""}`, "Precognition-Validate-Only: title")
	if w.Code != 422 || saved != 0 {
		t.Errorf("it gave %d and saved %d. Without Precognition: true, the other header shouldn't count", w.Code, saved)
	}
}

func TestLabels(t *testing.T) {
	live, _ := send(`{"title":"Hello","body":"Hi"}`, "Precognition: true")
	plain, _ := send(`{"title":"Hello","body":"Hi"}`)
	if live.Header().Get("Vary") != "Precognition" || plain.Header().Get("Vary") != "Precognition" {
		t.Error("every response from the route needs the header Vary: Precognition")
	}
	if live.Header().Get("Precognition") != "true" || plain.Header().Get("Precognition") != "" {
		t.Error("only a live check's response should have the header Precognition: true")
	}
}
```

```go solution
package exercise

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strconv"
	"strings"
)

// errPrecognitionPassed stops a handler when a live check finds no problems.
var errPrecognitionPassed = errors.New("precognitive validation passed")

// Request is a request from a browser. It has everything Go's own has.
type Request struct {
	*http.Request

	precognitive bool
}

// Validate reads the request's JSON into form and checks its rules. On a live
// check it always returns an error, so that the handler stops.
func (r *Request) Validate(form Form) error {
	if err := json.NewDecoder(r.Body).Decode(form); err != nil {
		return &Error{Status: http.StatusBadRequest, Message: "That isn't valid JSON."}
	}

	problems := map[string][]string{}
	for _, field := range form.Rules() {
		if !r.checks(field.Name) {
			continue
		}
		for _, rule := range field.Rules {
			if problem := rule(field.Value); problem != "" {
				problems[field.Name] = append(problems[field.Name], "The "+field.Name+" field "+problem+".")
			}
		}
	}

	if len(problems) > 0 {
		return &InputError{Errors: problems}
	}
	if r.precognitive {
		return errPrecognitionPassed
	}

	return nil
}

// checks reports whether this request wants to hear about a field.
func (r *Request) checks(name string) bool {
	only := r.Header.Get("Precognition-Validate-Only")

	return !r.precognitive || only == "" || slices.Contains(strings.Split(only, ","), name)
}

// Fail returns the response for err.
func Fail(err error) *Response {
	if errors.Is(err, errPrecognitionPassed) {
		return NoContent().WithHeader("Precognition-Success", "true")
	}

	return &Response{Status: StatusOf(err), Header: http.Header{}, err: err}
}

// HandlePrecognitiveRequests turns on live validation.
type HandlePrecognitiveRequests struct{}

// Handle marks the live checks, and labels the responses.
func (HandlePrecognitiveRequests) Handle(r *Request, next Next) *Response {
	r.precognitive = r.Header.Get("Precognition") == "true"

	res := next(r).WithHeader("Vary", "Precognition")
	if r.precognitive {
		res.Header.Set("Precognition", "true")
	}

	return res
}

// Form is input that knows its own rules.
type Form interface {
	Rules() []Field
}

// Field is one input and the rules for it.
type Field struct {
	Name  string
	Value string
	Rules []Rule
}

// Rule returns what's wrong with a value, or "".
type Rule func(value string) string

// Required refuses an empty value.
func Required(value string) string {
	if value == "" {
		return "is required"
	}

	return ""
}

// Max returns a rule that refuses more than n characters.
func Max(n int) Rule {
	return func(value string) string {
		if len([]rune(value)) > n {
			return "must not be greater than " + strconv.Itoa(n) + " characters"
		}

		return ""
	}
}

// InputError is what's wrong with a form, under the name of each field.
type InputError struct {
	Errors map[string][]string
}

// Error returns a message for the whole form.
func (e *InputError) Error() string {
	return "The given data was invalid."
}

// StatusCode returns 422.
func (e *InputError) StatusCode() int {
	return http.StatusUnprocessableEntity
}

// render turns err into something that a visitor can read.
func render(err error) *Response {
	status, body := StatusOf(err), map[string]any{"message": "Server Error"}
	if chosen, ok := errors.AsType[HasStatus](err); ok && status < 500 {
		body["message"] = chosen.Error()
	}
	if invalid, ok := errors.AsType[*InputError](err); ok {
		body["errors"] = invalid.Errors
	}

	return JSON(body).WithStatus(status)
}

/* From the last lessons */

// HasStatus is an error that chooses its own status.
type HasStatus interface {
	error
	StatusCode() int
}

// Error is an error with a status, and a message for the visitor.
type Error struct {
	Status  int
	Message string
}

// Error returns the message, or the usual text for the status.
func (e *Error) Error() string {
	return cmp.Or(e.Message, http.StatusText(e.Status))
}

// StatusCode returns the status.
func (e *Error) StatusCode() int {
	return e.Status
}

// StatusOf returns the status that err should be answered with.
func StatusOf(err error) int {
	if chosen, ok := errors.AsType[HasStatus](err); ok {
		return chosen.StatusCode()
	}

	return http.StatusInternalServerError
}

// Respond runs the handler and always returns a finished response.
func (h Handler) Respond(r *Request) (res *Response) {
	defer func() {
		if value := recover(); value != nil {
			res = render(fmt.Errorf("panic: %v", value))
		}
	}()

	res = h(r)
	if res == nil {
		return NoContent()
	}
	if res.err != nil {
		return render(res.err)
	}

	return res
}

// Response is an answer that hasn't been sent yet.
type Response struct {
	Status int
	Header http.Header
	Body   []byte

	err error
}

// Through wraps the handler in middleware, with the first on the outside.
func (h Handler) Through(middleware ...Middleware) Handler {
	for _, m := range slices.Backward(middleware) {
		next := h.Respond
		h = func(r *Request) *Response {
			return m.Handle(r, next)
		}
	}

	return h
}

// ServeHTTP runs the handler and sends what it returned.
func (h Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	res := h.Respond(&Request{Request: r})

	maps.Copy(w.Header(), res.Header)
	w.WriteHeader(res.Status)
	w.Write(res.Body)
}

// Next runs the rest of the middleware, and then the handler.
type Next func(r *Request) *Response

// Middleware runs around a handler.
type Middleware interface {
	Handle(r *Request, next Next) *Response
}

// Handler answers a request.
type Handler func(r *Request) *Response

// JSON returns value as a JSON response.
func JSON(value any) *Response {
	body, err := json.Marshal(value)
	if err != nil {
		return Fail(err)
	}

	return &Response{
		Status: http.StatusOK,
		Header: http.Header{"Content-Type": {"application/json"}},
		Body:   body,
	}
}

// NoContent returns an empty response.
func NoContent() *Response {
	return &Response{Status: http.StatusNoContent, Header: http.Header{}}
}

// WithStatus changes the status and returns the response.
func (res *Response) WithStatus(status int) *Response {
	res.Status = status

	return res
}

// WithHeader sets a header and returns the response.
func (res *Response) WithHeader(key, value string) *Response {
	res.Header.Set(key, value)

	return res
}
```
