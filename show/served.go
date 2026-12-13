package exercise

import (
	"bytes"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
)

// _serve makes h record each request it answers. It's in its own file because
// net/http is a big download, which only some lessons need.
func _serve(h http.Handler) _served {
	return _served{h}
}

type _served struct{ handler http.Handler }

func (s _served) ServeHTTP(w *httptest.ResponseRecorder, r *http.Request) {
	asked := r.Method + " " + r.URL.RequestURI()
	sent := _headers(r.Header)
	if r.Body != nil {
		body, _ := io.ReadAll(r.Body)
		r.Body = io.NopCloser(bytes.NewReader(body))
		if len(body) > 0 {
			asked += " " + string(body)
		}
	}

	s.handler.ServeHTTP(w, r)

	answered := strconv.Itoa(w.Code) + " " + _short(strings.TrimSpace(w.Body.String()))
	_show(_answer, asked+sent+" → "+answered+_headers(w.Header()))
}

// _headers writes out the headers that say something about a lesson.
func _headers(header http.Header) string {
	var text strings.Builder
	for _, name := range slices.Sorted(maps.Keys(header)) {
		if !slices.Contains([]string{"Accept", "Content-Type", "Content-Length", "X-Request-Id"}, name) {
			text.WriteString("  " + name + ": " + strings.Join(header[name], ", "))
		}
	}

	return text.String()
}
