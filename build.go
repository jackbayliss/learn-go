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

	version, err := goCommand(nil, "env", "GOVERSION")
	if err != nil {
		return err
	}
	cache := filepath.Join(".cache", version)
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

	root, err := goCommand(nil, "env", "GOROOT")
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

	return writeJSON(filepath.Join(dist, "course.json"), map[string]any{
		"go":     strings.TrimPrefix(version, "go"),
		"parts":  parts,
		"assets": assets,
	})
}

// toolchain compiles Go's own compiler, linker, and formatter to WebAssembly
// and packs the standard library. That takes a minute or two, so it keeps the
// result in cache until the Go version changes.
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
		if _, err := goCommand(wasm, "build", "-trimpath", "-ldflags=-s -w", "-o", output, "cmd/"+name); err != nil {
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

	fmt.Println("  packing the standard library")
	core, err := exports(corePackages)
	if err != nil {
		return nil, err
	}
	extra, err := exports(extraPackages)
	if err != nil {
		return nil, err
	}
	for name := range core {
		delete(extra, name)
	}
	for name, packages := range map[string]map[string]string{"core": core, "extra": extra} {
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

// exports compiles packages and everything they import, and returns the
// compiled file of each.
func exports(packages []string) (map[string]string, error) {
	args := append([]string{"list", "-export", "-deps", "-trimpath", "-gcflags=all=-dwarf=false", "-f", "{{if .Export}}{{.ImportPath}}={{.Export}}{{end}}"}, packages...)
	output, err := goCommand(wasm, args...)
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

// goCommand runs the go command with extra environment variables and returns
// what it printed.
func goCommand(env []string, args ...string) (string, error) {
	var stdout, stderr bytes.Buffer
	cmd := exec.Command("go", args...)
	cmd.Env = append(os.Environ(), env...)
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("go %s: %w\n%s", args[0], err, stderr.String())
	}

	return strings.TrimSpace(stdout.String()), nil
}
