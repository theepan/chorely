// Package api provides the HTTP layer for the Chorely app, including parent
// PIN authentication.
package api

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"

	"github.com/theepan/chorely/internal/store"
)

// parentCookieName is the name of the cookie that carries the signed parent
// session token.
const parentCookieName = "chorely_parent"

// pinHashConfigKey is the config key under which the bcrypt-hashed parent PIN
// is stored.
const pinHashConfigKey = "pin_hash"

// HashPIN returns a bcrypt hash of the given PIN using the default cost.
func HashPIN(pin string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(pin), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// VerifyPINHash reports whether pin matches the given bcrypt hash.
func VerifyPINHash(hash, pin string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(pin)) == nil
}

// issueParentToken builds a stateless, HMAC-signed session token. The payload
// is the expiry time (now+ttl) in unix seconds; the token format is
// "<expUnix>.<base64url(HMAC_SHA256(secret, expUnix))>".
func issueParentToken(secret []byte, now time.Time, ttl time.Duration) string {
	expUnix := now.Add(ttl).Unix()
	payload := strconv.FormatInt(expUnix, 10)
	sig := signToken(secret, payload)
	return payload + "." + base64.RawURLEncoding.EncodeToString(sig)
}

// verifyParentToken reports whether token is a well-formed, correctly signed,
// and unexpired parent session token. It fails closed: an empty secret, a
// malformed token, a bad signature, or an expired token all return false.
func verifyParentToken(secret []byte, token string, now time.Time) bool {
	if len(secret) == 0 {
		return false
	}

	payload, sigB64, ok := strings.Cut(token, ".")
	if !ok {
		return false
	}
	// Reject tokens carrying extra dots (i.e. more than two parts).
	if strings.Contains(sigB64, ".") {
		return false
	}
	if payload == "" || sigB64 == "" {
		return false
	}

	expUnix, err := strconv.ParseInt(payload, 10, 64)
	if err != nil {
		return false
	}

	gotSig, err := base64.RawURLEncoding.DecodeString(sigB64)
	if err != nil {
		return false
	}

	wantSig := signToken(secret, payload)
	if !hmac.Equal(gotSig, wantSig) {
		return false
	}

	// Constant-time work done; now check expiry.
	return now.Unix() < expUnix
}

// signToken computes HMAC-SHA256(secret, payload).
func signToken(secret []byte, payload string) []byte {
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(payload))
	return mac.Sum(nil)
}

// setParentCookie writes the session cookie carrying token. The cookie is
// HttpOnly, scoped to "/", uses SameSite=Lax, and is marked Secure per the
// secure flag. MaxAge is derived from ttl.
func setParentCookie(w http.ResponseWriter, token string, secure bool, ttl time.Duration) {
	http.SetCookie(w, &http.Cookie{
		Name:     parentCookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   int(ttl.Seconds()),
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	})
}

// clearParentCookie expires the session cookie.
func clearParentCookie(w http.ResponseWriter, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     parentCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	})
}

// AuthService gates the parent area behind a PIN and a signed session cookie.
type AuthService struct {
	store        *store.Store
	secret       []byte
	cookieSecure bool
	ttl          time.Duration
}

// NewAuthService constructs an AuthService. secret signs session tokens, ttl is
// the session lifetime, and cookieSecure controls the cookie Secure attribute.
func NewAuthService(store *store.Store, secret []byte, cookieSecure bool, ttl time.Duration) *AuthService {
	return &AuthService{
		store:        store,
		secret:       secret,
		cookieSecure: cookieSecure,
		ttl:          ttl,
	}
}

// VerifyPIN reports whether pin matches the stored parent PIN. If no PIN has
// been set it returns (false, nil) — access is denied until a PIN exists.
func (a *AuthService) VerifyPIN(ctx context.Context, pin string) (bool, error) {
	hash, err := a.store.Queries().GetConfig(ctx, pinHashConfigKey)
	if err != nil {
		// No PIN configured yet: deny, but do not surface a hard error.
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, err
	}
	if hash == "" {
		return false, nil
	}
	return VerifyPINHash(hash, pin), nil
}

// RequireParent is middleware that allows the request through only if it
// carries a valid, unexpired parent session cookie. Otherwise it responds with
// 401 and a JSON error.
func (a *AuthService) RequireParent(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(parentCookieName)
		if err != nil || c.Value == "" || !verifyParentToken(a.secret, c.Value, time.Now()) {
			writeJSONError(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// HandleLogin verifies a posted PIN and, on success, issues a session cookie.
// Request body is JSON {"pin":"..."}. Responses: 200 {"ok":true} on success,
// 401 {"error":"unauthorized"} on a wrong/unset PIN, 400 on a bad body.
func (a *AuthService) HandleLogin(w http.ResponseWriter, r *http.Request) {
	var body struct {
		PIN string `json:"pin"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSONError(w, http.StatusBadRequest, "bad request")
		return
	}

	ok, err := a.VerifyPIN(r.Context(), body.PIN)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	token := issueParentToken(a.secret, time.Now(), a.ttl)
	setParentCookie(w, token, a.cookieSecure, a.ttl)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// HandleLogout clears the parent session cookie.
func (a *AuthService) HandleLogout(w http.ResponseWriter, r *http.Request) {
	clearParentCookie(w, a.cookieSecure)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// writeJSON writes v as a JSON response with the given status code.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// writeJSONError writes a JSON {"error": msg} response with the given status.
func writeJSONError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
