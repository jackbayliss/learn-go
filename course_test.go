package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

var (
	examples = regexp.MustCompile("(?s)\n```go run\n(.*?)\n```")
	tries    = regexp.MustCompile("(?s)\n```go try\n(.*?)\n```\n\n```want\n(.*?)\n```\n\n```go answer\n(.*?)\n```")
	quizzes  = regexp.MustCompile("(?s)\n```quiz\n(.*?)\n```")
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
		t.Fatal("the course has no lessons")
	}

	return all
}

// module writes files into a new Go module and returns its directory.
func module(t *testing.T, files map[string]string) string {
	t.Helper()

	dir := t.TempDir()
	files["go.mod"] = "module check\n\ngo 1.27\n"
	for name, content := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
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

func TestChallengesPrintWhatTheyAskFor(t *testing.T) {
	answers, wants := map[string]string{}, map[string]string{}
	for _, lesson := range lessons(t) {
		found := tries.FindAllStringSubmatch("\n"+lesson.Text, -1)
		if len(found) != strings.Count(lesson.Text, "```go try\n") {
			t.Errorf("%s: every go try block needs a want block and a go answer block after it", lesson.Slug)
		}
		for i, match := range found {
			name := lesson.Slug + "-" + strconv.Itoa(i+1)
			answers[name+"/main.go"], wants[name] = match[3]+"\n", match[2]
		}
	}

	dir := module(t, answers)
	bin := filepath.Join(dir, "bin")
	cmd := exec.Command("go", "build", "-o", bin+string(filepath.Separator), "./...")
	cmd.Dir = dir
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, output)
	}

	for name, want := range wants {
		programs, err := filepath.Glob(filepath.Join(bin, name+"*"))
		if err != nil || len(programs) == 0 {
			t.Fatalf("%s wasn't built: %v", name, err)
		}
		output, err := exec.Command(programs[0]).CombinedOutput()
		if got := strings.TrimSpace(string(output)); err != nil || got != want {
			t.Errorf("%s: the answer printed %q, but the challenge wants %q: %v", name, got, want, err)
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
	}

	cmd := exec.Command("gofmt", "-l", ".")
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
