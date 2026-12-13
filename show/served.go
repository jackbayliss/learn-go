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
	if r.Body != nil {
		body, _ := io.ReadAll(r.Body)
		r.Body = io.NopCloser(bytes.NewReader(body))
		if len(body) > 0 {
			asked += " " + string(body)
		}
	}

	s.handler.ServeHTTP(w, r)

	said := asked + " → " + strconv.Itoa(w.Code) + " " + _short(strings.TrimSpace(w.Body.String()))
	for _, name := range slices.Sorted(maps.Keys(w.Header())) {
		if !slices.Contains([]string{"Content-Type", "Content-Length", "X-Request-Id"}, name) {
			said += "  " + name + ": " + strings.Join(w.Header()[name], ", ")
		}
	}
	_show(_answer, said)
}
