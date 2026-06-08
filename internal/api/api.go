package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/theepan/chorely/internal/jobs"
	"github.com/theepan/chorely/internal/store"
)

// API is the HTTP layer for the Chorely app. It owns the store, the parent
// auth service, the materializer (used to re-materialize after schedule edits),
// the app timezone, and the materialization horizon.
type API struct {
	store       *store.Store
	auth        *AuthService
	mat         *jobs.Materializer
	loc         *time.Location
	horizonDays int
}

// New constructs an API. loc is the app timezone used for "today" and calendar
// boundaries; horizonDays is how far ahead schedule edits re-materialize.
func New(s *store.Store, auth *AuthService, mat *jobs.Materializer, loc *time.Location, horizonDays int) *API {
	return &API{
		store:       s,
		auth:        auth,
		mat:         mat,
		loc:         loc,
		horizonDays: horizonDays,
	}
}

// Routes returns a chi router mounting every /api endpoint. It is intended to be
// mounted at the server root (the routes carry their own /api prefix).
func (a *API) Routes() chi.Router {
	r := chi.NewRouter()

	r.Route("/api", func(r chi.Router) {
		// Children endpoints are open (no auth), keyed by slug.
		r.Route("/children/{slug}", func(r chi.Router) {
			r.Get("/", a.handleChild)
			r.Get("/today", a.handleToday)
			r.Post("/assignments/{id}/toggle", a.handleToggle)
			r.Get("/calendar", a.handleCalendar)
			r.Get("/calendar/{date}", a.handleCalendarDay)
			r.Get("/rewards", a.handleChildRewards)
			r.Post("/redeem", a.handleRedeem)
		})

		// Parent endpoints. Login/logout are open; everything else requires the
		// parent session cookie.
		r.Route("/parent", func(r chi.Router) {
			r.Post("/login", a.auth.HandleLogin)
			r.Post("/logout", a.auth.HandleLogout)

			r.Group(func(r chi.Router) {
				r.Use(a.auth.RequireParent)

				r.Get("/children", a.handleChildrenList)
				r.Post("/children", a.handleChildCreate)
				r.Put("/children/{id}", a.handleChildUpdate)
				r.Delete("/children/{id}", a.handleChildDelete)

				r.Get("/schedule", a.handleSchedule)
				r.Post("/schedule/toggle", a.handleScheduleToggle)

				r.Get("/catalog", a.handleCatalogList)
				r.Post("/catalog", a.handleCatalogCreate)
				r.Put("/catalog/{id}", a.handleCatalogUpdate)
				r.Delete("/catalog/{id}", a.handleCatalogDelete)

				r.Get("/rewards", a.handleRewardsList)
				r.Post("/rewards", a.handleRewardsCreate)
				r.Put("/rewards/{id}", a.handleRewardsUpdate)
				r.Delete("/rewards/{id}", a.handleRewardsDelete)
			})
		})
	})

	return r
}

// writeJSON writes v as a JSON response with the given status code.
//
// Note: a writeJSON helper also exists in auth.go (same package); this file
// reuses it. The shared writeErr below mirrors writeJSONError's shape.

// writeErr writes a JSON {"error": msg} response with the given status code.
func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// decodeJSON decodes a JSON request body into v, rejecting unknown fields and
// trailing data. It returns an error suitable for a 400 response.
func decodeJSON(r *http.Request, v any) error {
	dec := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return err
	}
	// Reject trailing content (e.g. a second JSON object).
	if dec.More() {
		return errors.New("unexpected trailing data in request body")
	}
	return nil
}

// monthRe matches the YYYY-MM month query parameter.
var monthRe = regexp.MustCompile(`^(\d{4})-(\d{2})$`)

// parseMonth parses a "YYYY-MM" string into the first day of that month in loc.
// An empty string yields the current month in loc. It returns an error on a
// malformed value or an out-of-range month.
func parseMonth(s string, loc *time.Location) (time.Time, error) {
	if s == "" {
		now := time.Now().In(loc)
		return time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, loc), nil
	}
	t, err := time.ParseInLocation("2006-01", s, loc)
	if err != nil {
		return time.Time{}, fmt.Errorf("bad month %q: %w", s, err)
	}
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, loc), nil
}

// slugRe matches characters to strip/replace when generating a slug.
var (
	slugNonAlnum = regexp.MustCompile(`[^a-z0-9]+`)
	slugTrim     = regexp.MustCompile(`^-+|-+$`)
)

// slugify converts a title into a URL-safe slug: lowercased, non-alphanumeric
// runs collapsed to single hyphens, and leading/trailing hyphens trimmed.
func slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = slugNonAlnum.ReplaceAllString(s, "-")
	s = slugTrim.ReplaceAllString(s, "")
	return s
}
