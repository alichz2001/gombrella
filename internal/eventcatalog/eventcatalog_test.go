package eventcatalog

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestEventCatalogHandler(t *testing.T) {
	dir := t.TempDir()
	for name, body := range map[string]string{
		"index.html":                  "root",
		"architecture.html":           "architecture page",
		"architecture/domains/x.txt":  "asset",
		"discover/domains/index.html": "domains",
		"_astro/app.js":               "js",
		"no-index/only-a-file.txt":    "hidden dir",
	} {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	h := newHandler(dir)

	for _, tc := range []struct {
		path     string
		status   int
		body     string
		location string
	}{
		{path: "/doc/ec/", status: 200, body: "root"},
		{path: "/doc/ec", status: 200, body: "root"},
		// The page wins over the same-named folder.
		{path: "/doc/ec/architecture", status: 200, body: "architecture page"},
		{path: "/doc/ec/discover/domains/", status: 200, body: "domains"},
		// The site links without a trailing slash; serve the folder index directly, no redirect.
		{path: "/doc/ec/discover/domains", status: 200, body: "domains"},
		{path: "/doc/ecx/index.html", status: 404},
		{path: "/doc/ec/_astro/app.js", status: 200, body: "js"},
		// No directory listings.
		{path: "/doc/ec/no-index/", status: 404},
		{path: "/doc/ec/missing", status: 404},
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))
		if rec.Code != tc.status {
			t.Errorf("%s: status %d, want %d", tc.path, rec.Code, tc.status)
			continue
		}
		if tc.body != "" {
			if b, _ := io.ReadAll(rec.Body); string(b) != tc.body {
				t.Errorf("%s: body %q, want %q", tc.path, b, tc.body)
			}
		}
		if tc.location != "" && rec.Header().Get("Location") != tc.location {
			t.Errorf("%s: Location %q, want %q", tc.path, rec.Header().Get("Location"), tc.location)
		}
	}
}
