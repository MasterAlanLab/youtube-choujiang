package service

import (
	"context"
	"crypto/hmac"
	"database/sql"
	"errors"
	"strings"
	"time"

	"giveaway/pkg/model"
	"giveaway/pkg/repo"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

const ClaimTTL = 30 * time.Minute
const FlowTTL = 10 * time.Minute

const ClaimOAuth = "claim"
const AdminOAuth = "admin"

type OAuthSession struct {
	Token, ReturnPath, Purpose string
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

func (s *Service) oauthConfig(purpose string) *oauth2.Config {
	scopes := []string{"https://www.googleapis.com/auth/youtube.readonly"}
	if purpose == AdminOAuth {
		scopes = []string{"openid", "email", "profile"}
	}
	return &oauth2.Config{ClientID: s.Config.ClientID, ClientSecret: s.Config.ClientSecret, Endpoint: google.Endpoint,
		RedirectURL: s.Config.RedirectURI, Scopes: scopes}
}

func (s *Service) BeginOAuth(ctx context.Context, returnPath string) (string, string, error) {
	return s.beginOAuth(ctx, ClaimOAuth, returnPath)
}

func (s *Service) BeginGoogleOAuth(ctx context.Context, returnPath string) (string, string, error) {
	return s.beginOAuth(ctx, AdminOAuth, returnPath)
}

func OAuthReturnPath(purpose, raw string) string {
	if purpose == AdminOAuth {
		if raw == "/en/admin" || raw == "/zh-cn/admin" {
			return raw
		}
		return "/admin"
	}
	if raw == "/en/my/prizes" || raw == "/zh-cn/my/prizes" {
		return raw
	}
	return "/my/prizes"
}

func (s *Service) beginOAuth(ctx context.Context, purpose, returnPath string) (string, string, error) {
	if !s.OAuthEnabled() {
		key := "oauthConfig"
		if purpose == AdminOAuth {
			key = "googleConfig"
		}
		return "", "", model.Fail(503, key)
	}
	returnPath = OAuthReturnPath(purpose, returnPath)
	state, verifier := token(), oauth2.GenerateVerifier()
	nonce := ""
	options := []oauth2.AuthCodeOption{oauth2.S256ChallengeOption(verifier), oauth2.SetAuthURLParam("prompt", "select_account")}
	if purpose == AdminOAuth {
		nonce = token()
		options = append(options, oauth2.SetAuthURLParam("nonce", nonce))
	}
	if err := s.db.CreateFlow(ctx, repo.CreateFlowParams{StateHash: hash(state), Verifier: verifier, ReturnPath: returnPath,
		ExpiresAt: s.now().Add(FlowTTL).Unix(), Purpose: purpose, Nonce: nonce}); err != nil {
		return "", "", err
	}
	dest := s.oauthConfig(purpose).AuthCodeURL(state, options...)
	return dest, state, nil
}

func (s *Service) OAuthCallback(ctx context.Context, expected, state, code string) (OAuthSession, error) {
	var result OAuthSession
	if !s.OAuthEnabled() {
		return result, model.Fail(503, "oauthConfig")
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
	if flow.Purpose != ClaimOAuth && flow.Purpose != AdminOAuth {
		return result, model.Fail(400, "oauthState")
	}
	result.Purpose, result.ReturnPath = flow.Purpose, OAuthReturnPath(flow.Purpose, flow.ReturnPath)
	if code == "" {
		return result, model.Fail(400, "oauthDenied")
	}
	ctx = context.WithValue(ctx, oauth2.HTTPClient, s.YT.Client)
	access, err := s.oauthConfig(flow.Purpose).Exchange(ctx, code, oauth2.VerifierOption(flow.Verifier))
	if err != nil {
		return result, model.Fail(400, "oauthDenied")
	}
	if flow.Purpose == AdminOAuth {
		result.Token, err = s.googleSession(ctx, access, flow.Nonce)
		return result, err
	}
	channels, err := s.YT.Channels(ctx, access.AccessToken)
	if err != nil {
		return result, err
	}
	if len(channels) == 0 {
		return result, model.Fail(400, "oauthChannel")
	}
	for i, channel := range channels {
		channels[i] = s.fingerprint("channel", channel)
	}
	result.Token = token()
	err = s.db.CreateClaimSession(ctx, repo.CreateClaimSessionParams{Token: hash(result.Token), Identity: strings.Join(channels, ","), ExpiresAt: s.now().Add(ClaimTTL).Unix()})
	return result, err
}

func (s *Service) ClaimIdentity(ctx context.Context, raw string) ([]string, error) {
	if raw == "" {
		return nil, model.Fail(401, "unauthenticated")
	}
	value, err := s.db.ClaimIdentity(ctx, repo.ClaimIdentityParams{Token: hash(raw), NowAt: s.seconds()})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, model.Fail(401, "unauthenticated")
	}
	return strings.Split(value, ","), err
}

func (s *Service) ClaimLogout(ctx context.Context, raw string) error {
	return s.db.DeleteClaimSession(ctx, hash(raw))
}
