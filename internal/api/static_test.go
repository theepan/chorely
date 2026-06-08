package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestStaticHandler_ServesIndexAtRoot(t *testing.T) {
	h := StaticHandler()

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("GET / status = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Errorf("GET / content-type = %q, want text/html", ct)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "frontend build pending") {
		t.Errorf("GET / body missing placeholder marker; got:\n%s", body)
	}
	if !strings.Contains(body, `id="root"`) {
		t.Errorf("GET / body missing root div; got:\n%s", body)
	}
}

func TestStaticHandler_SPAFallback(t *testing.T) {
	h := StaticHandler()

	for _, p := range []string{"/sam", "/alex", "/parent", "/parent/schedule"} {
		req := httptest.NewRequest(http.MethodGet, p, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("GET %s status = %d, want 200 (SPA fallback)", p, rec.Code)
		}
		if !strings.Contains(rec.Body.String(), `id="root"`) {
			t.Errorf("GET %s did not serve index.html", p)
		}
	}
}

func TestStaticHandler_MissingAsset404(t *testing.T) {
	h := StaticHandler()

	req := httptest.NewRequest(http.MethodGet, "/assets/nope.js", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("GET missing asset status = %d, want 404", rec.Code)
	}
	if strings.Contains(rec.Body.String(), `id="root"`) {
		t.Errorf("missing asset should not fall back to SPA index")
	}
}

func TestStaticHandler_DoesNotServeAPI(t *testing.T) {
	h := StaticHandler()

	req := httptest.NewRequest(http.MethodGet, "/api/children/sam/today", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("static handler GET /api/... status = %d, want 404", rec.Code)
	}
	if strings.Contains(rec.Body.String(), `id="root"`) {
		t.Errorf("static handler must not serve SPA index for /api paths")
	}
}
