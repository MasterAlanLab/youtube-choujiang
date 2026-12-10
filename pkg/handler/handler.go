package handler

import (
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"giveaway/pkg/model"
	"giveaway/pkg/repo"
	"giveaway/pkg/service"

	"github.com/labstack/echo/v5"
)

const sessionCookie = "session_token"
const oauthCookie = "youtube_oauth"
const returnCookie = "youtube_return"

type Handler struct{ S *service.Service }

type envelope struct {
	Code    int    `json:"code"`
	Data    any    `json:"data"`
	Message string `json:"message"`
	Error   string `json:"error,omitempty"`
}

func zh(c *echo.Context) bool {
	return !strings.HasPrefix(strings.ToLower(strings.TrimSpace(c.Request().Header.Get("Accept-Language"))), "en")
}

func Error(c *echo.Context, err error) {
	if response, _ := echo.UnwrapResponse(c.Response()); response != nil && response.Committed {
		return
	}
	status, key := 500, "internal"
	var business *model.Error
	var httpError echo.HTTPStatusCoder
	switch {
	case errors.As(err, &business):
		status, key = business.Status, business.Key
	case errors.As(err, &httpError):
		status = httpError.StatusCode()
		switch status {
		case 404, 405:
			key = "notFound"
		case 413:
			key = "tooLarge"
		case 429:
			key = "rate"
		default:
			if status < 500 {
				key = "invalid"
			}
		}
	default:
		slog.Error("request failed", "request_id", c.Response().Header().Get(echo.HeaderXRequestID), "error", err)
	}
	if c.Request().Method == http.MethodHead {
		_ = c.NoContent(status)
		return
	}
	_ = c.JSON(status, envelope{Code: status, Message: model.Message(key, zh(c)), Error: key})
}

func result[T any](c *echo.Context, value T, err error) error {
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, envelope{Code: 0, Data: value, Message: model.Message("ok", zh(c))})
}

func body[T any](c *echo.Context) (T, error) {
	var input T
	if err := c.Bind(&input); err != nil {
		return input, model.Fail(400, "invalid")
	}
	return input, nil
}

func cookie(c *echo.Context, name string) string {
	value, err := c.Cookie(name)
	if err != nil {
		return ""
	}
	return value.Value
}

func (h Handler) setCookie(c *echo.Context, name, value string, ttl time.Duration) {
	c.SetCookie(&http.Cookie{Name: name, Value: value, Path: "/", HttpOnly: true, Secure: h.S.Config.Secure,
		SameSite: http.SameSiteLaxMode, MaxAge: int(ttl.Seconds())})
}

func actor(c *echo.Context) string {
	user, _ := c.Get("user").(repo.User)
	return user.ID
}

func (h Handler) Require(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		user, err := h.S.User(c.Request().Context(), cookie(c, sessionCookie))
		if err != nil {
			return err
		}
		c.Set("user", user)
		return next(c)
	}
}

func RequireAdmin(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		user, _ := c.Get("user").(repo.User)
		if !user.IsAdmin {
			return model.Fail(403, "forbidden")
		}
		return next(c)
	}
}

func (h Handler) Settings(c *echo.Context) error {
	return result(c, map[string]any{
		"name": h.S.Config.SiteName, "operator": h.S.Config.Operator, "contact": h.S.Config.Contact, "privacy": h.S.Config.PrivacyURL,
		"youtube": h.S.YT.Key != "", "oauth": h.S.OAuthEnabled(),
		"prizeEmail": h.S.Config.PrizeEmail, "prizeTelegram": h.S.Config.PrizeTelegram,
	}, nil)
}

func (h Handler) Session(c *echo.Context) error {
	user, _ := c.Get("user").(repo.User)
	return result(c, map[string]any{"id": user.ID, "email": user.Email, "admin": user.IsAdmin,
		"name": user.DisplayName, "avatar": user.AvatarUrl}, nil)
}

func (h Handler) Logout(c *echo.Context) error {
	err := h.S.Logout(c.Request().Context(), cookie(c, sessionCookie))
	h.setCookie(c, sessionCookie, "", -time.Second)
	return result(c, true, err)
}

func oauthRedirect(c *echo.Context, path string, err error) error {
	if err != nil {
		key := "internal"
		var oauthErr *model.Error
		if errors.As(err, &oauthErr) {
			key = oauthErr.Key
		}
		path += "/login?oauth=" + url.QueryEscape(key)
	}
	return c.Redirect(http.StatusSeeOther, path)
}

func (h Handler) GoogleOAuth(c *echo.Context) error {
	path := service.OAuthReturnPath(c.QueryParam("return"))
	dest, state, err := h.S.BeginGoogleOAuth(c.Request().Context(), path)
	if err != nil {
		return oauthRedirect(c, path, err)
	}
	h.setCookie(c, oauthCookie, state, service.FlowTTL)
	h.setCookie(c, returnCookie, path, service.FlowTTL)
	return c.Redirect(http.StatusSeeOther, dest)
}

func (h Handler) OAuthCallback(c *echo.Context) error {
	completed, err := h.S.OAuthCallback(c.Request().Context(), cookie(c, oauthCookie), c.QueryParam("state"), c.QueryParam("code"))
	path := completed.ReturnPath
	if path == "" {
		path = service.OAuthReturnPath(cookie(c, returnCookie))
	}
	h.setCookie(c, oauthCookie, "", -time.Second)
	h.setCookie(c, returnCookie, "", -time.Second)
	if err == nil {
		if old := cookie(c, sessionCookie); old != "" {
			if err := h.S.Logout(c.Request().Context(), old); err != nil {
				return err
			}
		}
		h.setCookie(c, sessionCookie, completed.Token, h.S.Config.SessionTTL)
	}
	return oauthRedirect(c, path, err)
}

func (h Handler) Events(c *echo.Context) error {
	rows, err := h.S.PublicEvents(c.Request().Context())
	return result(c, rows, err)
}

func (h Handler) Event(c *echo.Context) error {
	row, err := h.S.PublicEvent(c.Request().Context(), c.Param("slug"))
	return result(c, row, err)
}

func (h Handler) Results(c *echo.Context) error {
	rows, err := h.S.PublicResults(c.Request().Context())
	return result(c, rows, err)
}

func (h Handler) AdminEvents(c *echo.Context) error {
	rows, err := h.S.AdminEvents(c.Request().Context())
	return result(c, rows, err)
}

func (h Handler) AdminEvent(c *echo.Context) error {
	row, err := h.S.AdminEvent(c.Request().Context(), c.Param("id"))
	return result(c, row, err)
}

func (h Handler) SaveEvent(c *echo.Context) error {
	input, err := body[model.EventInput](c)
	if err != nil {
		return err
	}
	id, err := h.S.SaveEvent(c.Request().Context(), actor(c), c.Param("id"), input)
	return result(c, map[string]string{"id": id}, err)
}

func (h Handler) EventAction(c *echo.Context) error {
	ctx, id, admin := c.Request().Context(), c.Param("id"), actor(c)
	var err error
	switch c.Param("action") {
	case "publish":
		err = h.S.PublishEvent(ctx, admin, id)
	case "cancel":
		err = h.S.CancelEvent(ctx, admin, id)
	case "sync":
		err = h.S.StartSync(ctx, admin, id, c.QueryParam("mode") == "incremental")
	case "draw":
		err = h.S.ExecuteDraw(ctx, admin, id)
	case "publish-results":
		err = h.S.PublishResults(ctx, admin, id)
	default:
		err = model.Fail(404, "notFound")
	}
	return result(c, true, err)
}

func (h Handler) Comments(c *echo.Context) error {
	page, err := strconv.ParseInt(c.QueryParam("page"), 10, 32)
	if err != nil {
		page = 1
	}
	rows, err := h.S.Comments(c.Request().Context(), c.Param("id"), c.QueryParam("search"), page)
	return result(c, rows, err)
}

func (h Handler) Winners(c *echo.Context) error {
	rows, err := h.S.Wins(c.Request().Context())
	return result(c, rows, err)
}

func (h Handler) Audit(c *echo.Context) error {
	rows, err := h.S.Audit(c.Request().Context())
	return result(c, rows, err)
}
