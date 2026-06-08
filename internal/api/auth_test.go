package api

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestHashAndVerifyPIN(t *testing.T) {
	hash, err := HashPIN("1234")
	if err != nil {
		t.Fatalf("HashPIN returned error: %v", err)
	}
	if hash == "1234" {
		t.Fatalf("HashPIN returned the plaintext PIN")
	}

	if !VerifyPINHash(hash, "1234") {
		t.Errorf("VerifyPINHash(hash, correct) = false, want true")
	}
	if VerifyPINHash(hash, "0000") {
		t.Errorf("VerifyPINHash(hash, wrong) = true, want false")
	}
	if VerifyPINHash("not-a-bcrypt-hash", "1234") {
		t.Errorf("VerifyPINHash(garbage, pin) = true, want false")
	}
}

func TestIssueAndVerifyParentToken(t *testing.T) {
	secret := []byte("test-secret")
	now := time.Date(2026, 6, 3, 12, 0, 0, 0, time.UTC)
	ttl := 12 * time.Hour

	token := issueParentToken(secret, now, ttl)
	if token == "" {
		t.Fatalf("issueParentToken returned empty string")
	}

	// Fresh token verifies within its lifetime.
	if !verifyParentToken(secret, token, now) {
		t.Errorf("fresh token failed to verify")
	}
	if !verifyParentToken(secret, token, now.Add(ttl-time.Minute)) {
		t.Errorf("token failed to verify just before expiry")
	}

	// Expired token fails.
	if verifyParentToken(secret, token, now.Add(ttl+time.Second)) {
		t.Errorf("expired token verified, want failure")
	}

	// Wrong secret fails.
	if verifyParentToken([]byte("other-secret"), token, now) {
		t.Errorf("token verified with wrong secret, want failure")
	}

	// Empty secret always fails closed.
	if verifyParentToken(nil, token, now) {
		t.Errorf("token verified with empty secret, want fail closed")
	}
	if verifyParentToken([]byte{}, token, now) {
		t.Errorf("token verified with empty secret, want fail closed")
	}

	// Tampered signature fails (flip last char).
	tampered := flipLastChar(token)
	if verifyParentToken(secret, tampered, now) {
		t.Errorf("tampered token verified, want failure")
	}
}

func TestVerifyParentTokenMalformed(t *testing.T) {
	secret := []byte("test-secret")
	now := time.Now()

	cases := []string{
		"",                       // empty
		"nodothere",              // no dot
		"abc.def.ghi",            // too many parts
		"notanumber.YWJj",        // non-numeric exp
		strconv.FormatInt(now.Add(time.Hour).Unix(), 10) + ".!!!notbase64!!!", // bad base64
		strconv.FormatInt(now.Add(time.Hour).Unix(), 10) + ".",                // empty sig
		"." + "YWJj",             // empty exp
	}
	for _, tok := range cases {
		if verifyParentToken(secret, tok, now) {
			t.Errorf("verifyParentToken(%q) = true, want false", tok)
		}
	}
}

func TestRequireParent(t *testing.T) {
	secret := []byte("test-secret")
	ttl := 12 * time.Hour
	a := &AuthService{secret: secret, cookieSecure: false, ttl: ttl}

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	handler := a.RequireParent(next)

	t.Run("no cookie", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/parent", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("status = %d, want 401", rec.Code)
		}
		if !strings.Contains(rec.Body.String(), `"unauthorized"`) {
			t.Errorf("body = %q, want unauthorized error JSON", rec.Body.String())
		}
	})

	t.Run("valid cookie", func(t *testing.T) {
		now := time.Now()
		token := issueParentToken(secret, now, ttl)
		req := httptest.NewRequest(http.MethodGet, "/parent", nil)
		req.AddCookie(&http.Cookie{Name: parentCookieName, Value: token})
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Errorf("status = %d, want 200", rec.Code)
		}
	})

	t.Run("expired cookie", func(t *testing.T) {
		past := time.Now().Add(-24 * time.Hour)
		token := issueParentToken(secret, past, time.Hour) // already expired
		req := httptest.NewRequest(http.MethodGet, "/parent", nil)
		req.AddCookie(&http.Cookie{Name: parentCookieName, Value: token})
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("status = %d, want 401", rec.Code)
		}
	})

	t.Run("invalid cookie", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/parent", nil)
		req.AddCookie(&http.Cookie{Name: parentCookieName, Value: "garbage.token"})
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("status = %d, want 401", rec.Code)
		}
	})
}

func TestSetAndClearParentCookie(t *testing.T) {
	rec := httptest.NewRecorder()
	setParentCookie(rec, "tok", true, time.Hour)
	res := rec.Result()
	cookies := res.Cookies()
	if len(cookies) != 1 {
		t.Fatalf("got %d cookies, want 1", len(cookies))
	}
	c := cookies[0]
	if c.Name != parentCookieName || c.Value != "tok" {
		t.Errorf("cookie = %s=%s, want %s=tok", c.Name, c.Value, parentCookieName)
	}
	if !c.HttpOnly {
		t.Errorf("cookie not HttpOnly")
	}
	if !c.Secure {
		t.Errorf("cookie not Secure when secure=true")
	}
	if c.SameSite != http.SameSiteLaxMode {
		t.Errorf("cookie SameSite = %v, want Lax", c.SameSite)
	}
	if c.Path != "/" {
		t.Errorf("cookie Path = %q, want /", c.Path)
	}
	if c.MaxAge <= 0 {
		t.Errorf("cookie MaxAge = %d, want > 0", c.MaxAge)
	}

	rec2 := httptest.NewRecorder()
	clearParentCookie(rec2, false)
	cleared := rec2.Result().Cookies()
	if len(cleared) != 1 {
		t.Fatalf("got %d cleared cookies, want 1", len(cleared))
	}
	if cleared[0].MaxAge >= 0 {
		t.Errorf("cleared cookie MaxAge = %d, want < 0", cleared[0].MaxAge)
	}
}

// flipLastChar returns s with its final character changed, to simulate a
// tampered token signature.
func flipLastChar(s string) string {
	if s == "" {
		return "x"
	}
	last := s[len(s)-1]
	repl := byte('A')
	if last == 'A' {
		repl = 'B'
	}
	return s[:len(s)-1] + string(repl)
}
