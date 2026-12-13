// Package exercise joins a lesson's tests while they run on the page. It
// collects what the learner's functions gave back, so that a test that passes
// can show more than a tick. The names start with _ to stay out of the way of
// the learner's own.
package exercise

import (
	"bytes"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"
)

const (
	_mostLines = 6
	_mostText  = 240
)

// How much a line has to say. A test shows only its best kind, so the calls
// that set things up stay out of the way unless they're all there is.
const (
	_setup = iota
	_result
	_answer
)

type _line struct {
	worth int
	text  string
	// brief is shorter text, for when the test has better things to show.
	brief string
	times int
}

var _shown struct {
	sync.Mutex
	lines []_line
}

// _showing starts a test's list, and prints it when the test ends.
func _showing(t *testing.T) {
	_shown.Lock()
	defer _shown.Unlock()
	_shown.lines = nil

	t.Cleanup(func() {
		_shown.Lock()
		defer _shown.Unlock()

		best, detailed := _setup, true
		for _, line := range _shown.lines {
			best = max(best, line.worth)
		}
		for _, line := range _shown.lines {
			if line.worth == best && line.brief == "" {
				detailed = false
			}
		}
		count := 0
		for _, line := range _shown.lines {
			if line.worth < best {
				continue
			}
			if count++; count > _mostLines {
				continue
			}
			if line.brief != "" && !detailed {
				line.text = line.brief
			}
			fmt.Print("\n⇒ ", line.text)
			if line.times > 1 {
				fmt.Printf("  (%d times)", line.times)
			}
		}
		if count > _mostLines {
			fmt.Printf("\n⇒ and %d more", count-_mostLines)
		}
		fmt.Println()
	})
}

func _show(worth int, text string) { _showBrief(worth, text, "") }

func _showBrief(worth int, text, brief string) {
	_shown.Lock()
	defer _shown.Unlock()

	text = strings.ReplaceAll(strings.TrimSpace(text), "\n", "; ")
	for i, line := range _shown.lines {
		if line.worth == worth && line.text == text {
			if strings.Contains(text, " → ") {
				_shown.lines[i].times++
			}
			return
		}
	}
	_shown.lines = append(_shown.lines, _line{worth, text, brief, 1})
}

// _src is a piece of a call as the test wrote it.
type _src string

// _var is a variable in a call. Its value says more than its name, unless
// it's a long one.
type _var struct {
	name  string
	value any
}

// _made is a call that's about to happen.
type _made struct {
	worth   int
	label   string
	notes   []string
	watched []_var
}

func _call(worth int, pieces ..._piece) _made {
	var label strings.Builder
	var notes []string
	for _, piece := range pieces {
		label.WriteString(piece.text())
		if variable, ok := piece.(_var); ok && variable.text() == variable.name {
			notes = append(notes, variable.holds())
		}
	}

	return _made{worth: worth, label: label.String(), notes: notes}
}

// on adds the variable that a method is called on.
func (m _made) on(name string, value any) _made {
	m.notes = append(m.notes, _var{name, value}.holds())

	return m
}

// _was shows what a variable holds before a call changes it.
func _was(worth int, name string, pointer any) {
	if note := (_var{name, reflect.ValueOf(pointer).Elem().Interface()}).holds(); note != "" {
		_show(worth, note)
	}
}

// watch adds a variable that the call can change. Its value is a pointer.
func (m _made) watch(name string, pointer any) _made {
	m.watched = append(m.watched, _var{name, pointer})

	return m
}

type _piece interface{ text() string }

func (s _src) text() string { return string(s) }

func (v _var) text() string {
	if text, ok := _text(reflect.ValueOf(v.value), 0); ok && len(text) <= 40 {
		return text
	}

	return v.name
}

// holds says what's in the variable, or "" when that has nothing to show.
func (v _var) holds() string {
	value := reflect.ValueOf(v.value)
	if !value.IsValid() || _hidden(value) {
		return ""
	}
	text, ok := _text(value, 0)
	if !ok || strings.EqualFold(text, v.name) {
		return ""
	}

	return v.name + " is " + _short(strings.TrimPrefix(text, "&"))
}

func (m _made) one[A any](a A) A {
	m.gave(&a)

	return a
}

func (m _made) two[A, B any](a A, b B) (A, B) {
	m.gave(&a, &b)

	return a, b
}

func (m _made) three[A, B, C any](a A, b B, c C) (A, B, C) {
	m.gave(&a, &b, &c)

	return a, b, c
}

// changed records a call that gives nothing back but changes what it's given.
func (m _made) changed() { m.gave() }

// gave records the results, unless one of them is something like a function,
// which has nothing to show.
func (m _made) gave(results ...any) {
	var texts, after []string
	brief := ""
	for _, result := range results {
		value := reflect.ValueOf(result).Elem()
		text, ok := _text(value, 0)
		if !ok {
			return
		}
		if _hidden(value) {
			m.worth, brief = _setup, m.label
		}
		texts = append(texts, text)
	}
	for _, variable := range m.watched {
		value := reflect.ValueOf(variable.value)
		if text, ok := _text(value, 0); ok && !_hidden(value) {
			after = append(after, variable.name+" is now "+strings.TrimPrefix(text, "&"))
		}
	}
	if said := strings.Join(append([]string{strings.Join(texts, ", ")}, after...), "; "); said != "" {
		for _, note := range m.notes {
			if note != "" {
				_show(m.worth, note)
			}
		}
		_showBrief(m.worth, m.label+" → "+_short(strings.TrimPrefix(said, "; ")), brief)
	}
}

// _hidden reports whether v keeps all its fields to itself, as a router does.
// How it works inside is rarely what a test is about.
func _hidden(v reflect.Value) bool {
	for v.Kind() == reflect.Pointer && !v.IsNil() {
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct || v.NumField() == 0 {
		return false
	}
	if _, ok := reflect.New(v.Type()).Interface().(fmt.Stringer); ok {
		return false
	}
	for i := range v.NumField() {
		if v.Type().Field(i).IsExported() {
			return false
		}
	}

	return true
}

func _short(text string) string {
	if letters := []rune(text); len(letters) > _mostText {
		return string(letters[:_mostText]) + "…"
	}

	return text
}

// _text writes a value much as you'd type it in Go.
func _text(v reflect.Value, depth int) (string, bool) {
	if !v.IsValid() {
		return "nil", true
	}
	if depth > 4 || v.Type().PkgPath() == "sync" {
		return "", false
	}

	switch v.Kind() {
	case reflect.Interface, reflect.Pointer, reflect.Map, reflect.Slice, reflect.Func, reflect.Chan:
		if v.IsNil() && v.Kind() != reflect.Map && v.Kind() != reflect.Slice {
			return "nil", true
		}
	}
	if v.CanInterface() {
		switch value := v.Interface().(type) {
		case error:
			return "error: " + fmt.Sprint(value), true
		case *bytes.Buffer:
			return _quote(value.String()), true
		case *strings.Builder:
			return _quote(value.String()), true
		case fmt.Stringer:
			return fmt.Sprint(value), true
		case []byte:
			return _quote(string(value)), true
		}
	}

	switch v.Kind() {
	case reflect.String:
		return _quote(v.String()), true
	case reflect.Bool:
		return strconv.FormatBool(v.Bool()), true
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(v.Int(), 10), true
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return strconv.FormatUint(v.Uint(), 10), true
	case reflect.Float32, reflect.Float64:
		return strconv.FormatFloat(v.Float(), 'g', -1, v.Type().Bits()), true
	case reflect.Interface:
		return _text(v.Elem(), depth)
	case reflect.Pointer:
		text, ok := _text(v.Elem(), depth)

		return "&" + text, ok
	case reflect.Slice, reflect.Array:
		items := make([]string, v.Len())
		for i := range items {
			text, ok := _text(v.Index(i), depth+1)
			if !ok {
				return "", false
			}
			items[i] = text
		}

		return "[" + strings.Join(items, ", ") + "]", true
	case reflect.Map:
		if v.IsNil() {
			return "nil", true
		}
		items := []string{}
		for _, key := range _sorted(v.MapKeys()) {
			name, named := _text(key, depth+1)
			text, ok := _text(v.MapIndex(key), depth+1)
			if !named || !ok {
				return "", false
			}
			items = append(items, name+": "+text)
		}

		return "{" + strings.Join(items, ", ") + "}", true
	case reflect.Struct:
		items := make([]string, v.NumField())
		for i := range items {
			text, ok := _text(v.Field(i), depth+1)
			if !ok {
				return "", false
			}
			items[i] = v.Type().Field(i).Name + ": " + text
		}

		// Naming the type once is enough.
		name := ""
		if depth == 0 || len(items) == 0 {
			name = v.Type().Name()
		}

		return name + "{" + strings.Join(items, ", ") + "}", true
	}

	return "", false
}

// _quote uses backticks for text that's full of quotes, such as JSON.
func _quote(text string) string {
	if strings.Contains(text, `"`) && strconv.CanBackquote(text) {
		return "`" + text + "`"
	}

	return strconv.Quote(text)
}

// _sorted puts a map's keys in order, so it reads the same every time.
func _sorted(keys []reflect.Value) []reflect.Value {
	for i := range keys {
		for j := i; j > 0 && _before(keys[j], keys[j-1]); j-- {
			keys[j], keys[j-1] = keys[j-1], keys[j]
		}
	}

	return keys
}

func _before(a, b reflect.Value) bool {
	if a.CanInt() && b.CanInt() {
		return a.Int() < b.Int()
	}

	return a.String() < b.String()
}
