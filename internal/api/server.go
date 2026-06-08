package api

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// NewServer assembles the top-level HTTP handler: request-scoped middleware, the
// /api router, and the embedded SPA as the catch-all.
//
// a.Routes() already roots its endpoints under /api (e.g. /api/children/{slug}/
// today), so it is mounted at "/" rather than "/api" to avoid an /api/api
// prefix. The static handler then handles every non-/api path.
func NewServer(a *API) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(30 * time.Second))

	// API routes (self-prefixed with /api).
	r.Mount("/", a.Routes())

	// SPA / static assets as the catch-all for everything not under /api.
	r.NotFound(StaticHandler().ServeHTTP)

	return r
}
