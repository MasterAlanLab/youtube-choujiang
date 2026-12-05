package service

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func signedGoogleToken(t *testing.T, key *rsa.PrivateKey, claims map[string]any) string {
	t.Helper()
	header, err := json.Marshal(map[string]string{"alg": "RS256", "kid": "google-test-key", "typ": "JWT"})
	check(t, err)
	payload, err := json.Marshal(claims)
	check(t, err)
	unsigned := base64.RawURLEncoding.EncodeToString(header) + "." + base64.RawURLEncoding.EncodeToString(payload)
	digest := sha256.Sum256([]byte(unsigned))
	signature, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, digest[:])
	check(t, err)
	return unsigned + "." + base64.RawURLEncoding.EncodeToString(signature)
}

func TestGoogleAdministratorSignIn(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	check(t, err)
	wrongKey, err := rsa.GenerateKey(rand.Reader, 2048)
	check(t, err)
	cases := []struct {
		name, want string
		change     func(map[string]any)
		wrongKey   bool
		missingID  bool
	}{
		{name: "verified owner"},
		{name: "unverified email", want: "googleDenied", change: func(c map[string]any) { c["email_verified"] = false }},
		{name: "other Google account", want: "adminOnly", change: func(c map[string]any) { c["email"] = "other@example.com" }},
		{name: "wrong audience", want: "googleDenied", change: func(c map[string]any) { c["aud"] = "another-client" }},
		{name: "wrong issuer", want: "googleDenied", change: func(c map[string]any) { c["iss"] = "https://untrusted.example" }},
		{name: "expired token", want: "googleDenied", change: func(c map[string]any) { c["exp"] = int64(1) }},
		{name: "nonce mismatch", want: "googleDenied", change: func(c map[string]any) { c["nonce"] = "another-flow" }},
		{name: "missing subject", want: "googleDenied", change: func(c map[string]any) { delete(c, "sub") }},
		{name: "same email with another identity", want: "adminOnly", change: func(c map[string]any) { c["sub"] = "different-google-subject" }},
		{name: "access token mismatch", want: "googleDenied", change: func(c map[string]any) { c["at_hash"] = "incorrect" }},
		{name: "forged signature", want: "googleDenied", wrongKey: true},
		{name: "missing ID token", want: "googleDenied", missingID: true},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			s, ctx, admin := setup(t)
			var nonce string
			exchanges := 0
			s.YT.Client.Transport = transport(func(r *http.Request) (*http.Response, error) {
				w := httptest.NewRecorder()
				w.Header().Set("Content-Type", "application/json")
				switch {
				case r.URL.Host == "oauth2.googleapis.com":
					exchanges++
					if err := r.ParseForm(); err != nil {
						return nil, err
					}
					if r.Form.Get("code_verifier") == "" {
						return nil, errors.New("missing Google login PKCE verifier")
					}
					accessHash := sha256.Sum256([]byte("google-admin-access"))
					claims := map[string]any{
						"iss": "https://accounts.google.com", "aud": s.Config.ClientID, "sub": "google-admin-test",
						"iat": s.seconds(), "exp": s.seconds() + 3600, "nonce": nonce,
						"email": s.Config.AdminEmail, "email_verified": true, "name": "Google Administrator",
						"picture": "https://lh3.googleusercontent.com/test-avatar",
						"at_hash": base64.RawURLEncoding.EncodeToString(accessHash[:16]),
					}
					if test.change != nil {
						test.change(claims)
					}
					signer := key
					if test.wrongKey {
						signer = wrongKey
					}
					response := map[string]any{"access_token": "google-admin-access", "token_type": "Bearer", "expires_in": 3600}
					if !test.missingID {
						response["id_token"] = signedGoogleToken(t, signer, claims)
					}
					if err := json.NewEncoder(w).Encode(response); err != nil {
						return nil, err
					}
				case r.URL.Host == "www.googleapis.com" && r.URL.Path == "/oauth2/v3/certs":
					w.Header().Set("Cache-Control", "public, max-age=3600")
					if err := json.NewEncoder(w).Encode(map[string]any{"keys": []map[string]string{{
						"kty": "RSA", "kid": "google-test-key", "use": "sig", "alg": "RS256",
						"n": base64.RawURLEncoding.EncodeToString(key.N.Bytes()), "e": "AQAB",
					}}}); err != nil {
						return nil, err
					}
				default:
					return nil, errors.New("Google administrator login unexpectedly requested YouTube data")
				}
				return w.Result(), nil
			})
			destination, state, err := s.BeginGoogleOAuth(ctx, "/en/admin")
			check(t, err)
			parsed, err := url.Parse(destination)
			check(t, err)
			nonce = parsed.Query().Get("nonce")
			if nonce == "" || parsed.Query().Get("scope") != "openid email profile" {
				t.Fatal("Google login is missing its identity scopes or nonce")
			}
			_, err = s.OAuthCallback(ctx, "another-cookie", state, "code")
			requireKey(t, err, "oauthState")
			if exchanges != 0 {
				t.Fatal("a cookie mismatch reached the token endpoint")
			}
			completed, err := s.OAuthCallback(ctx, state, state, "code")
			if test.want != "" {
				requireKey(t, err, test.want)
				if completed.Token != "" {
					t.Fatal("denied Google login returned a session token")
				}
				if test.name == "other Google account" {
					_, err := s.db.UserByEmail(ctx, "other@example.com")
					if !errors.Is(err, sql.ErrNoRows) {
						t.Fatal("an unauthorized Google account was persisted")
					}
				}
				return
			}
			check(t, err)
			if completed.Purpose != AdminOAuth || completed.ReturnPath != "/en/admin" || completed.Token == "" || exchanges != 1 {
				t.Fatalf("unexpected Google callback result: %+v, exchanges=%d", completed, exchanges)
			}
			user, err := s.User(ctx, completed.Token)
			check(t, err)
			if user.ID != admin || user.Email != s.Config.AdminEmail || !user.IsAdmin || user.DisplayName != "Google Administrator" || user.AvatarUrl != "https://lh3.googleusercontent.com/test-avatar" {
				t.Fatalf("Google account profile was not persisted: %+v", user)
			}
			_, err = s.ClaimIdentity(ctx, completed.Token)
			requireKey(t, err, "unauthenticated")
			_, err = s.OAuthCallback(ctx, state, state, "code")
			requireKey(t, err, "oauthState")
			if exchanges != 1 {
				t.Fatal("an authorization code was exchanged more than once")
			}
		})
	}
}
