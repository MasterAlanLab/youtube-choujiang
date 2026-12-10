package service

import (
	"context"
	"crypto/hmac"
	"database/sql"
	"errors"
	"time"

	"giveaway/pkg/model"
	"giveaway/pkg/repo"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

const FlowTTL = 10 * time.Minute

// AdminOAuth is the only OAuth flow. Participants never sign in: winners are
// published with their winning comment and contact the organizer directly.
const AdminOAuth = "admin"

type OAuthSession struct {
	Token, ReturnPath string
}

func (s *Service) User(ctx context.Context, raw string) (repo.User, error) {
	if raw == "" {
		return repo.User{}, model.Fail(401, "unauthenticated")
	}
	row, err := s.db.SessionUser(ctx, repo.SessionUserParams{Token: hash(raw), NowAt: s.seconds()})
	if errors.Is(err, sql.ErrNoRows) {
		err = model.Fail(401, "unauthenticated")
	}
	if err == nil && (!row.GoogleSubject.Valid || row.GoogleSubject.String == "" || !row.IsAdmin || !s.adminEmail(row.Email)) {
		err = model.Fail(401, "unauthenticated")
	}
	return row, err
}

func (s *Service) Logout(ctx context.Context, raw string) error {
	return s.db.DeleteSession(ctx, hash(raw))
}

func (s *Service) OAuthEnabled() bool {
	return s.Config.ClientID != "" && s.Config.ClientSecret != ""
}

func (s *Service) oauthConfig() *oauth2.Config {
	return &oauth2.Config{ClientID: s.Config.ClientID, ClientSecret: s.Config.ClientSecret, Endpoint: google.Endpoint,
		RedirectURL: s.Config.RedirectURI, Scopes: []string{"openid", "email", "profile"}}
}

func OAuthReturnPath(raw string) string {
	if raw == "/en/admin" || raw == "/zh-cn/admin" {
		return raw
	}
	return "/admin"
}

func (s *Service) BeginGoogleOAuth(ctx context.Context, returnPath string) (string, string, error) {
	if !s.OAuthEnabled() {
		return "", "", model.Fail(503, "googleConfig")
	}
	returnPath = OAuthReturnPath(returnPath)
	state, verifier, nonce := token(), oauth2.GenerateVerifier(), token()
	if err := s.db.CreateFlow(ctx, repo.CreateFlowParams{StateHash: hash(state), Verifier: verifier, ReturnPath: returnPath,
		ExpiresAt: s.now().Add(FlowTTL).Unix(), Purpose: AdminOAuth, Nonce: nonce}); err != nil {
		return "", "", err
	}
	dest := s.oauthConfig().AuthCodeURL(state, oauth2.S256ChallengeOption(verifier),
		oauth2.SetAuthURLParam("prompt", "select_account"), oauth2.SetAuthURLParam("nonce", nonce))
	return dest, state, nil
}

func (s *Service) OAuthCallback(ctx context.Context, expected, state, code string) (OAuthSession, error) {
	var result OAuthSession
	if !s.OAuthEnabled() {
		return result, model.Fail(503, "googleConfig")
	}
	if state == "" || !hmac.Equal([]byte(expected), []byte(state)) {
		return result, model.Fail(400, "oauthState")
	}
	flow, err := s.db.ConsumeFlow(ctx, repo.ConsumeFlowParams{StateHash: hash(state), NowAt: s.seconds()})
	if errors.Is(err, sql.ErrNoRows) {
		return result, model.Fail(400, "oauthState")
	}
	if err != nil {
		return result, err
	}
	if flow.Purpose != AdminOAuth {
		return result, model.Fail(400, "oauthState")
	}
	result.ReturnPath = OAuthReturnPath(flow.ReturnPath)
	if code == "" {
		return result, model.Fail(400, "oauthDenied")
	}
	ctx = context.WithValue(ctx, oauth2.HTTPClient, s.YT.Client)
	access, err := s.oauthConfig().Exchange(ctx, code, oauth2.VerifierOption(flow.Verifier))
	if err != nil {
		return result, model.Fail(400, "oauthDenied")
	}
	result.Token, err = s.googleSession(ctx, access, flow.Nonce)
	return result, err
}
