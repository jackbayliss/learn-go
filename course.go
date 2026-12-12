package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Part is a group of lessons. Soon names the lessons that aren't written yet.
type Part struct {
	Title   string   `json:"title"`
	Lessons []Lesson `json:"lessons"`
	Soon    []string `json:"soon"`
}

// Lesson is one directory in course.
type Lesson struct {
	Slug     string `json:"slug"`
	Title    string `json:"title"`
	Text     string `json:"text"`
	Starter  string `json:"starter"`
	Test     string `json:"test"`
	Solution string `json:"solution"`
}

// loadCourse reads the parts in dir/outline.json and their lessons.
func loadCourse(dir string) ([]Part, error) {
	raw, err := os.ReadFile(filepath.Join(dir, "outline.json"))
	if err != nil {
		return nil, err
	}

	var outline []struct {
		Title   string
		Lessons []string
		Soon    []string
	}
	if err := json.Unmarshal(raw, &outline); err != nil {
		return nil, fmt.Errorf("outline.json: %w", err)
	}

	parts := make([]Part, 0, len(outline))
	for _, entry := range outline {
		part := Part{Title: entry.Title, Lessons: []Lesson{}, Soon: entry.Soon}
		for _, slug := range entry.Lessons {
			lesson, err := loadLesson(dir, slug)
			if err != nil {
				return nil, err
			}
			part.Lessons = append(part.Lessons, lesson)
		}
		parts = append(parts, part)
	}

	return parts, nil
}

func loadLesson(dir, slug string) (Lesson, error) {
	lesson := Lesson{Slug: slug}

	// The Go files end in .txt so the go command leaves them alone: a
	// starter is meant to fail, and it declares the same names as its solution.
	files := map[string]*string{
		"lesson.md":            &lesson.Text,
		"starter.go.txt":       &lesson.Starter,
		"exercise_test.go.txt": &lesson.Test,
		"solution.go.txt":      &lesson.Solution,
	}
	for name, content := range files {
		raw, err := os.ReadFile(filepath.Join(dir, slug, name))
		if err != nil {
			return Lesson{}, err
		}
		*content = strings.ReplaceAll(string(raw), "\r\n", "\n")
	}

	heading, text, _ := strings.Cut(lesson.Text, "\n")
	title, ok := strings.CutPrefix(heading, "# ")
	if !ok {
		return Lesson{}, fmt.Errorf("%s: lesson.md must start with a # title", slug)
	}
	lesson.Title, lesson.Text = title, strings.TrimSpace(text)

	return lesson, nil
}
