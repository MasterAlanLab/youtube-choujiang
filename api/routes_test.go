package api_test

import (
	"bytes"
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"

	"giveaway/api"
	"giveaway/configs"
	"giveaway/pkg/database"
	"giveaway/pkg/repo"
	"giveaway/pkg/service"

	"github.com/labstack/echo/v5"
)

type googleTransport func(*http.Request) (*http.Response, error)

func (f googleTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestGoogleCallbackCreatesOnlyAnAdminSession(t *testing.T) {
	ctx := context.Background()
	cfg := configs.Config{Driver: "sqlite", DSN: "file:" + filepath.Join(t.TempDir(), "google.db") + "?_pragma=foreign_keys(1)",
		Origins: []string{"http://localhost:1323"}, SessionTTL: time.Hour, AdminEmail: "admin@example.com",
		ClientID: "google-client", ClientSecret: "google-secret", RedirectURI: "http://localhost:1323/api/v1/auth/youtube/callback"}
	pool, err := database.Open(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = pool.Close() })
	db := repo.New(pool, cfg.Driver)
	if _, err := db.UpsertGoogleUser(ctx, repo.UpsertGoogleUserParams{ID: "legacy-owner", Email: cfg.AdminEmail}); err != nil {
		t.Fatal(err)
	}
	s := service.New(ctx, db, cfg)
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	var nonce string
	s.YT.Client.Transport = googleTransport(func(r *http.Request) (*http.Response, error) {
		response := httptest.NewRecorder()
		response.Header().Set("Content-Type", "application/json")
		if r.URL.Host == "oauth2.googleapis.com" {
			claims, err := json.Marshal(map[string]any{"iss": "https://accounts.google.com", "aud": cfg.ClientID,
				"sub": "verified-owner-subject", "nonce": nonce, "iat": time.Now().Unix(), "exp": time.Now().Add(time.Hour).Unix(),
				"email": cfg.AdminEmail, "email_verified": true, "name": "Google Owner", "picture": "https://lh3.googleusercontent.com/owner"})
			if err != nil {
				return nil, err
			}
			header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"RS256","kid":"google-key"}`))
			unsigned := header + "." + base64.RawURLEncoding.EncodeToString(claims)
			digest := sha256.Sum256([]byte(unsigned))
			signature, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, digest[:])
			if err != nil {
				return nil, err
			}
			if err := json.NewEncoder(response).Encode(map[string]any{"access_token": "google-access", "token_type": "Bearer", "expires_in": 3600,
				"id_token": unsigned + "." + base64.RawURLEncoding.EncodeToString(signature)}); err != nil {
				return nil, err
			}
		} else if r.URL.Host == "www.googleapis.com" && r.URL.Path == "/oauth2/v3/certs" {
			if err := json.NewEncoder(response).Encode(map[string]any{"keys": []map[string]string{{"kty": "RSA", "kid": "google-key", "alg": "RS256",
				"n": base64.RawURLEncoding.EncodeToString(key.N.Bytes()), "e": "AQAB"}}}); err != nil {
				return nil, err
			}
		} else {
			return nil, errors.New("unexpected Google request")
		}
		return response.Result(), nil
	})
	server := echo.New()
	api.Routes(server, s, t.TempDir())
	start := httptest.NewRecorder()
	server.ServeHTTP(start, httptest.NewRequest(http.MethodGet, "/api/v1/auth/google?return=%2Fen%2Fadmin", nil))
	destination, err := url.Parse(start.Header().Get("Location"))
	if err != nil || start.Code != http.StatusSeeOther {
		t.Fatalf("Google authorization did not start: %d %v", start.Code, err)
	}
	nonce = destination.Query().Get("nonce")
	callback := httptest.NewRequest(http.MethodGet, "/api/v1/auth/youtube/callback?state="+url.QueryEscape(destination.Query().Get("state"))+"&code=google-code", nil)
	for _, cookie := range start.Result().Cookies() {
		callback.AddCookie(cookie)
	}
	completed := httptest.NewRecorder()
	server.ServeHTTP(completed, callback)
	if completed.Code != http.StatusSeeOther || completed.Header().Get("Location") != "/en/admin" {
		t.Fatalf("Google callback failed: %d %s", completed.Code, completed.Header().Get("Location"))
	}
	var session *http.Cookie
	for _, cookie := range completed.Result().Cookies() {
		if cookie.Name == "claim_token" {
			t.Fatal("administrator login created a participant claim session")
		}
		if cookie.Name == "session_token" {
			session = cookie
		}
	}
	if session == nil || !session.HttpOnly || session.SameSite != http.SameSiteLaxMode || session.MaxAge != 3600 {
		t.Fatalf("invalid Google administrator session cookie: %+v", session)
	}
	profileRequest := httptest.NewRequest(http.MethodGet, "/api/v1/auth/session", nil)
	profileRequest.AddCookie(session)
	profile := httptest.NewRecorder()
	server.ServeHTTP(profile, profileRequest)
	var body struct {
		Data struct {
			ID, Email, Name, Avatar string
			Admin                   bool
		}
	}
	if err := json.Unmarshal(profile.Body.Bytes(), &body); err != nil || profile.Code != http.StatusOK ||
		body.Data.ID != "legacy-owner" || body.Data.Email != cfg.AdminEmail || !body.Data.Admin ||
		body.Data.Name != "Google Owner" || body.Data.Avatar != "https://lh3.googleusercontent.com/owner" {
		t.Fatalf("Google profile was not returned by the session endpoint: %s", profile.Body)
	}
}

func TestAdminAuthorizationAndCSRF(t *testing.T) {
	ctx := context.Background()
	cfg := configs.Config{
		Driver: "sqlite", DSN: "file:" + filepath.Join(t.TempDir(), "api.db") + "?_pragma=foreign_keys(1)",
		Origins: []string{"http://localhost:5173"}, SessionTTL: time.Hour, AdminEmail: "admin@example.com",
	}
	pool, err := database.Open(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = pool.Close() })
	db := repo.New(pool, cfg.Driver)
	s := service.New(ctx, db, cfg)
	server := echo.New()
	api.Routes(server, s, t.TempDir())
	send := func(method, path, body, origin string, header bool, cookie *http.Cookie) *httptest.ResponseRecorder {
		request := httptest.NewRequest(method, path, bytes.NewBufferString(body))
		request.Header.Set("Accept-Language", "zh-CN")
		request.Header.Set("Content-Type", "application/json")
		if origin != "" {
			request.Header.Set("Origin", origin)
		}
		if header {
			request.Header.Set("X-Giveaway-Request", "1")
		}
		if cookie != nil {
			request.AddCookie(cookie)
		}
		recorder := httptest.NewRecorder()
		server.ServeHTTP(recorder, request)
		return recorder
	}
	status := func(response *httptest.ResponseRecorder, want int) {
		t.Helper()
		if response.Code != want {
			t.Fatalf("got %d want %d: %s", response.Code, want, response.Body)
		}
	}
	const creds = `{"email":"admin@example.com","password":"example-long-password","admin":true}`
	status(send("GET", "/api/v1/admin/giveaways", "", "", false, nil), 401)
	status(send("POST", "/api/v1/auth/register", creds, "http://localhost:5173", true, nil), 404)
	status(send("POST", "/api/v1/auth/login", creds, "http://localhost:5173", true, nil), 404)
	makeSession := func(id, email, raw string) *http.Cookie {
		t.Helper()
		_, err := db.UpsertGoogleUser(ctx, repo.UpsertGoogleUserParams{ID: id, Email: email,
			GoogleSubject: sql.NullString{String: id, Valid: true}, DisplayName: "Google administrator", AvatarUrl: "https://lh3.googleusercontent.com/avatar", IsAdmin: true})
		if err != nil {
			t.Fatal(err)
		}
		digest := sha256.Sum256([]byte(raw))
		if err := db.CreateSession(ctx, repo.CreateSessionParams{Token: hex.EncodeToString(digest[:]), UserID: id, ExpiresAt: time.Now().Add(time.Hour).Unix()}); err != nil {
			t.Fatal(err)
		}
		return &http.Cookie{Name: "session_token", Value: raw}
	}
	foreign := makeSession("foreign-google-subject", "other@example.com", "foreign-session")
	status(send("GET", "/api/v1/admin/giveaways", "", "", false, foreign), 401)
	cookie := makeSession("owner-google-subject", cfg.AdminEmail, "owner-session")
	status(send("GET", "/api/v1/admin/giveaways", "", "", false, cookie), 200)
	profile := send("GET", "/api/v1/auth/session", "", "", false, cookie)
	var envelope struct {
		Data struct{ Email, Name, Avatar string }
	}
	if err := json.Unmarshal(profile.Body.Bytes(), &envelope); err != nil || envelope.Data.Email != cfg.AdminEmail || envelope.Data.Name != "Google administrator" || envelope.Data.Avatar != "https://lh3.googleusercontent.com/avatar" {
		t.Fatalf("Google profile missing from the administrator session: %s", profile.Body)
	}
	const prize = `{"name":"Test","kind":"code","enabled":true}`
	status(send("POST", "/api/v1/admin/prizes", prize, "http://localhost:5173", false, cookie), 403)
	status(send("POST", "/api/v1/admin/prizes", prize, "https://untrusted.example", true, cookie), 403)
	status(send("POST", "/api/v1/admin/prizes", prize, "http://localhost:5173", true, cookie), 200)
	status(send("POST", "/api/v1/me/erase", `{"confirm":true}`, "http://localhost:5173", true, nil), 404)
	status(send("POST", "/api/v1/me/erase", `{"confirm":true}`, "http://localhost:5173", true, cookie), 404)
	const claimToken = "participant-session"
	claimDigest := sha256.Sum256([]byte(claimToken))
	if err := db.CreateClaimSession(ctx, repo.CreateClaimSessionParams{Token: hex.EncodeToString(claimDigest[:]), Identity: "participant-channel", ExpiresAt: time.Now().Add(time.Hour).Unix()}); err != nil {
		t.Fatal(err)
	}
	claimCookie := &http.Cookie{Name: "claim_token", Value: claimToken}
	status(send("POST", "/api/v1/me/erase", `{"confirm":true}`, "http://localhost:5173", true, claimCookie), 404)
	status(send("GET", "/api/v1/me/prizes", "", "", false, claimCookie), 200)
	status(send("GET", "/api/v1/missing", "", "", false, cookie), 404)
	status(send("GET", "/missing", "", "", false, nil), 404)
	status(send("HEAD", "/en/giveaways/missing", "", "", false, nil), 404)
	logout := send("POST", "/api/v1/auth/logout", "{}", "http://localhost:5173", true, cookie)
	status(logout, 200)
	cleared := logout.Result().Cookies()[0]
	if !cleared.HttpOnly || cleared.SameSite != http.SameSiteLaxMode || cleared.MaxAge != -1 {
		t.Fatalf("unexpected session cookie attributes: %+v", cleared)
	}
	status(send("GET", "/api/v1/admin/giveaways", "", "", false, cookie), 401)
}

func TestLocalizedPagesAndOAuthReturns(t *testing.T) {
	ctx := context.Background()
	cfg := configs.Config{
		Driver: "sqlite", DSN: "file:" + filepath.Join(t.TempDir(), "locale.db") + "?_pragma=foreign_keys(1)",
		Origins: []string{"http://localhost:1323"}, ClientID: "test-client", ClientSecret: "test-secret",
		RedirectURI: "http://localhost:1323/api/v1/auth/youtube/callback",
	}
	pool, err := database.Open(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = pool.Close() })
	db := repo.New(pool, cfg.Driver)
	static := t.TempDir()
	if err := os.WriteFile(filepath.Join(static, "index.html"), []byte("<!doctype html><html lang=zh-CN></html>"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(static)
	server := echo.New()
	api.Routes(server, service.New(ctx, db, cfg), ".")
	send := func(path string) *httptest.ResponseRecorder {
		response := httptest.NewRecorder()
		server.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
		return response
	}
	for _, path := range []string{"/", "/en", "/en/", "/my/prizes", "/en/my/prizes", "/admin/login", "/en/admin/login",
		"/legal/privacy-policy", "/legal/terms", "/legal/cookies", "/en/legal/privacy-policy", "/en/legal/terms", "/en/legal/cookies"} {
		if response := send(path); response.Code != http.StatusOK {
			t.Errorf("%s: got %d, want 200", path, response.Code)
		}
		response := httptest.NewRecorder()
		server.ServeHTTP(response, httptest.NewRequest(http.MethodHead, path, nil))
		if response.Code != http.StatusOK || response.Body.Len() != 0 {
			t.Errorf("HEAD %s: got status %d and %d body bytes, want 200 with no body", path, response.Code, response.Body.Len())
		}
	}
	for path, target := range map[string]string{
		"/zh-cn/":                            "/",
		"/zh-cn/my/prizes?oauth=oauthState":  "/my/prizes?oauth=oauthState",
		"/zh-cn/admin/events?tab=draw":       "/admin/events?tab=draw",
		"/zh-cn//my/prizes":                  "/my/prizes",
		"/zh-cn/giveaways/test-api-alan-666": "/giveaways/test-api-alan-666",
		"/zh-cn/legal/privacy-policy":        "/legal/privacy-policy",
		"/zh-cn/legal/terms":                 "/legal/terms",
		"/zh-cn/legal/cookies":               "/legal/cookies",
	} {
		response := send(path)
		if response.Code != http.StatusPermanentRedirect || response.Header().Get("Location") != target {
			t.Errorf("%s: got %d redirect %q, want 308 %q", path, response.Code, response.Header().Get("Location"), target)
		}
	}
	for _, path := range []string{"/en/missing", "/english", "/enough/my/prizes", "/demo", "/demo/results", "/en/demo", "/en/demo/results"} {
		if response := send(path); response.Code != http.StatusNotFound {
			t.Errorf("%s: got %d, want 404", path, response.Code)
		}
		response := httptest.NewRecorder()
		server.ServeHTTP(response, httptest.NewRequest(http.MethodHead, path, nil))
		if response.Code != http.StatusNotFound || response.Body.Len() != 0 {
			t.Errorf("HEAD %s: got status %d and %d body bytes, want 404 with no body", path, response.Code, response.Body.Len())
		}
	}
	for raw, want := range map[string]string{
		"/my/prizes":         "/my/prizes",
		"/en/my/prizes":      "/en/my/prizes",
		"/zh-cn/my/prizes":   "/zh-cn/my/prizes",
		"https://evil.test/": "/my/prizes",
	} {
		response := send("/api/v1/auth/youtube?return=" + url.QueryEscape(raw))
		if response.Code != http.StatusSeeOther {
			t.Fatalf("OAuth return %q: got %d", raw, response.Code)
		}
		var state, returnPath string
		for _, cookie := range response.Result().Cookies() {
			switch cookie.Name {
			case "youtube_oauth":
				state = cookie.Value
			case "youtube_return":
				returnPath = cookie.Value
			}
		}
		digest := sha256.Sum256([]byte(state))
		flow, err := db.ConsumeFlow(ctx, repo.ConsumeFlowParams{StateHash: hex.EncodeToString(digest[:]), NowAt: time.Now().Unix()})
		if err != nil || returnPath != want || flow.ReturnPath != want {
			t.Errorf("OAuth return %q: cookie=%q flow=%q err=%v, want %q", raw, returnPath, flow.ReturnPath, err, want)
		}
	}
	for lang, want := range map[string]string{"": "请先登录。", "zh-CN": "请先登录。", "en-US": "Please sign in."} {
		request := httptest.NewRequest(http.MethodGet, "/api/v1/me/prizes", nil)
		request.Header.Set("Accept-Language", lang)
		response := httptest.NewRecorder()
		server.ServeHTTP(response, request)
		var body struct{ Message string }
		if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil || response.Code != http.StatusUnauthorized || body.Message != want {
			t.Errorf("API language %q: got %d %q, want 401 %q", lang, response.Code, body.Message, want)
		}
	}
	for raw, want := range map[string]string{"/admin": "/admin", "/en/admin": "/en/admin", "https://evil.test/": "/admin"} {
		response := send("/api/v1/auth/google?return=" + url.QueryEscape(raw))
		if response.Code != http.StatusSeeOther {
			t.Fatalf("Google login did not redirect: %d", response.Code)
		}
		destination, err := url.Parse(response.Header().Get("Location"))
		if err != nil || destination.Hostname() != "accounts.google.com" {
			t.Fatalf("invalid Google destination: %v", err)
		}
		params := destination.Query()
		if params.Get("scope") != "openid email profile" || params.Get("nonce") == "" || params.Get("code_challenge_method") != "S256" {
			t.Fatal("Google login lacks its identity scopes, nonce or PKCE")
		}
		digest := sha256.Sum256([]byte(params.Get("state")))
		flow, err := db.ConsumeFlow(ctx, repo.ConsumeFlowParams{StateHash: hex.EncodeToString(digest[:]), NowAt: time.Now().Unix()})
		if err != nil || flow.Purpose != service.AdminOAuth || flow.ReturnPath != want || flow.Nonce != params.Get("nonce") {
			t.Fatalf("invalid Google flow: %+v %v", flow, err)
		}
	}
}
