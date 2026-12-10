package configs

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"net/mail"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Address, Driver, DSN, AppURL, SiteName, Operator, Contact, PrivacyURL string
	YouTubeKey, ClientID, ClientSecret, RedirectURI                       string
	AdminEmail, PrizeEmail, PrizeTelegram                                 string
	Origins                                                               []string
	Key                                                                   []byte
	SessionTTL                                                            time.Duration
	Secure, TrustProxy                                                    bool
}

func value(key, fallback string) string {
	if text := os.Getenv(key); text != "" {
		return text
	}
	return fallback
}

func Load() (Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return Config{}, err
	}
	c := Config{
		Address:  net.JoinHostPort(value("SERVER_HOST", "0.0.0.0"), value("SERVER_PORT", "1323")),
		Driver:   value("DB_DRIVER", "sqlite"),
		AppURL:   strings.TrimRight(value("APP_URL", "http://localhost:5173"), "/"),
		SiteName: value("SITE_NAME", "YouTube抽奖助手"),
		Operator: os.Getenv("OPERATOR_NAME"), Contact: os.Getenv("OPERATOR_CONTACT"),
		YouTubeKey:    strings.TrimSpace(os.Getenv("YOUTUBE_API_KEY")),
		ClientID:      strings.TrimSpace(os.Getenv("GOOGLE_CLIENT_ID")),
		ClientSecret:  strings.TrimSpace(os.Getenv("GOOGLE_CLIENT_SECRET")),
		AdminEmail:    strings.ToLower(strings.TrimSpace(value("ADMIN_EMAIL", "admin@example.com"))),
		PrizeEmail:    strings.TrimSpace(os.Getenv("PRIZE_CONTACT_EMAIL")),
		PrizeTelegram: strings.TrimSpace(os.Getenv("PRIZE_CONTACT_TELEGRAM")),
	}
	admin, err := mail.ParseAddress(c.AdminEmail)
	if err != nil || admin.Address != c.AdminEmail {
		return c, errors.New("ADMIN_EMAIL must be a single valid email address")
	}
	if c.PrizeEmail != "" {
		prize, err := mail.ParseAddress(c.PrizeEmail)
		if err != nil || prize.Address != c.PrizeEmail {
			return c, errors.New("PRIZE_CONTACT_EMAIL must be a single valid email address")
		}
	}
	if c.PrizeTelegram != "" {
		telegram, err := url.Parse(c.PrizeTelegram)
		if err != nil || telegram.Scheme != "https" || telegram.Hostname() == "" || telegram.User != nil {
			return c, errors.New("PRIZE_CONTACT_TELEGRAM must be an HTTPS URL, for example https://t.me/username")
		}
	}
	c.PrivacyURL = os.Getenv("PRIVACY_POLICY_URL")
	if c.PrivacyURL != "" {
		privacy, err := url.Parse(c.PrivacyURL)
		if err != nil || privacy.Scheme != "https" || privacy.Hostname() == "" || privacy.User != nil {
			return c, errors.New("PRIVACY_POLICY_URL must be an HTTPS URL")
		}
	}
	switch c.Driver {
	case "sqlite":
		path := value("DB_PATH", "app.db")
		if path == ":memory:" {
			path = "file::memory:"
		} else if !strings.HasPrefix(path, "file:") {
			path = "file:" + path
		}
		sep := "?"
		if strings.Contains(path, "?") {
			sep = "&"
		}
		c.DSN = path + sep + "_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_txlock=immediate"
	case "postgres":
		c.DSN = os.Getenv("DATABASE_URL")
		if c.DSN == "" {
			dbURL := url.URL{
				Scheme: "postgres", User: url.UserPassword(value("DB_USERNAME", "postgres"), value("DB_PASSWORD", "password")),
				Host: net.JoinHostPort(value("DB_HOST", "localhost"), value("DB_PORT", "5432")),
				Path: "/" + value("DB_NAME", "giveaway"),
			}
			dbURL.RawQuery = url.Values{"sslmode": {value("DB_SSLMODE", "disable")}}.Encode()
			c.DSN = dbURL.String()
		}
	default:
		return c, fmt.Errorf("unsupported DB_DRIVER %q", c.Driver)
	}
	parsed, err := origin(c.AppURL)
	if err != nil {
		return c, err
	}
	c.Secure, err = strconv.ParseBool(value("COOKIE_SECURE", strconv.FormatBool(parsed.Scheme == "https")))
	if err != nil || (parsed.Scheme == "https" && !c.Secure) {
		return c, errors.New("COOKIE_SECURE must be true for HTTPS")
	}
	c.TrustProxy, err = strconv.ParseBool(value("TRUST_PROXY", "false"))
	if err != nil {
		return c, fmt.Errorf("TRUST_PROXY: %w", err)
	}
	c.RedirectURI = value("GOOGLE_REDIRECT_URI", c.AppURL+"/api/v1/auth/youtube/callback")
	callback, err := url.Parse(c.RedirectURI)
	if err != nil || callback.Scheme != parsed.Scheme || callback.Host != parsed.Host || callback.User != nil ||
		callback.Path != "/api/v1/auth/youtube/callback" || callback.RawQuery != "" || callback.Fragment != "" {
		return c, errors.New("GOOGLE_REDIRECT_URI must point to the OAuth callback on APP_URL")
	}
	allowed, configured := os.LookupEnv("CORS_ALLOW_ORIGINS")
	if !configured {
		allowed = c.AppURL
		if !c.Secure {
			allowed += ",http://localhost:1323,http://127.0.0.1:1323,http://127.0.0.1:5173"
		}
	}
	for item := range strings.SplitSeq(allowed, ",") {
		clean := strings.TrimSpace(item)
		if _, err := origin(clean); err != nil {
			return c, fmt.Errorf("CORS_ALLOW_ORIGINS: %w", err)
		}
		c.Origins = append(c.Origins, clean)
	}
	hours, err := strconv.Atoi(value("SESSION_EXPIRE_HOUR", "24"))
	if err != nil || hours < 1 || hours > 168 {
		return c, errors.New("SESSION_EXPIRE_HOUR must be between 1 and 168")
	}
	c.SessionTTL = time.Duration(hours) * time.Hour
	if key := os.Getenv("DATA_ENCRYPTION_KEY"); key != "" {
		c.Key, err = base64.StdEncoding.DecodeString(key)
		if err != nil || len(c.Key) != 32 {
			return c, errors.New("DATA_ENCRYPTION_KEY must be a base64 32-byte key")
		}
	} else if c.Secure || c.YouTubeKey != "" || c.ClientID != "" || c.ClientSecret != "" {
		return c, errors.New("DATA_ENCRYPTION_KEY is required with HTTPS or Google credentials")
	} else {
		c.Key = make([]byte, 32)
		_, err = rand.Read(c.Key)
	}
	return c, err
}

func origin(raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil ||
		u.Path != "" || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		return nil, fmt.Errorf("invalid origin %q", raw)
	}
	return u, nil
}
