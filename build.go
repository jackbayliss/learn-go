package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

// The standard library packages that lessons may import. The core ones load
// with the page, and the rest only when some code needs them.
var (
	corePackages = []string{
		"bufio", "bytes", "cmp", "context", "errors", "fmt", "io", "iter", "maps", "math", "math/rand/v2", "os",
		"reflect", "slices", "sort", "strconv", "strings", "sync", "sync/atomic", "testing", "time", "unicode", "unicode/utf8",
	}
	extraPackages = []string{"encoding/json", "log", "log/slog", "net/http", "net/http/httptest", "net/url", "regexp"}
)

// Asset is a gzipped file that the page downloads once and keeps.
type Asset struct {
	File  string `json:"file"`
	Bytes int    `json:"bytes"`
}

// build writes the whole site to dist.
func build(dist string) error {
	parts, err := loadCourse("course")
	if err != nil {
		return err
	}

	shower, err := newShower("show")
	if err != nil {
		return err
	}
	var lessons []*Lesson
	for _, part := range parts {
		for i := range part.Lessons {
			lesson := &part.Lessons[i]
			if lesson.Show, err = shower.show(*lesson); err != nil {
				return fmt.Errorf("%s.md: %w", lesson.Slug, err)
			}
			lessons = append(lessons, lesson)
		}
	}
	if err := shower.expect(lessons, filepath.Join(".cache", "checks.json")); err != nil {
		return err
	}

	version, err := goCommand(".", nil, "env", "GOVERSION")
	if err != nil {
		return err
	}
	pinned, err := os.ReadFile(filepath.Join("framework", "go.sum"))
	if err != nil {
		return err
	}
	cache := filepath.Join(".cache", fmt.Sprintf("%s-%x", version, sha256.Sum256(pinned))[:len(version)+9])
	assets, err := toolchain(cache)
	if err != nil {
		return err
	}

	if err := os.RemoveAll(dist); err != nil {
		return err
	}
	if err := os.CopyFS(dist, os.DirFS("web")); err != nil {
		return err
	}
	if err := os.CopyFS(filepath.Join(dist, "assets"), os.DirFS(filepath.Join(cache, "assets"))); err != nil {
		return err
	}

	root, err := goCommand(".", nil, "env", "GOROOT")
	if err != nil {
		return err
	}
	support, err := os.ReadFile(filepath.Join(root, "lib", "wasm", "wasm_exec.js"))
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dist, "wasm_exec.js"), support, 0o644); err != nil {
		return err
	}
	if err := writeLicenses(filepath.Join(dist, "licenses.txt"), root); err != nil {
		return err
	}

	return writeJSON(filepath.Join(dist, "course.json"), map[string]any{
		"go":     strings.TrimPrefix(version, "go"),
		"parts":  parts,
		"assets": assets,
		"show":   shower.helpers,
	})
}

// toolchain compiles Go's own compiler, linker, and formatter to WebAssembly
// and packs the standard library and go-framework. That takes a minute or two,
// so it keeps the result in cache until one of their versions changes.
func toolchain(cache string) (map[string]Asset, error) {
	manifest := filepath.Join(cache, "manifest.json")
	assets := map[string]Asset{}

	raw, err := os.ReadFile(manifest)
	if err == nil {
		return assets, json.Unmarshal(raw, &assets)
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}

	fmt.Println("Building the Go compiler for the browser. This takes a minute or two, the first time only.")
	dir := filepath.Join(cache, "assets")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}

	for _, name := range []string{"compile", "link", "gofmt"} {
		fmt.Println("  building", name)
		output := filepath.Join(cache, name+".wasm")
		if _, err := goCommand(".", wasm, "build", "-trimpath", "-ldflags=-s -w", "-o", output, "cmd/"+name); err != nil {
			return nil, err
		}
		program, err := os.ReadFile(output)
		if err != nil {
			return nil, err
		}
		if assets[name], err = writeAsset(dir, name, program); err != nil {
			return nil, err
		}
		if err := os.Remove(output); err != nil {
			return nil, err
		}
	}

	fmt.Println("  packing the standard library and go-framework")
	core, err := exports(".", corePackages)
	if err != nil {
		return nil, err
	}
	extra, err := exports(".", extraPackages)
	if err != nil {
		return nil, err
	}
	framework, err := exports("framework", []string{"."})
	if err != nil {
		return nil, err
	}
	// Each pack holds only what the ones before it don't.
	for name := range core {
		delete(extra, name)
		delete(framework, name)
	}
	for name := range extra {
		delete(framework, name)
	}
	for name, packages := range map[string]map[string]string{"core": core, "extra": extra, "framework": framework} {
		packed, err := pack(packages)
		if err != nil {
			return nil, err
		}
		if assets[name], err = writeAsset(dir, name, packed); err != nil {
			return nil, err
		}
	}

	return assets, writeJSON(manifest, assets)
}

var wasm = []string{"GOOS=js", "GOARCH=wasm"}

// exports compiles packages, as seen from the module in dir, and everything
// they import. It returns the compiled file of each.
func exports(dir string, packages []string) (map[string]string, error) {
	args := append([]string{"list", "-export", "-deps", "-trimpath", "-gcflags=all=-dwarf=false", "-f", "{{if .Export}}{{.ImportPath}}={{.Export}}{{end}}"}, packages...)
	output, err := goCommand(dir, wasm, args...)
	if err != nil {
		return nil, err
	}

	files := map[string]string{}
	for line := range strings.Lines(output) {
		if name, file, ok := strings.Cut(strings.TrimSpace(line), "="); ok {
			files[name] = file
		}
	}

	return files, nil
}

// pack joins files into one: the length of a JSON index, the index of names
// and sizes, then the files in that order. Names are sorted so the same files
// always pack the same way.
func pack(files map[string]string) ([]byte, error) {
	type entry struct {
		Name string `json:"name"`
		Size int    `json:"size"`
	}
	var index []entry
	var content bytes.Buffer
	for _, name := range slices.Sorted(maps.Keys(files)) {
		raw, err := os.ReadFile(files[name])
		if err != nil {
			return nil, err
		}
		index = append(index, entry{name, len(raw)})
		content.Write(raw)
	}

	header, err := json.Marshal(index)
	if err != nil {
		return nil, err
	}
	packed := binary.LittleEndian.AppendUint32(nil, uint32(len(header)))

	return append(append(packed, header...), content.Bytes()...), nil
}

// writeAsset gzips content into dir, under a name that changes with it so a
// browser never keeps a stale copy.
func writeAsset(dir, name string, content []byte) (Asset, error) {
	var compressed bytes.Buffer
	writer, err := gzip.NewWriterLevel(&compressed, gzip.BestCompression)
	if err != nil {
		return Asset{}, err
	}
	if _, err := writer.Write(content); err != nil {
		return Asset{}, err
	}
	if err := writer.Close(); err != nil {
		return Asset{}, err
	}

	sum := sha256.Sum256(content)
	file := fmt.Sprintf("%s.%x.bin", name, sum[:6])

	return Asset{File: "assets/" + file, Bytes: compressed.Len()}, os.WriteFile(filepath.Join(dir, file), compressed.Bytes(), 0o644)
}

func writeJSON(path string, value any) error {
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}

	return os.WriteFile(path, raw, 0o644)
}

// writeLicenses collects the licence of everything that the page ships.
func writeLicenses(path, root string) error {
	output, err := goCommand("framework", wasm, "list", "-deps", "-f", "{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}}={{.Dir}}{{end}}{{end}}", ".")
	if err != nil {
		return err
	}

	var text strings.Builder
	for _, line := range slices.Concat([]string{"Go=" + root}, slices.Compact(slices.Sorted(strings.SplitSeq(output, "\n")))) {
		name, dir, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		files, err := filepath.Glob(filepath.Join(dir, "LICEN[SC]E*"))
		if err != nil {
			return err
		}
		if len(files) == 0 {
			return fmt.Errorf("%s has no licence file in %s", name, dir)
		}
		for _, file := range files {
			raw, err := os.ReadFile(file)
			if err != nil {
				return err
			}
			fmt.Fprintf(&text, "%s\n\n%s\n\n", name, strings.TrimSpace(string(raw)))
		}
	}

	return os.WriteFile(path, []byte(text.String()), 0o644)
}

// goCommand runs the go command in dir with extra environment variables and
// returns what it printed.
func goCommand(dir string, env []string, args ...string) (string, error) {
	var stdout, stderr bytes.Buffer
	cmd := exec.Command("go", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("go %s: %w\n%s", args[0], err, stderr.String())
	}

	return strings.TrimSpace(stdout.String()), nil
}
