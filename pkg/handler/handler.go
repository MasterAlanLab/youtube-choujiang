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
const claimCookie = "claim_token"
const oauthCookie = "youtube_oauth"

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

func identity(c *echo.Context) []string {
	channels, _ := c.Get("identity").([]string)
	return channels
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

func (h Handler) RequireClaim(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		channels, err := h.S.ClaimIdentity(c.Request().Context(), cookie(c, claimCookie))
		if err != nil {
			return err
		}
		c.Set("identity", channels)
		return next(c)
	}
}

func (h Handler) Settings(c *echo.Context) error {
	return result(c, map[string]any{
		"name": h.S.Config.SiteName, "operator": h.S.Config.Operator, "contact": h.S.Config.Contact, "privacy": h.S.Config.PrivacyURL,
		"youtube": h.S.YT.Key != "", "oauth": h.S.OAuthEnabled(),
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
		if path == "/admin" || path == "/en/admin" || path == "/zh-cn/admin" {
			path += "/login"
		}
		key := "internal"
		var oauthErr *model.Error
		if errors.As(err, &oauthErr) {
			key = oauthErr.Key
		}
		path += "?oauth=" + url.QueryEscape(key)
	}
	return c.Redirect(http.StatusSeeOther, path)
}

func (h Handler) OAuth(c *echo.Context) error {
	path := service.OAuthReturnPath(service.ClaimOAuth, c.QueryParam("return"))
	dest, state, err := h.S.BeginOAuth(c.Request().Context(), path)
	if err != nil {
		return oauthRedirect(c, path, err)
	}
	h.setCookie(c, oauthCookie, state, service.FlowTTL)
	h.setCookie(c, "youtube_return", path, service.FlowTTL)
	return c.Redirect(http.StatusSeeOther, dest)
}

func (h Handler) GoogleOAuth(c *echo.Context) error {
	path := service.OAuthReturnPath(service.AdminOAuth, c.QueryParam("return"))
	dest, state, err := h.S.BeginGoogleOAuth(c.Request().Context(), path)
	if err != nil {
		return oauthRedirect(c, path, err)
	}
	h.setCookie(c, oauthCookie, state, service.FlowTTL)
	h.setCookie(c, "youtube_return", path, service.FlowTTL)
	return c.Redirect(http.StatusSeeOther, dest)
}

func (h Handler) OAuthCallback(c *echo.Context) error {
	completed, err := h.S.OAuthCallback(c.Request().Context(), cookie(c, oauthCookie), c.QueryParam("state"), c.QueryParam("code"))
	path := completed.ReturnPath
	if path == "" {
		raw := cookie(c, "youtube_return")
		purpose := service.ClaimOAuth
		if raw == "/admin" || raw == "/en/admin" || raw == "/zh-cn/admin" {
			purpose = service.AdminOAuth
		}
		path = service.OAuthReturnPath(purpose, raw)
	}
	h.setCookie(c, oauthCookie, "", -time.Second)
	h.setCookie(c, "youtube_return", "", -time.Second)
	if err == nil {
		if completed.Purpose == service.AdminOAuth {
			if old := cookie(c, sessionCookie); old != "" {
				if err := h.S.Logout(c.Request().Context(), old); err != nil {
					return err
				}
			}
			h.setCookie(c, sessionCookie, completed.Token, h.S.Config.SessionTTL)
		} else {
			if old := cookie(c, claimCookie); old != "" {
				if err := h.S.ClaimLogout(c.Request().Context(), old); err != nil {
					return err
				}
			}
			h.setCookie(c, claimCookie, completed.Token, service.ClaimTTL)
		}
	}
	return oauthRedirect(c, path, err)
}

func (h Handler) ClaimLogout(c *echo.Context) error {
	err := h.S.ClaimLogout(c.Request().Context(), cookie(c, claimCookie))
	h.setCookie(c, claimCookie, "", -time.Second)
	return result(c, true, err)
}

func (h Handler) Events(c *echo.Context) error {
	rows, err := h.S.PublicEvents(c.Request().Context())
	return result(c, rows, err)
}

func (h Handler) Event(c *echo.Context) error {
	row, err := h.S.PublicEvent(c.Request().Context(), c.Param("slug"))
	return result(c, row, err)
}

func (h Handler) MyPrizes(c *echo.Context) error {
	rows, err := h.S.Wins(c.Request().Context(), identity(c), false)
	return result(c, rows, err)
}

func (h Handler) Claim(c *echo.Context) error {
	input, err := body[struct {
		Contact string `json:"contact"`
	}](c)
	if err != nil {
		return err
	}
	row, err := h.S.Claim(c.Request().Context(), identity(c), c.Param("id"), input.Contact, true)
	return result(c, row, err)
}

func (h Handler) Content(c *echo.Context) error {
	row, err := h.S.Claim(c.Request().Context(), identity(c), c.Param("id"), "", false)
	return result(c, row, err)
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

func (h Handler) Prizes(c *echo.Context) error {
	rows, err := h.S.Prizes(c.Request().Context())
	return result(c, rows, err)
}

func (h Handler) SavePrize(c *echo.Context) error {
	input, err := body[model.PrizeInput](c)
	if err != nil {
		return err
	}
	id, err := h.S.SavePrize(c.Request().Context(), actor(c), c.Param("id"), input)
	return result(c, map[string]string{"id": id}, err)
}

func (h Handler) Stock(c *echo.Context) error {
	rows, err := h.S.Inventory(c.Request().Context())
	return result(c, rows, err)
}

func (h Handler) ImportStock(c *echo.Context) error {
	input, err := body[[]service.StockInput](c)
	if err != nil {
		return err
	}
	n, err := h.S.ImportInventory(c.Request().Context(), actor(c), c.Param("id"), input)
	return result(c, map[string]int64{"added": n, "duplicates": int64(len(input)) - n}, err)
}

func (h Handler) DisableStock(c *echo.Context) error {
	return result(c, true, h.S.DisableStock(c.Request().Context(), actor(c), c.Param("id")))
}

func (h Handler) Winners(c *echo.Context) error {
	rows, err := h.S.Wins(c.Request().Context(), nil, true)
	return result(c, rows, err)
}

func (h Handler) Contact(c *echo.Context) error {
	contact, err := h.S.ManualContact(c.Request().Context(), c.Param("id"))
	return result(c, map[string]string{"contact": contact}, err)
}

func (h Handler) WinnerAction(c *echo.Context) error {
	return result(c, true, h.S.WinnerAction(c.Request().Context(), actor(c), c.Param("id"), c.Param("action")))
}

func (h Handler) Audit(c *echo.Context) error {
	rows, err := h.S.Audit(c.Request().Context())
	return result(c, rows, err)
}
