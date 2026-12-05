package service

import (
	"context"
	"crypto/hmac"
	"database/sql"
	"errors"
	"strings"

	"giveaway/pkg/model"
	"giveaway/pkg/repo"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/google/uuid"
	"golang.org/x/oauth2"
)

func (s *Service) adminEmail(email string) bool {
	return s.Config.AdminEmail != "" && strings.EqualFold(strings.TrimSpace(email), s.Config.AdminEmail)
}

func (s *Service) googleSession(ctx context.Context, access *oauth2.Token, nonce string) (string, error) {
	raw, ok := access.Extra("id_token").(string)
	if !ok || raw == "" || nonce == "" {
		return "", model.Fail(400, "googleDenied")
	}
	verifier := oidc.NewVerifier("https://accounts.google.com", s.googleKeys, &oidc.Config{ClientID: s.Config.ClientID, Now: s.now})
	identity, err := verifier.Verify(ctx, raw)
	if err != nil || identity.Subject == "" || !hmac.Equal([]byte(identity.Nonce), []byte(nonce)) {
		return "", model.Fail(400, "googleDenied")
	}
	if identity.AccessTokenHash != "" {
		if err := identity.VerifyAccessToken(access.AccessToken); err != nil {
			return "", model.Fail(400, "googleDenied")
		}
	}
	var claims struct {
		Email         string `json:"email"`
		EmailVerified bool   `json:"email_verified"`
		Name          string `json:"name"`
		Picture       string `json:"picture"`
	}
	if err := identity.Claims(&claims); err != nil || !claims.EmailVerified {
		return "", model.Fail(400, "googleDenied")
	}
	claims.Email = strings.ToLower(strings.TrimSpace(claims.Email))
	if !s.adminEmail(claims.Email) {
		return "", model.Fail(403, "adminOnly")
	}
	if !safeURL(claims.Picture) {
		claims.Picture = ""
	}
	subject := sql.NullString{String: identity.Subject, Valid: true}
	session := token()
	err = s.db.Atomic(ctx, func(q repo.Queries) error {
		legacy, err := q.UserByEmail(ctx, claims.Email)
		if err == nil {
			if !legacy.Active || (legacy.GoogleSubject.Valid && legacy.GoogleSubject.String != identity.Subject) {
				return model.Fail(403, "adminOnly")
			}
			if !legacy.GoogleSubject.Valid {
				if _, err := q.LinkGoogleSubject(ctx, repo.LinkGoogleSubjectParams{ID: legacy.ID, GoogleSubject: subject}); err != nil {
					return err
				}
			}
		} else if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		n, err := q.UpsertGoogleUser(ctx, repo.UpsertGoogleUserParams{ID: uuid.NewString(), Email: claims.Email,
			GoogleSubject: subject, DisplayName: strings.TrimSpace(claims.Name), AvatarUrl: claims.Picture, IsAdmin: true})
		if err != nil {
			return err
		}
		if n != 1 {
			return model.Fail(403, "adminOnly")
		}
		user, err := q.UserByGoogleSubject(ctx, subject)
		if err != nil {
			return err
		}
		return q.CreateSession(ctx, repo.CreateSessionParams{Token: hash(session), UserID: user.ID, ExpiresAt: s.now().Add(s.Config.SessionTTL).Unix()})
	})
	if err != nil {
		return "", err
	}
	return session, nil
}
