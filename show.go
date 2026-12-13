package main

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// A shower rewrites tests so that they also show what the learner's functions
// gave back. The tests people read stay as they were written.
type shower struct {
	fset     *token.FileSet
	importer types.Importer
	helpers  map[string]string
}

func newShower(dir string) (*shower, error) {
	packages, err := exports("framework", slices.Concat(corePackages, extraPackages, []string{"."}))
	if err != nil {
		return nil, err
	}

	fset := token.NewFileSet()
	s := &shower{fset: fset, helpers: map[string]string{}}
	s.importer = importer.ForCompiler(fset, "gc", func(path string) (io.ReadCloser, error) {
		return os.Open(packages[path])
	})
	for _, name := range []string{"calls", "served"} {
		raw, err := os.ReadFile(filepath.Join(dir, name+".go"))
		if err != nil {
			return nil, err
		}
		s.helpers[name] = string(raw)
	}

	return s, nil
}

// insertion is text to add to a test at offset at.
type insertion struct {
	at   int
	text string
}

// show returns lesson's test, changed to call the code in the show folder. It
// only adds to lines, so the line numbers stay the same.
func (s *shower) show(lesson Lesson) (string, error) {
	exercise, err := parser.ParseFile(s.fset, lesson.Slug+"/exercise.go", lesson.Solution, 0)
	if err != nil {
		return "", err
	}
	test, err := parser.ParseFile(s.fset, lesson.Slug+"/exercise_test.go", lesson.Test, 0)
	if err != nil {
		return "", err
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Uses: map[*ast.Ident]types.Object{}}
	config := types.Config{Importer: s.importer}
	if _, err := config.Check("exercise", s.fset, []*ast.File{exercise, test}, info); err != nil {
		return "", err
	}

	w := &wrapper{info: info, source: lesson.Test, exercise: s.fset.File(exercise.Pos()), file: s.fset.File(test.Pos())}
	for _, declaration := range test.Decls {
		function, ok := declaration.(*ast.FuncDecl)
		if w.worth = "_setup"; ok && strings.HasPrefix(function.Name.Name, "Test") {
			w.worth = "_result"
			w.add(function.Body.Lbrace+1, " _showing("+function.Type.Params.List[0].Names[0].Name+");")
		}
		ast.Inspect(declaration, w.visit)
	}

	slices.SortStableFunc(w.insertions, func(a, b insertion) int { return a.at - b.at })
	var changed strings.Builder
	last := 0
	for _, insertion := range w.insertions {
		changed.WriteString(lesson.Test[last:insertion.at])
		changed.WriteString(insertion.text)
		last = insertion.at
	}

	return changed.String() + lesson.Test[last:], nil
}

// A wrapper finds the calls worth showing in one test file.
type wrapper struct {
	info       *types.Info
	source     string
	exercise   *token.File
	file       *token.File
	insertions []insertion
	// worth is how much the calls being visited have to say.
	worth string
}

func (w *wrapper) add(pos token.Pos, text string) {
	w.insertions = append(w.insertions, insertion{w.file.Offset(pos), text})
}

func (w *wrapper) text(node ast.Node) string {
	return w.source[w.file.Offset(node.Pos()):w.file.Offset(node.End())]
}

func (w *wrapper) visit(node ast.Node) bool {
	if statement, ok := node.(*ast.ExprStmt); ok {
		if call, ok := statement.X.(*ast.CallExpr); ok && w.isVoid(call) && w.learners(call) {
			if watched := w.watched(call); watched != "" {
				for _, name := range w.changeable(call) {
					w.add(statement.Pos(), "_was("+w.worth+", "+strconv.Quote(name.Name)+", "+w.pointer(name)+"); ")
				}
				w.add(call.End(), "; "+w.call(call)+watched+".changed()")
			}
		}

		return true
	}
	call, ok := node.(*ast.CallExpr)
	if !ok {
		return true
	}

	if method, ok := call.Fun.(*ast.SelectorExpr); ok && method.Sel.Name == "ServeHTTP" && w.typeOf(call.Args[0]) == "*net/http/httptest.ResponseRecorder" {
		w.add(method.X.Pos(), "_serve(")
		w.add(method.X.End(), ")")
		w.closures(call)

		return false
	}

	// An iterator has nothing to show until something collects it.
	made := call
	if inner, ok := w.collected(call); ok {
		made = inner
	}
	names, shape := []string{"", "one", "two", "three"}, w.info.TypeOf(call)
	results := 1
	if tuple, ok := shape.(*types.Tuple); ok {
		results = tuple.Len()
	}
	if results == 0 || results >= len(names) || !w.learners(made) || w.text(made) == "New()" {
		return true
	}
	w.add(call.Pos(), w.call(made)+w.watched(made)+"."+names[results]+"(")
	w.add(call.End(), ")")
	w.closures(call)

	return false
}

// closures looks inside the functions that a call is given. The other calls
// in it only lead to the result, so they would repeat it.
func (w *wrapper) closures(call *ast.CallExpr) {
	defer func(worth string) { w.worth = worth }(w.worth)
	w.worth = "_setup"

	ast.Inspect(call, func(inner ast.Node) bool {
		function, ok := inner.(*ast.FuncLit)
		if ok {
			ast.Inspect(function.Body, w.visit)
		}

		return !ok
	})
}

func (w *wrapper) isVoid(call *ast.CallExpr) bool {
	tuple, ok := w.info.TypeOf(call).(*types.Tuple)

	return ok && tuple.Len() == 0 || w.info.Types[call].IsVoid()
}

func (w *wrapper) call(call *ast.CallExpr) string {
	text := "_call(" + w.worth + ", " + strings.Join(w.label(call), ", ") + ")"
	method, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok || w.isVoid(call) {
		return text
	}
	if name, ok := method.X.(*ast.Ident); ok && w.info.Types[name].IsValue() {
		text += ".on(" + strconv.Quote(name.Name) + ", " + name.Name + ")"
	}

	return text
}

// changeable returns the variables that call can change: those it gets a
// pointer to, and one whose method it is.
func (w *wrapper) changeable(call *ast.CallExpr) []*ast.Ident {
	var variables []*ast.Ident
	if method, ok := call.Fun.(*ast.SelectorExpr); ok && w.isVoid(call) {
		if name, ok := method.X.(*ast.Ident); ok && w.info.Types[name].IsValue() {
			variables = append(variables, name)
		}
	}
	for _, arg := range call.Args {
		if pointer, ok := arg.(*ast.UnaryExpr); ok && pointer.Op == token.AND {
			if name, ok := pointer.X.(*ast.Ident); ok {
				variables = append(variables, name)
			}
		}
		if name, ok := arg.(*ast.Ident); ok && w.isPointerToLearners(name) {
			variables = append(variables, name)
		}
	}

	return variables
}

// watched returns calls to watch for the variables that call can change.
func (w *wrapper) watched(call *ast.CallExpr) string {
	var text strings.Builder
	for _, name := range w.changeable(call) {
		text.WriteString(".watch(" + strconv.Quote(name.Name) + ", " + w.pointer(name) + ")")
	}

	return text.String()
}

// pointer returns code for a pointer to what the variable holds.
func (w *wrapper) pointer(name *ast.Ident) string {
	if _, ok := w.info.TypeOf(name).(*types.Pointer); ok {
		return name.Name
	}

	return "&" + name.Name
}

// isPointerToLearners reports whether name is a pointer to a type from the
// exercise.
func (w *wrapper) isPointerToLearners(name *ast.Ident) bool {
	pointer, ok := w.info.TypeOf(name).(*types.Pointer)
	if !ok {
		return false
	}
	named, ok := pointer.Elem().(*types.Named)

	return ok && w.written(named.Obj())
}

// collected returns the call that makes an iterator for slices.Collect and
// the like.
func (w *wrapper) collected(call *ast.CallExpr) (*ast.CallExpr, bool) {
	function, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || len(call.Args) != 1 || !slices.Contains([]string{"slices.Collect", "slices.Sorted", "maps.Collect"}, w.text(function)) {
		return nil, false
	}
	inner, ok := call.Args[0].(*ast.CallExpr)

	return inner, ok
}

// learners reports whether a call runs something the learner wrote: a function,
// a method, or a function that one of those made.
func (w *wrapper) learners(call *ast.CallExpr) bool {
	called := ast.Unparen(call.Fun)
	if index, ok := called.(*ast.IndexExpr); ok {
		called = index.X
	}
	if w.info.Types[called].IsType() {
		return false
	}

	switch called := called.(type) {
	case *ast.CallExpr:
		return w.learners(called)
	case *ast.SelectorExpr:
		return w.written(w.info.Uses[called.Sel])
	case *ast.Ident:
		return w.written(w.info.Uses[called])
	}

	return false
}

// written reports whether object comes from the exercise. A variable does when
// it holds one of the exercise's function types.
func (w *wrapper) written(object types.Object) bool {
	if variable, ok := object.(*types.Var); ok {
		named, ok := variable.Type().(*types.Named)
		return ok && w.written(named.Obj())
	}

	return object != nil && object.Pos() >= token.Pos(w.exercise.Base()) && object.Pos() <= token.Pos(w.exercise.Base()+w.exercise.Size())
}

// label returns the pieces that describe a call, as arguments for _call.
func (w *wrapper) label(call *ast.CallExpr) []string {
	var pieces []string
	last := call.Pos()
	for _, arg := range call.Args {
		if !w.worthReading(arg) {
			continue
		}
		name := w.text(arg)
		pieces = append(pieces, w.piece(call, last, arg.Pos()), "_var{"+strconv.Quote(name)+", "+name+"}")
		last = arg.End()
	}

	return append(pieces, w.piece(call, last, call.End()))
}

// worthReading reports whether arg is a variable whose value says more than
// its name.
func (w *wrapper) worthReading(arg ast.Expr) bool {
	switch arg := arg.(type) {
	case *ast.Ident, *ast.SelectorExpr:
	case *ast.CallExpr:
		// These give the same answer each time, so it's safe to ask again.
		function := w.text(arg.Fun)
		if len(arg.Args) != 1 || function != "strings.Fields" && function != "strconv.Itoa" || !w.worthReading(arg.Args[0]) {
			return false
		}
	default:
		return false
	}
	value := w.info.Types[arg]
	if !value.IsValue() || value.IsNil() || w.typeOf(arg) == "context.Context" {
		return false
	}

	switch value.Type.Underlying().(type) {
	case *types.Basic, *types.Slice, *types.Map, *types.Interface, *types.Struct:
		return true
	}

	return false
}

// piece returns the source between two places in call, on one line and without
// the insides of long functions.
func (w *wrapper) piece(call *ast.CallExpr, from, to token.Pos) string {
	var text strings.Builder
	last := from
	ast.Inspect(call, func(node ast.Node) bool {
		function, ok := node.(*ast.FuncLit)
		if !ok || function.Pos() < last || function.End() > to {
			return true
		}
		if source := w.text(function); len(source) <= 60 && !strings.Contains(source, "\n") {
			return true
		}
		text.WriteString(w.source[w.file.Offset(last):w.file.Offset(function.Body.Pos())] + "{ … }")
		last = function.End()

		return false
	})
	text.WriteString(w.source[w.file.Offset(last):w.file.Offset(to)])

	line := whitespace.ReplaceAllString(chained.ReplaceAllString(text.String(), "."), " ")

	return "_src(" + strconv.Quote(line) + ")"
}

func (w *wrapper) typeOf(expression ast.Expr) string {
	return types.TypeString(w.info.TypeOf(expression), nil)
}

var chained = regexp.MustCompile(`\.\s*\n\s*`)

var whitespace = regexp.MustCompile(`\s*\n\s*`)
