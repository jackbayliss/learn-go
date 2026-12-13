package main

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// Check is one test, with the calls it makes and what each should give back.
type Check struct {
	Name  string   `json:"name"`
	Calls []string `json:"calls"`
}

// expect fills in each lesson's Checks by running its tests against its
// solution. It keeps the results in the file at cache, and only runs the
// lessons that have changed.
func (s *shower) expect(lessons []*Lesson, cache string) error {
	known := map[string][]Check{}
	raw, err := os.ReadFile(cache)
	if err == nil {
		err = json.Unmarshal(raw, &known)
	}
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}

	results, changed := map[string][]Check{}, []*Lesson{}
	for _, lesson := range lessons {
		if checks, ok := known[s.key(lesson)]; ok {
			results[s.key(lesson)], lesson.Checks = checks, checks
			continue
		}
		changed = append(changed, lesson)
	}
	if len(changed) == 0 {
		return nil
	}

	fmt.Println("Working out what the tests pass in. This takes a moment when lessons have changed.")
	if err := s.runSolutions(changed); err != nil {
		return err
	}
	for _, lesson := range changed {
		results[s.key(lesson)] = lesson.Checks
	}
	if err := os.MkdirAll(filepath.Dir(cache), 0o755); err != nil {
		return err
	}

	return writeJSON(cache, results)
}

// key changes whenever what a lesson's tests show could change.
func (s *shower) key(lesson *Lesson) string {
	sum := sha256.Sum256([]byte(lesson.Solution + lesson.Show + s.helpers["calls"] + s.helpers["served"]))

	return fmt.Sprintf("%s-%x", lesson.Slug, sum[:8])
}

func (s *shower) runSolutions(lessons []*Lesson) error {
	dir, err := os.MkdirTemp("", "learn-go")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)

	files, err := frameworkModule("check")
	if err != nil {
		return err
	}
	bySlug := map[string]*Lesson{}
	for _, lesson := range lessons {
		bySlug[lesson.Slug] = lesson
		files[lesson.Slug+"/exercise.go"] = lesson.Solution
		files[lesson.Slug+"/exercise_test.go"] = lesson.Show
		files[lesson.Slug+"/calls_test.go"] = s.helpers["calls"]
		if strings.Contains(lesson.Show, "_serve(") {
			files[lesson.Slug+"/served_test.go"] = s.helpers["served"]
		}
	}
	if err := writeFiles(dir, files); err != nil {
		return err
	}

	cmd := exec.Command("go", "test", "-vet=off", "-trimpath", "-json", "./...")
	cmd.Dir = dir
	output, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("the solutions don't pass their tests: %w\n%s", err, output)
	}

	decoder := json.NewDecoder(strings.NewReader(string(output)))
	for decoder.More() {
		var event struct{ Action, Package, Test, Output string }
		if err := decoder.Decode(&event); err != nil {
			return err
		}
		lesson := bySlug[strings.TrimPrefix(event.Package, "check/")]
		if lesson == nil || event.Test == "" || strings.Contains(event.Test, "/") {
			continue
		}
		if event.Action == "run" {
			lesson.Checks = append(lesson.Checks, Check{Name: event.Test, Calls: []string{}})
		}
		if call, ok := strings.CutPrefix(event.Output, "⇒ "); ok {
			check := &lesson.Checks[len(lesson.Checks)-1]
			check.Calls = append(check.Calls, temporary.ReplaceAllString(strings.TrimSpace(call), ""))
		}
	}

	return nil
}

// temporary matches the folder that t.TempDir makes, which is different on
// every computer.
var temporary = regexp.MustCompile(`[^\s"]*Test\w+[/\\]+\d+[/\\]+`)

// frameworkModule returns the files that start a module called name, which can
// import go-framework.
func frameworkModule(name string) (map[string]string, error) {
	files := map[string]string{}
	for _, file := range []string{"go.mod", "go.sum"} {
		raw, err := os.ReadFile(filepath.Join("framework", file))
		if err != nil {
			return nil, err
		}
		files[file] = strings.Replace(string(raw), "module framework", "module "+name, 1)
	}

	return files, nil
}

func writeFiles(dir string, files map[string]string) error {
	for name, content := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			return err
		}
	}

	return nil
}
