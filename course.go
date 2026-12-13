package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Part is a group of lessons. Win says what you can do after it, and Soon names the lessons that aren't written yet.
type Part struct {
	Title   string   `json:"title"`
	Win     string   `json:"win"`
	Lessons []Lesson `json:"lessons"`
	Soon    []string `json:"soon"`
}

// Lesson is one Markdown file in course: a # title, the text, and then the
// exercise in code blocks marked "go starter", "go test", and "go solution".
type Lesson struct {
	Slug     string `json:"slug"`
	Title    string `json:"title"`
	Text     string `json:"text"`
	Starter  string `json:"starter"`
	Test     string `json:"test"`
	Solution string `json:"solution"`
	// Show is Test, changed to show what the learner's functions gave back.
	Show string `json:"show"`
	// Checks says what the tests pass in, and what they want back.
	Checks []Check `json:"checks"`
}

// loadCourse reads the parts in dir/outline.json and their lessons.
func loadCourse(dir string) ([]Part, error) {
	raw, err := os.ReadFile(filepath.Join(dir, "outline.json"))
	if err != nil {
		return nil, err
	}

	var outline []struct {
		Title   string   `json:"title"`
		Win     string   `json:"win"`
		Lessons []string `json:"lessons"`
		Soon    []string `json:"soon"`
	}
	if err := json.Unmarshal(raw, &outline); err != nil {
		return nil, fmt.Errorf("outline.json: %w", err)
	}

	parts := make([]Part, 0, len(outline))
	for _, entry := range outline {
		part := Part{Title: entry.Title, Win: entry.Win, Lessons: []Lesson{}, Soon: entry.Soon}
		for _, slug := range entry.Lessons {
			raw, err := os.ReadFile(filepath.Join(dir, slug+".md"))
			if err != nil {
				return nil, err
			}
			lesson, err := parseLesson(slug, string(raw))
			if err != nil {
				return nil, fmt.Errorf("%s.md: %w", slug, err)
			}
			part.Lessons = append(part.Lessons, lesson)
		}
		parts = append(parts, part)
	}

	return parts, nil
}

func parseLesson(slug, text string) (Lesson, error) {
	lesson := Lesson{Slug: slug}
	text = strings.ReplaceAll(text, "\r\n", "\n")

	var err error
	if lesson.Starter, text, err = cutBlock(text, "go starter"); err != nil {
		return Lesson{}, err
	}
	if lesson.Test, text, err = cutBlock(text, "go test"); err != nil {
		return Lesson{}, err
	}
	if lesson.Solution, text, err = cutBlock(text, "go solution"); err != nil {
		return Lesson{}, err
	}

	heading, text, _ := strings.Cut(text, "\n")
	title, ok := strings.CutPrefix(heading, "# ")
	if !ok {
		return Lesson{}, fmt.Errorf("the first line must be a # title")
	}
	lesson.Title, lesson.Text = title, strings.TrimSpace(text)

	return lesson, nil
}

// cutBlock returns the code in text's block marked info, and text without it.
func cutBlock(text, info string) (code, rest string, err error) {
	before, after, found := strings.Cut(text, "\n```"+info+"\n")
	code, after, closed := strings.Cut(after, "\n```")
	if !found || !closed {
		return "", "", fmt.Errorf("there is no ```%s block", info)
	}

	return code + "\n", before + after, nil
}
