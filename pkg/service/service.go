package service

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"giveaway/configs"
	"giveaway/pkg/model"
	"giveaway/pkg/repo"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"modernc.org/sqlite"
)

const retention = 30 * 24 * time.Hour

type Service struct {
	db         *repo.Store
	Config     configs.Config
	YT         YouTube
	ctx        context.Context
	wg         sync.WaitGroup
	now        func() time.Time
	googleKeys *oidc.RemoteKeySet
}

func New(ctx context.Context, db *repo.Store, config configs.Config) *Service {
	s := &Service{db: db, Config: config, ctx: ctx, now: time.Now,
		YT: YouTube{Key: config.YouTubeKey, Base: "https://www.googleapis.com/youtube/v3", Client: &http.Client{Timeout: 30 * time.Second}},
	}
	s.googleKeys = oidc.NewRemoteKeySet(oidc.ClientContext(ctx, s.YT.Client), "https://www.googleapis.com/oauth2/v3/certs")
	return s
}

func (s *Service) Wait() { s.wg.Wait() }

func (s *Service) seconds() int64 { return s.now().Unix() }

func missing(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return model.Fail(404, "notFound")
	}
	return err
}

func duplicate(err error) error {
	var pg *pgconn.PgError
	var sq *sqlite.Error
	if (errors.As(err, &pg) && pg.Code == "23505") || (errors.As(err, &sq) && sq.Code() == 2067) {
		return model.Fail(409, "duplicate")
	}
	return err
}

func token() string {
	return base64.RawURLEncoding.EncodeToString(randomBytes(32))
}

func randomBytes(length int) []byte {
	data := make([]byte, length)
	_, _ = rand.Read(data)
	return data
}

func hash(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

func (s *Service) fingerprint(purpose, value string) string {
	mac := hmac.New(sha256.New, s.Config.Key)
	mac.Write([]byte(purpose + "\x00" + value))
	return hex.EncodeToString(mac.Sum(nil))
}

func (s *Service) cipher() (cipher.AEAD, error) {
	block, err := aes.NewCipher(s.Config.Key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

func (s *Service) encrypt(value string) (string, error) {
	if value == "" {
		return "", nil
	}
	if s.Config.MemoryKey {
		return "", model.Fail(503, "prizeConfig")
	}
	gcm, err := s.cipher()
	if err != nil {
		return "", err
	}
	nonce := randomBytes(gcm.NonceSize())
	return base64.RawStdEncoding.EncodeToString(gcm.Seal(nonce, nonce, []byte(value), nil)), nil
}

func (s *Service) decrypt(value string) (string, error) {
	if value == "" {
		return "", nil
	}
	gcm, err := s.cipher()
	if err != nil {
		return "", err
	}
	raw, err := base64.RawStdEncoding.DecodeString(value)
	if err != nil || len(raw) < gcm.NonceSize() {
		return "", errors.New("invalid encrypted prize")
	}
	clear, err := gcm.Open(nil, raw[:gcm.NonceSize()], raw[gcm.NonceSize():], nil)
	return string(clear), err
}

func audit(ctx context.Context, q repo.Queries, actor, action, subject string, now int64) error {
	return q.AddAudit(ctx, repo.AddAuditParams{ID: uuid.NewString(), Actor: actor, Action: action, Subject: subject, CreatedAt: now})
}

func safeURL(raw string) bool {
	if raw == "" {
		return true
	}
	parsed, err := url.Parse(raw)
	return err == nil && parsed.Hostname() != "" && parsed.Scheme == "https" && parsed.User == nil &&
		!strings.ContainsAny(raw, "\r\n\t\\")
}

func (s *Service) StartMaintenance(ctx context.Context) {
	s.wg.Go(func() {
		ticker := time.NewTicker(time.Hour)
		defer ticker.Stop()
		for {
			if err := s.Maintain(ctx); err != nil && ctx.Err() == nil {
				slog.Error("garbage collection failed", "error", err)
			}
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
		}
	})
}

func (s *Service) Maintain(ctx context.Context) error {
	now := s.seconds()
	old := s.now().Add(-retention).Unix()
	return s.db.Atomic(ctx, func(q repo.Queries) error {
		for _, task := range []struct {
			run    func(context.Context, int64) error
			before int64
		}{
			{q.PurgeSessions, now}, {q.PurgeClaimsSessions, now}, {q.PurgeFlows, now},
			{q.PurgeInventorySecrets, old},
			{q.RecoverSync, now - 1800}, {q.ReleaseInventory, now},
		} {
			if err := task.run(ctx, task.before); err != nil {
				return err
			}
		}
		return q.PurgeWinnerSecrets(ctx, repo.PurgeWinnerSecretsParams{Cutoff: old, NowAt: now})
	})
}
