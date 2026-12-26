// Package eventcatalog serves the EventCatalog site built from every module's
// services/<module>/doc. The EventCatalog build project lives in _site/
// (Go ignores "_" folders, and node_modules ships .go files).
package eventcatalog

import (
	"log/slog"
	nethttp "net/http"
	"os"
	"path"
	"strings"

	"github.com/alichz2001/gombrella/internal/conf"
	"github.com/go-kratos/kratos/v3/transport/http"
	"github.com/google/wire"
)

// ProviderSet_EventCatalog registers the catalog on the shared HTTP server.
var ProviderSet_EventCatalog = wire.NewSet(RegisterEventCatalogHandler)

// Prefix must match `base` in _site/eventcatalog.config.js.
const Prefix = "/doc/ec"

// EventCatalogHTTP marks that the EventCatalog site has been registered.
type EventCatalogHTTP struct{}

// RegisterEventCatalogHandler serves the built EventCatalog site at /doc/ec/.
func RegisterEventCatalogHandler(srv *http.Server, c *conf.Server, logger *slog.Logger) EventCatalogHTTP {
	dir := c.GetHttp().GetEventCatalogDir()
	if dir == "" {
		return EventCatalogHTTP{}
	}
	if _, err := os.Stat(path.Join(dir, "index.html")); err != nil {
		logger.Warn("event catalog not built; /doc/ec/ returns 404 until `task docs:build` runs", "dir", dir)
	}
	srv.HandlePrefix(Prefix, newHandler(dir))
	return EventCatalogHTTP{}
}

// newHandler serves EventCatalog's static output without redirects:
// a request resolves to the file itself, then "<path>.html", then
// "<path>/index.html". Folders are never listed.
func newHandler(dir string) nethttp.Handler {
	root := nethttp.Dir(dir)
	return nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
		rest, ok := strings.CutPrefix(r.URL.Path, Prefix)
		if !ok || (rest != "" && rest[0] != '/') {
			nethttp.NotFound(w, r)
			return
		}
		p := path.Clean("/" + rest)
		for _, name := range []string{p, p + ".html", path.Join(p, "index.html")} {
			f, err := root.Open(name)
			if err != nil {
				continue
			}
			st, err := f.Stat()
			if err != nil || st.IsDir() {
				_ = f.Close()
				continue
			}
			defer f.Close()
			nethttp.ServeContent(w, r, st.Name(), st.ModTime(), f)
			return
		}
		nethttp.NotFound(w, r)
	})
}
