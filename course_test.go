package main

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/types"
	"maps"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

var (
	examples = regexp.MustCompile("(?s)\n```go run\n(.*?)\n```")
	tries    = regexp.MustCompile("(?s)\n```go try\n(.*?)\n```\n\n```want\n(.*?)\n```\n\n```go answer\n(.*?)\n```")
	guesses  = regexp.MustCompile("(?s)\n```go (?:guess|order)\n(.*?)\n```\n\n```want\n(.*?)\n```")
	traces   = regexp.MustCompile("(?s)\n```go trace\n(.*?)\n```\n\n```steps\n(.*?)\n```")
	taps     = regexp.MustCompile("(?s)\n```tap\n(.*?)\n---\n(.*?)(?:\n---\n(.*?))?\n```")
	quizzes  = regexp.MustCompile("(?s)\n```quiz\n(.*?)\n```")
	spoilers = regexp.MustCompile("(?s)\n```(?:hint|go answer)\n.*?\n```")
)

func lessons(t *testing.T) []Lesson {
	t.Helper()

	parts, err := loadCourse("course")
	if err != nil {
		t.Fatal(err)
	}

	var all []Lesson
	for _, part := range parts {
		all = append(all, part.Lessons...)
	}
	if len(all) == 0 {
		t.Fatal("there are no lessons")
	}

	return all
}

// module writes files into a new Go module, which can import go-framework, and
// returns its directory.
func module(t *testing.T, files map[string]string) string {
	t.Helper()

	dir := t.TempDir()
	start, err := frameworkModule("check")
	if err != nil {
		t.Fatal(err)
	}
	maps.Copy(files, start)
	if err := writeFiles(dir, files); err != nil {
		t.Fatal(err)
	}

	return dir
}

// results runs every test in dir and reports whether each lesson passed.
func results(t *testing.T, dir string) (map[string]bool, string) {
	t.Helper()

	cmd := exec.Command("go", "test", "-json", "./...")
	cmd.Dir = dir
	// Failing tests make the command fail too, so its output is what counts.
	output, _ := cmd.Output()

	passed := map[string]bool{}
	var log strings.Builder
	decoder := json.NewDecoder(strings.NewReader(string(output)))
	for decoder.More() {
		var event struct{ Action, Package, Test, Output string }
		if err := decoder.Decode(&event); err != nil {
			t.Fatal(err)
		}
		log.WriteString(event.Output)
		if slug, ok := strings.CutPrefix(event.Package, "check/"); ok && event.Test == "" && (event.Action == "pass" || event.Action == "fail") {
			passed[slug] = event.Action == "pass"
		}
	}

	return passed, log.String()
}

func TestSolutionsPassAndStartersFail(t *testing.T) {
	solutions, starters := map[string]string{}, map[string]string{}
	for _, lesson := range lessons(t) {
		solutions[lesson.Slug+"/exercise.go"] = lesson.Solution
		solutions[lesson.Slug+"/exercise_test.go"] = lesson.Test
		starters[lesson.Slug+"/exercise.go"] = lesson.Starter
		starters[lesson.Slug+"/exercise_test.go"] = lesson.Test
	}

	solved, log := results(t, module(t, solutions))
	started, _ := results(t, module(t, starters))
	for _, lesson := range lessons(t) {
		if !solved[lesson.Slug] {
			t.Errorf("%s: the solution doesn't pass its tests\n%s", lesson.Slug, log)
		}
		if passed, ran := started[lesson.Slug]; !ran || passed {
			t.Errorf("%s: the starter should fail its tests, but ran=%t passed=%t", lesson.Slug, ran, passed)
		}
	}
}

func TestPassingTestsShowWhatCameBack(t *testing.T) {
	shower, err := newShower("show")
	if err != nil {
		t.Fatal(err)
	}

	files := map[string]string{}
	for _, lesson := range lessons(t) {
		changed, err := shower.show(lesson)
		if err != nil {
			t.Fatalf("%s: %v", lesson.Slug, err)
		}
		if strings.Count(changed, "\n") != strings.Count(lesson.Test, "\n") {
			t.Errorf("%s: the line numbers changed", lesson.Slug)
		}
		files[lesson.Slug+"/exercise.go"] = lesson.Solution
		files[lesson.Slug+"/exercise_test.go"] = changed
		files[lesson.Slug+"/calls_test.go"] = shower.helpers["calls"]
		if strings.Contains(changed, "_serve(") {
			files[lesson.Slug+"/served_test.go"] = shower.helpers["served"]
		}
	}

	dir := module(t, files)
	for _, lesson := range lessons(t) {
		cmd := exec.Command("go", "test", "-vet=off", "-v", "./"+lesson.Slug)
		cmd.Dir = dir
		output, err := cmd.CombinedOutput()
		if err != nil || !strings.Contains(string(output), "⇒ ") && !strings.Contains(string(output), "exercise_test.go:") {
			t.Errorf("%s: its tests should pass and show something: %v", lesson.Slug, err)
		}
		t.Logf("%s\n%s", lesson.Slug, output)
	}
}

func TestExamplesCompile(t *testing.T) {
	files := map[string]string{}
	for _, lesson := range lessons(t) {
		for i, match := range examples.FindAllStringSubmatch("\n"+lesson.Text, -1) {
			files[lesson.Slug+"-"+strconv.Itoa(i+1)+"/main.go"] = match[1] + "\n"
		}
	}

	dir := module(t, files)
	cmd := exec.Command("go", "build", "-o", filepath.Join(dir, "bin")+string(filepath.Separator), "./...")
	cmd.Dir = dir
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, output)
	}

	// Some examples panic on purpose, so log what each prints for a person to
	// check with go test -v.
	programs, err := filepath.Glob(filepath.Join(dir, "bin", "*"))
	if err != nil {
		t.Fatal(err)
	}
	for _, program := range programs {
		output, _ := exec.Command(program).CombinedOutput()
		t.Logf("%s\n%s", filepath.Base(program), output)
	}
}

// prints runs each program and checks its output.
func prints(t *testing.T, programs, wants map[string]string) {
	t.Helper()

	dir := module(t, programs)
	bin := filepath.Join(dir, "bin")
	cmd := exec.Command("go", "build", "-o", bin+string(filepath.Separator), "./...")
	cmd.Dir = dir
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, output)
	}

	for name, want := range wants {
		built, err := filepath.Glob(filepath.Join(bin, name+"*"))
		if err != nil || len(built) == 0 {
			t.Fatalf("%s wasn't built: %v", name, err)
		}
		output, err := exec.Command(built[0]).CombinedOutput()
		if got := strings.TrimSpace(string(output)); err != nil || got != want {
			t.Errorf("%s printed %q, but the lesson says %q: %v", name, got, want, err)
		}
	}
}

func TestChallengesAndGuessesPrintWhatTheLessonSays(t *testing.T) {
	programs, wants := map[string]string{}, map[string]string{}
	for _, lesson := range lessons(t) {
		found := tries.FindAllStringSubmatch("\n"+lesson.Text, -1)
		for i, match := range found {
			name := lesson.Slug + "-try" + strconv.Itoa(i+1) + "-"
			programs[name+"/main.go"], wants[name] = match[3]+"\n", match[2]
		}

		asked := guesses.FindAllStringSubmatch("\n"+lesson.Text, -1)
		for i, match := range asked {
			name := lesson.Slug + "-guess" + strconv.Itoa(i+1) + "-"
			programs[name+"/main.go"], wants[name] = match[1]+"\n", match[2]
		}

		if blocks := strings.Count(lesson.Text, "```want\n"); len(found)+len(asked) != blocks {
			t.Errorf("%s: %d of its %d want blocks belong to a challenge, a guess or an order", lesson.Slug, len(found)+len(asked), blocks)
		}
	}
	prints(t, programs, wants)
}

func TestTracesMatchTheRealProgram(t *testing.T) {
	programs, wants := map[string]string{}, map[string]string{}
	for _, lesson := range lessons(t) {
		for i, match := range traces.FindAllStringSubmatch("\n"+lesson.Text, -1) {
			name := lesson.Slug + "-trace" + strconv.Itoa(i+1) + "-"
			var printed []string
			for step := range strings.SplitSeq(match[2], "\n\n") {
				printed = nil
				for j, line := range strings.Split(step, "\n") {
					if output, ok := strings.CutPrefix(line, "prints "); ok {
						printed = append(printed, output)
					} else if j == 0 {
						where, _, ok := strings.Cut(line, " => ")
						if count := strings.Count(match[1], where); !ok || count != 1 {
							t.Errorf("%s: %q is in the code %d times, but a step needs one line", name, where, count)
						}
					} else if !strings.Contains(line, " = ") {
						t.Errorf("%s: %q should read frame variable = value", name, line)
					}
				}
			}
			programs[name+"/main.go"], wants[name] = match[1]+"\n", strings.Join(printed, "\n")
		}
	}
	prints(t, programs, wants)
}

func TestTapsPointAtTheirCode(t *testing.T) {
	for _, lesson := range lessons(t) {
		found := taps.FindAllStringSubmatch("\n"+lesson.Text, -1)
		if len(found) != strings.Count(lesson.Text, "```tap\n") {
			t.Errorf("%s: a tap block needs code, then ---, then its pieces", lesson.Slug)
		}
		for _, match := range found {
			rest, pieces := match[1], map[string]bool{}
			for line := range strings.Lines(match[2]) {
				piece, _, _ := strings.Cut(line, " => ")
				_, after, ok := strings.Cut(rest, piece)
				if !ok {
					t.Errorf("%s: %q isn't in the rest of %q", lesson.Slug, piece, match[1])
				}
				rest, pieces[piece] = after, true
			}
			for line := range strings.Lines(match[3]) {
				if _, answer, _ := strings.Cut(strings.TrimSpace(line), " => "); !pieces[answer] {
					t.Errorf("%s: the answer %q isn't one of the pieces", lesson.Slug, answer)
				}
			}
		}
	}
}

func TestCodeIsFormatted(t *testing.T) {
	files := map[string]string{}
	for _, lesson := range lessons(t) {
		files[lesson.Slug+"/starter.go"] = lesson.Starter
		files[lesson.Slug+"/test.go"] = lesson.Test
		files[lesson.Slug+"/solution.go"] = lesson.Solution
		for i, match := range examples.FindAllStringSubmatch("\n"+lesson.Text, -1) {
			files[lesson.Slug+"/example"+strconv.Itoa(i+1)+".go"] = match[1] + "\n"
		}
		for i, match := range tries.FindAllStringSubmatch("\n"+lesson.Text, -1) {
			files[lesson.Slug+"/answer"+strconv.Itoa(i+1)+".go"] = match[3] + "\n"
		}
		for i, match := range slices.Concat(guesses.FindAllStringSubmatch("\n"+lesson.Text, -1), traces.FindAllStringSubmatch("\n"+lesson.Text, -1)) {
			files[lesson.Slug+"/guess"+strconv.Itoa(i+1)+".go"] = match[1] + "\n"
		}
	}

	// The gofmt that comes with this Go, as an older one can't read new syntax.
	root, err := goCommand(".", nil, "env", "GOROOT")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(filepath.Join(root, "bin", "gofmt"), "-l", ".")
	cmd.Dir = module(t, files)
	output, err := cmd.CombinedOutput()
	if err != nil || len(output) > 0 {
		t.Errorf("gofmt would change these files: %v\n%s", err, output)
	}
}

func TestQuizzesHaveOneAnswerAndAReason(t *testing.T) {
	for _, lesson := range lessons(t) {
		for _, match := range quizzes.FindAllStringSubmatch("\n"+lesson.Text, -1) {
			quiz := match[1]
			if strings.Count(quiz, "\n- [x] ") != 1 || strings.Count(quiz, "\n- [ ] ") < 1 || !strings.Contains(quiz, "\n> ") {
				t.Errorf("%s: this quiz needs one right answer, a wrong one, and a reason:\n%s", lesson.Slug, quiz)
			}
		}
	}
}

// An answer may only use what its lesson, or one before it, has shown. A hint
// doesn't count, because nobody should need one to hear that a function exists.
func TestAnswersOnlyUseWhatWasTaught(t *testing.T) {
	shower, err := newShower("show")
	if err != nil {
		t.Fatal(err)
	}

	taught := ""
	for _, lesson := range lessons(t) {
		text := "\n" + lesson.Text
		for i, match := range tries.FindAllStringSubmatchIndex(text, -1) {
			before := taught + spoilers.ReplaceAllString(text[:match[5]], "")
			for _, name := range untaught(t, shower, text[match[6]:match[7]], before) {
				t.Errorf("%s: challenge %d needs %s, which hasn't come up yet", lesson.Slug, i+1, name)
			}
		}

		taught += spoilers.ReplaceAllString(text, "") + "\n" + lesson.Starter
		for _, name := range untaught(t, shower, lesson.Solution, taught) {
			t.Errorf("%s: the exercise needs %s, which hasn't come up yet", lesson.Slug, name)
		}
	}
}

// untaught returns the functions, methods, and names from other packages that
// code uses, and the text in taught doesn't mention.
func untaught(t *testing.T, shower *shower, code, taught string) []string {
	t.Helper()

	file, err := parser.ParseFile(shower.fset, "answer.go", code, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Uses: map[*ast.Ident]types.Object{}}
	config := types.Config{Importer: shower.importer}
	if _, err := config.Check("answer", shower.fset, []*ast.File{file}, info); err != nil {
		t.Fatal(err)
	}

	missing := map[string]bool{}
	for _, object := range info.Uses {
		name, boundary := object.Name(), `\b`
		switch object := object.(type) {
		case *types.Builtin:
		case *types.Func, *types.Const, *types.TypeName, *types.Var:
			if object.Pkg() == nil || object.Pkg().Name() == file.Name.Name || object.Pkg().Path() == "answer" {
				continue
			}
			if function, ok := object.(*types.Func); ok && function.Signature().Recv() != nil {
				name, boundary = "."+name, ""
			} else if object.Parent() == object.Pkg().Scope() {
				name = object.Pkg().Name() + "." + name
			}
		default:
			continue
		}
		if !regexp.MustCompile(boundary + regexp.QuoteMeta(name) + `\b`).MatchString(taught) {
			missing[name] = true
		}
	}

	return slices.Sorted(maps.Keys(missing))
}
