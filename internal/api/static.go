package api

import (
	"embed"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

// embeddedDist holds the built React single-page app. The contents are produced
// by `make web-build && make embed`; a committed placeholder index.html keeps
// this embed (and the binary) buildable before the real frontend exists.
//
//go:embed all:dist
var embeddedDist embed.FS

// StaticHandler serves the embedded SPA. Real files (assets, icons, service
// worker, manifest, etc.) are served directly; any other non-/api path falls
// back to index.html so client-side routes such as /sam or /parent load the
// app. Missing files under an assets-style path return 404 rather than the
// index, so broken asset references surface as errors.
func StaticHandler() http.Handler {
	// Strip the "dist/" prefix so paths map cleanly onto request URLs.
	sub, err := fs.Sub(embeddedDist, "dist")
	if err != nil {
		// Should never happen: dist is embedded at compile time.
		panic("api: embedded dist subtree missing: " + err.Error())
	}

	fileServer := http.FileServer(http.FS(sub))

	indexBytes, _ := fs.ReadFile(sub, "index.html")

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Never serve SPA content for API routes; this handler is the
		// catch-all and /api is mounted separately, but guard anyway.
		if strings.HasPrefix(r.URL.Path, "/api/") || r.URL.Path == "/api" {
			http.NotFound(w, r)
			return
		}

		// Clean the request path to a filesystem path (no leading slash).
		name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if name == "" || name == "." {
			serveIndex(w, r, indexBytes)
			return
		}

		// If the requested file exists in the embedded FS, serve it with the
		// right content type for special cases.
		if info, statErr := fs.Stat(sub, name); statErr == nil && !info.IsDir() {
			setStaticHeaders(w, name)
			fileServer.ServeHTTP(w, r)
			return
		}

		// Not a real file. Asset-style requests (those with a recognizable
		// file extension) are genuine 404s; everything else is an SPA route.
		if looksLikeAsset(name) {
			http.NotFound(w, r)
			return
		}

		serveIndex(w, r, indexBytes)
	})
}

// serveIndex writes the SPA shell. It falls back to a 500 only if the embedded
// index is somehow empty.
func serveIndex(w http.ResponseWriter, r *http.Request, index []byte) {
	if len(index) == 0 {
		http.Error(w, "index.html not found", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = w.Write(index)
}

// setStaticHeaders applies content types and headers for files that Go's
// mime package does not map the way browsers expect.
func setStaticHeaders(w http.ResponseWriter, name string) {
	base := path.Base(name)
	switch {
	case strings.HasSuffix(name, ".webmanifest"):
		w.Header().Set("Content-Type", "application/manifest+json")
	case base == "sw.js" || base == "service-worker.js":
		w.Header().Set("Content-Type", "text/javascript")
		w.Header().Set("Service-Worker-Allowed", "/")
	}
}

// looksLikeAsset reports whether name's final path segment carries a file
// extension, which marks it as a static asset request rather than an SPA route.
func looksLikeAsset(name string) bool {
	return path.Ext(path.Base(name)) != ""
}
