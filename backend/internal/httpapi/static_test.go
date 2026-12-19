package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"
)

func TestStaticRoutes(t *testing.T) {
	files := fstest.MapFS{
		"analyze.html":           {Data: []byte("<h1>Analyze</h1>")},
		"index.html":             {Data: []byte("<h1>Home</h1>")},
		"_app/immutable/main.js": {Data: []byte("app()")},
		"ia.svg":                 {Data: []byte("<svg/>")},
		"example.jpg":            {Data: []byte("example")},
		"private.txt":            {Data: []byte("private")},
	}
	router := NewRouter(nil, UploadLimits{}, http.FS(files))
	for _, tc := range []struct {
		path   string
		status int
		body   string
	}{
		{"/", 200, "<h1>Home</h1>"},
		{"/analyze", 200, "<h1>Analyze</h1>"},
		{"/_app/immutable/main.js", 200, "app()"},
		{"/ia.svg", 200, "<svg/>"},
		{"/example.jpg", 200, "example"},
		{"/_app/immutable/", 404, ""},
		{"/_app/missing.js", 404, ""},
		{"/_app/../private.txt", 404, ""},
		{"/api/unknown", 404, "404 page not found"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if rec.Code != tc.status || rec.Body.String() != tc.body {
				t.Errorf("got %d %q, want %d %q", rec.Code, rec.Body.String(), tc.status, tc.body)
			}
		})
	}
}
