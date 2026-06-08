package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// newRoutingServer builds a server with a zero-value API. Its dependencies
// (store, auth, materializer) are nil, which is fine for routing-shape tests:
// chi only takes method values when registering routes and does not invoke the
// handlers unless a matching route is hit. The tests below intentionally probe
// only paths that do not reach a dependency-using handler.
func newRoutingServer() http.Handler {
	return NewServer(&API{})
}

func TestServer_UnknownAPIPathReturnsJSON(t *testing.T) {
	srv := newRoutingServer()

	req := httptest.NewRequest(http.MethodGet, "/api/does-not-exist", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET /api/does-not-exist status = %d, want 404", rec.Code)
	}
	body := rec.Body.String()
	if strings.Contains(body, `id="root"`) {
		t.Errorf("unknown /api path returned the SPA index, want a non-HTML 404:\n%s", body)
	}
	if ct := rec.Header().Get("Content-Type"); strings.HasPrefix(ct, "text/html") {
		t.Errorf("unknown /api path content-type = %q, should not be HTML", ct)
	}
}

func TestServer_SPARouteReturnsHTML(t *testing.T) {
	srv := newRoutingServer()

	req := httptest.NewRequest(http.MethodGet, "/sam", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("GET /sam status = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Errorf("GET /sam content-type = %q, want text/html", ct)
	}
	if !strings.Contains(rec.Body.String(), `id="root"`) {
		t.Errorf("GET /sam did not serve the SPA index")
	}
}
