# Query builder

You know this one by heart:

```php
$users = DB::table('users')
    ->where('active', true)
    ->orderBy('name')
    ->limit(20)
    ->get();
```

And in go-framework:

```go
users, err := db.Table("users").
	Where("active", "=", true).
	OrderBy("name").
	Limit(20).
	Get[User](ctx)
```

There's no database in your browser, but that's fine. A query builder's real job is turning those calls into SQL. Sending it is the easy bit.

## Never put a value in the SQL

Somebody types their name into your search box. Their name is a bit odd:

```go guess
package main

import "fmt"

func main() {
	name := "x' or '1'='1"

	fmt.Println("select * from users where name = '" + name + "'")
}
```

```want
select * from users where name = 'x' or '1'='1'
```

`'1'='1'` is always true, so they get every user. That's SQL injection.

The fix is to send two things: SQL with a `?` in it, and a list of values. The database never reads a value as SQL. So your builder has to give back both:

```go
sql, args, err := query.ToSQL()

// select * from "users" where "name" = ?
// [x' or '1'='1]
```

```quiz
`Where("votes", operator, 100)` puts `operator` straight into the SQL, because a database won't take a `?` there. How do you keep that safe?

- [ ] Put quotes around it
- [x] Only allow operators from a list you wrote
- [ ] Trust it, since nobody would put user input there
> go-framework has a list that starts `=`, `<>`, `!=`, `<`. Anything else is an error. Somebody **will** pass it `$request->operator` one day.
```

## Every call gives a new query

In Laravel this catches everyone once:

```php
$users = DB::table('users');
$active = $users->where('active', true);

$users->count(); // counts only the active ones
```

`where` changed `$users` itself. In go-framework it can't, because every method returns a new query. Make this one do the same:

```go try
package main

import "fmt"

type Query struct {
	wheres []string
}

func (q *Query) Where(condition string) *Query {
	q.wheres = append(q.wheres, condition)

	return q
}

func main() {
	users := &Query{}
	active := users.Where("active = 1")

	fmt.Println(len(users.wheres), len(active.wheres))
}
```

```want
0 1
```

```go answer
package main

import (
	"fmt"
	"slices"
)

type Query struct {
	wheres []string
}

func (q *Query) Where(condition string) *Query {
	return &Query{wheres: append(slices.Clone(q.wheres), condition)}
}

func main() {
	users := &Query{}
	active := users.Where("active = 1")

	fmt.Println(len(users.wheres), len(active.wheres))
}
```

With ten fields on the query, you don't want to write them all out each time. So there's a `clone`:

```tap
func (q *Query) clone() *Query {
	c := *q
	c.wheres = slices.Clone(q.wheres)

	return &c
}
---
c := *q => Follows the pointer and copies the whole struct.
c.wheres = slices.Clone(q.wheres) => Copying a struct doesn't copy what's behind a slice, so do that too.
return &c => A pointer to the copy.
---
Which line copies `table` and `limit`? => c := *q
Which line stops two queries from sharing their conditions? => c.wheres = slices.Clone(q.wheres)
```

go-framework uses `slices.Clip` there. It's cheaper: it only cuts off the spare room at the end, so that the next `append` has to make a new list.

```quiz
`c := *q` and then `return &c`. Isn't it a mistake to return a pointer to a local variable?

- [x] No, Go keeps it for as long as somebody points at it
- [ ] Yes, `c` is gone when the function ends
- [ ] Only if the query is big
> In C it would be a bug. Go notices that `c` outlives the function and stores it somewhere safe.
```

## Where does the error go?

`Where` can fail, when the operator isn't on the list. But it has to return one thing, or you couldn't chain it.

So it **remembers** the error. The query carries it along, and `ToSQL` gives it to you at the end:

```go
query := Table("users").Where("votes", "; drop table", 1).OrderBy("name")

_, _, err := query.ToSQL() // the error from Where
```

```quiz
A query has two bad operators in it. Which error should you get?

- [x] The first
- [ ] The last
- [ ] Neither, as it's too late by then
> The first mistake is usually the cause. So only keep an error if there isn't one already.
```

## Building text in pieces

`ToSQL` makes one long string out of lots of small ones. A `strings.Builder` is made for that. `WriteString` adds some text to the end, and `fmt.Fprintf` adds text with gaps in it:

```go run
package main

import (
	"fmt"
	"strings"
)

func main() {
	var text strings.Builder
	text.WriteString("I have")

	for i, pet := range []string{"cat", "dog", "fish"} {
		if i > 0 {
			text.WriteString(" and")
		}
		fmt.Fprintf(&text, " a %s", pet)
	}

	fmt.Println(text.String())
}
```

Look at the `if i > 0`. The first one is different, because nothing comes before it. Your conditions need the same trick.

## Your turn

`Table` and `quote` are written. `quote("posts.id")` gives `"posts"."id"`. Add the rest, and **never change the query you were called on**:

| Method | What it adds |
| --- | --- |
| `Select(columns...)` | Columns to read. With none, it's `*` |
| `Where(column, operator, value)` | A condition, joined with `and` |
| `OrWhere(column, operator, value)` | A condition, joined with `or` |
| `OrderBy(column)` and `OrderByDesc(column)` | `order by "name" asc`, or `desc` |
| `Limit(n)` | `limit 20` |
| `ToSQL()` | The SQL, its values in order, and the first error |

All together it looks like this:

```
select "id", "name" from "users" where "active" = ? and "votes" > ? order by "name" asc limit 20
```

Only the operators in `operators` are allowed. The first condition doesn't get an `and` or an `or` before it.

```hint
Write `clone` first. Then every method is the same three steps: `c := q.clone()`, change `c`, `return c`.
```

```hint
`Where` and `OrWhere` differ by one word, so have both call `where(boolean, column, operator string, value any)`. In there, check the operator with `slices.Contains`. If it's wrong, clone, set `c.err` if it's still nil, and return.
```

```hint
In `ToSQL`, use a `strings.Builder`. For the conditions, loop with `for i, c := range q.wheres`: write `" where "` when `i` is 0, and `" " + c.boolean + " "` otherwise. Then the column, the operator and a `?`, and append the value to `args`.
```

```hint
`Limit(0)` should give `limit 0`, and no `Limit` at all should give nothing. So 0 can't mean "not set". Use the `hasLimit` field.
```

```go starter
package exercise

import "strings"

// operators are the ones that Where accepts.
var operators = []string{"=", "<>", "!=", "<", "<=", ">", ">=", "like", "not like"}

// Query builds a select statement. Its methods return a new Query and never
// change the one they're called on.
type Query struct {
	table    string
	columns  []string
	wheres   []condition
	orders   []order
	limit    int
	hasLimit bool
	err      error
}

// condition is one part of a where clause. boolean is "and" or "or".
type condition struct {
	boolean  string
	column   string
	operator string
	value    any
}

// order is one column to sort by.
type order struct {
	column    string
	direction string
}

// Table starts a query on a table.
func Table(name string) *Query {
	return &Query{table: name}
}

// quote puts quotes around a name, so "posts.id" becomes "posts"."id".
func quote(name string) string {
	parts := strings.Split(name, ".")
	for i, part := range parts {
		if part != "*" {
			parts[i] = `"` + strings.ReplaceAll(part, `"`, `""`) + `"`
		}
	}

	return strings.Join(parts, ".")
}

// Select chooses the columns to read.
func (q *Query) Select(columns ...string) *Query {
	return q
}

// Where adds a condition that must be true as well.
func (q *Query) Where(column, operator string, value any) *Query {
	return q
}

// OrWhere adds a condition that may be true instead.
func (q *Query) OrWhere(column, operator string, value any) *Query {
	return q
}

// OrderBy sorts by a column, smallest first.
func (q *Query) OrderBy(column string) *Query {
	return q
}

// OrderByDesc sorts by a column, largest first.
func (q *Query) OrderByDesc(column string) *Query {
	return q
}

// Limit reads at most n rows.
func (q *Query) Limit(n int) *Query {
	return q
}

// ToSQL returns the SQL, the values for its placeholders, and the first
// mistake that was made while building it.
func (q *Query) ToSQL() (string, []any, error) {
	return "", nil, q.err
}
```

```go test
package exercise

import (
	"slices"
	"strings"
	"testing"
)

func check(t *testing.T, query *Query, want string, values ...any) {
	t.Helper()

	sql, args, err := query.ToSQL()
	if err != nil {
		t.Errorf("ToSQL gave the error %v, but there's nothing wrong with the query", err)
		return
	}
	if sql != want {
		t.Errorf("the SQL is\n%s\nbut it should be\n%s", sql, want)
	}
	if !slices.Equal(args, values) {
		t.Errorf("the values are %v, but they should be %v", args, values)
	}
}

func TestAWholeTable(t *testing.T) {
	check(t, Table("users"), `select * from "users"`)
}

func TestSelect(t *testing.T) {
	check(t, Table("posts").Select("posts.id", "title"), `select "posts"."id", "title" from "posts"`)
	check(t, Table("posts").Select("id").Select("title"), `select "id", "title" from "posts"`)
}

func TestWhere(t *testing.T) {
	check(t, Table("users").Where("active", "=", true), `select * from "users" where "active" = ?`, true)
	check(t, Table("users").Where("active", "=", true).Where("votes", ">", 100), `select * from "users" where "active" = ? and "votes" > ?`, true, 100)
	check(t, Table("users").Where("role", "=", "admin").OrWhere("votes", ">=", 100), `select * from "users" where "role" = ? or "votes" >= ?`, "admin", 100)
}

func TestValuesStayOutOfTheSQL(t *testing.T) {
	odd := "x' or '1'='1"
	check(t, Table("users").Where("name", "=", odd), `select * from "users" where "name" = ?`, odd)
}

func TestOrderBy(t *testing.T) {
	check(t, Table("users").OrderBy("name"), `select * from "users" order by "name" asc`)
	check(t, Table("users").OrderByDesc("votes").OrderBy("name"), `select * from "users" order by "votes" desc, "name" asc`)
}

func TestLimit(t *testing.T) {
	check(t, Table("users").Limit(20), `select * from "users" limit 20`)
	check(t, Table("users").Limit(0), `select * from "users" limit 0`)
}

func TestAllTogether(t *testing.T) {
	query := Table("users").Select("id", "name").Where("active", "=", true).Where("votes", ">", 100).OrderBy("name").Limit(20)
	check(t, query, `select "id", "name" from "users" where "active" = ? and "votes" > ? order by "name" asc limit 20`, true, 100)
}

func TestQueriesDoNotChange(t *testing.T) {
	users := Table("users")
	users.Select("id")
	users.Where("active", "=", true)
	users.OrderBy("name")
	users.Limit(5)
	check(t, users, `select * from "users"`)
}

func TestBranchesDoNotShare(t *testing.T) {
	base := Table("users").Where("a", "=", 1).Where("b", "=", 2).Where("c", "=", 3)
	one := base.Where("d", "=", 4)
	two := base.Where("e", "=", 5)
	check(t, one, `select * from "users" where "a" = ? and "b" = ? and "c" = ? and "d" = ?`, 1, 2, 3, 4)
	check(t, two, `select * from "users" where "a" = ? and "b" = ? and "c" = ? and "e" = ?`, 1, 2, 3, 5)
}

func TestBadOperators(t *testing.T) {
	users := Table("users")
	query := users.Where("votes", "; drop table users", 1).OrWhere("votes", "nope", 2).OrderBy("name")
	_, _, err := query.ToSQL()
	if err == nil {
		t.Fatal("that isn't an operator, but ToSQL gave no error")
	}
	if !strings.Contains(err.Error(), "drop table") {
		t.Errorf("the error is %q, but it should be about the first mistake, and name it", err)
	}
	if _, _, err := users.ToSQL(); err != nil {
		t.Errorf("the mistake was in another query, but this one gives the error %v", err)
	}
}
```

```go solution
package exercise

import (
	"fmt"
	"slices"
	"strings"
)

// operators are the ones that Where accepts.
var operators = []string{"=", "<>", "!=", "<", "<=", ">", ">=", "like", "not like"}

// Query builds a select statement. Its methods return a new Query and never
// change the one they're called on.
type Query struct {
	table    string
	columns  []string
	wheres   []condition
	orders   []order
	limit    int
	hasLimit bool
	err      error
}

// condition is one part of a where clause. boolean is "and" or "or".
type condition struct {
	boolean  string
	column   string
	operator string
	value    any
}

// order is one column to sort by.
type order struct {
	column    string
	direction string
}

// Table starts a query on a table.
func Table(name string) *Query {
	return &Query{table: name}
}

// quote puts quotes around a name, so "posts.id" becomes "posts"."id".
func quote(name string) string {
	parts := strings.Split(name, ".")
	for i, part := range parts {
		if part != "*" {
			parts[i] = `"` + strings.ReplaceAll(part, `"`, `""`) + `"`
		}
	}

	return strings.Join(parts, ".")
}

// clone returns a copy that shares nothing with the original.
func (q *Query) clone() *Query {
	c := *q
	c.columns = slices.Clone(q.columns)
	c.wheres = slices.Clone(q.wheres)
	c.orders = slices.Clone(q.orders)

	return &c
}

// Select chooses the columns to read.
func (q *Query) Select(columns ...string) *Query {
	c := q.clone()
	c.columns = append(c.columns, columns...)

	return c
}

// Where adds a condition that must be true as well.
func (q *Query) Where(column, operator string, value any) *Query {
	return q.where("and", column, operator, value)
}

// OrWhere adds a condition that may be true instead.
func (q *Query) OrWhere(column, operator string, value any) *Query {
	return q.where("or", column, operator, value)
}

func (q *Query) where(boolean, column, operator string, value any) *Query {
	c := q.clone()
	if !slices.Contains(operators, operator) {
		if c.err == nil {
			c.err = fmt.Errorf("%q isn't an operator", operator)
		}

		return c
	}
	c.wheres = append(c.wheres, condition{boolean, column, operator, value})

	return c
}

// OrderBy sorts by a column, smallest first.
func (q *Query) OrderBy(column string) *Query {
	return q.orderBy(column, "asc")
}

// OrderByDesc sorts by a column, largest first.
func (q *Query) OrderByDesc(column string) *Query {
	return q.orderBy(column, "desc")
}

func (q *Query) orderBy(column, direction string) *Query {
	c := q.clone()
	c.orders = append(c.orders, order{column, direction})

	return c
}

// Limit reads at most n rows.
func (q *Query) Limit(n int) *Query {
	c := q.clone()
	c.limit, c.hasLimit = n, true

	return c
}

// ToSQL returns the SQL, the values for its placeholders, and the first
// mistake that was made while building it.
func (q *Query) ToSQL() (string, []any, error) {
	if q.err != nil {
		return "", nil, q.err
	}

	var sql strings.Builder
	sql.WriteString("select ")
	if len(q.columns) == 0 {
		sql.WriteString("*")
	}
	for i, column := range q.columns {
		if i > 0 {
			sql.WriteString(", ")
		}
		sql.WriteString(quote(column))
	}
	sql.WriteString(" from " + quote(q.table))

	var args []any
	for i, c := range q.wheres {
		if i == 0 {
			sql.WriteString(" where ")
		} else {
			sql.WriteString(" " + c.boolean + " ")
		}
		sql.WriteString(quote(c.column) + " " + c.operator + " ?")
		args = append(args, c.value)
	}

	for i, o := range q.orders {
		if i == 0 {
			sql.WriteString(" order by ")
		} else {
			sql.WriteString(", ")
		}
		sql.WriteString(quote(o.column) + " " + o.direction)
	}
	if q.hasLimit {
		fmt.Fprintf(&sql, " limit %d", q.limit)
	}

	return sql.String(), args, nil
}
```
