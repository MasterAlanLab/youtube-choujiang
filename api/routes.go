package api

import (
	"errors"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"

	"giveaway/pkg/handler"
	"giveaway/pkg/model"
	"giveaway/pkg/service"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

var adminPage = regexp.MustCompile(`^/admin(?:/(?:events(?:/(?:new|[a-f0-9-]+))?|prizes|inventory|winners|claims|notifications|audit|settings|login))?/?$`)

func Routes(e *echo.Echo, s *service.Service, static string) {
	h := handler.Handler{S: s}
	e.HTTPErrorHandler = handler.Error
	e.IPExtractor = echo.ExtractIPDirect()
	if s.Config.TrustProxy {
		e.IPExtractor = echo.ExtractIPFromXFFHeader()
	}
	e.Use(middleware.RequestID())
	e.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			header := c.Response().Header()
			header.Set("Referrer-Policy", "same-origin")
			header.Set("X-Content-Type-Options", "nosniff")
			header.Set("X-Frame-Options", "DENY")
			if s.Config.Secure {
				header.Set("Strict-Transport-Security", "max-age=31536000")
			}
			return next(c)
		}
	})
	v1 := e.Group("/api/v1")
	v1.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			c.Response().Header().Set("Cache-Control", "no-store")
			c.Response().Header().Set("X-Robots-Tag", "noindex")
			return next(c)
		}
	}, middleware.CORSWithConfig(middleware.CORSConfig{AllowOrigins: s.Config.Origins, AllowCredentials: true,
		AllowMethods: []string{"GET", "POST", "PATCH", "OPTIONS", "HEAD"}, AllowHeaders: []string{"Content-Type", "X-Giveaway-Request", "Accept-Language"},
	}), middleware.BodyLimit(64<<10), func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			r := c.Request()
			switch r.Method {
			case http.MethodGet, http.MethodHead, http.MethodOptions:
				return next(c)
			}
			origin := r.Header.Get("Origin")
			if r.Header.Get("X-Giveaway-Request") != "1" || (origin != "" && !slices.Contains(s.Config.Origins, origin)) {
				return model.Fail(403, "forbidden")
			}
			return next(c)
		}
	})
	limit := middleware.RateLimiterWithConfig(middleware.RateLimiterConfig{
		Store:       middleware.NewRateLimiterMemoryStoreWithConfig(middleware.RateLimiterMemoryStoreConfig{Rate: 0.2, Burst: 10, ExpiresIn: 5 * time.Minute}),
		DenyHandler: func(_ *echo.Context, _ string, _ error) error { return model.Fail(429, "rate") },
	})
	v1.GET("/health", func(c *echo.Context) error {
		return c.JSON(200, map[string]any{"code": 0, "data": map[string]string{"status": "ok"}, "message": "OK"})
	})
	v1.GET("/settings", h.Settings)
	v1.GET("/giveaways", h.Events)
	v1.GET("/giveaways/:slug", h.Event)
	v1.GET("/auth/google", h.GoogleOAuth, limit)
	v1.POST("/auth/logout", h.Logout)
	v1.GET("/auth/session", h.Session, h.Require)
	v1.GET("/auth/youtube", h.OAuth, limit)
	v1.GET("/auth/youtube/callback", h.OAuthCallback)
	v1.POST("/auth/youtube/logout", h.ClaimLogout)
	me := v1.Group("/me", h.RequireClaim)
	me.GET("/prizes", h.MyPrizes)
	me.POST("/prizes/:id/claim", h.Claim)
	me.GET("/prizes/:id/content", h.Content)
	admin := v1.Group("/admin", h.Require, handler.RequireAdmin)
	admin.GET("/giveaways", h.AdminEvents)
	admin.GET("/giveaways/:id", h.AdminEvent)
	admin.POST("/giveaways", h.SaveEvent)
	admin.PATCH("/giveaways/:id", h.SaveEvent)
	admin.POST("/giveaways/:id/:action", h.EventAction)
	admin.GET("/giveaways/:id/comments", h.Comments)
	admin.GET("/prizes", h.Prizes)
	admin.POST("/prizes", h.SavePrize)
	admin.PATCH("/prizes/:id", h.SavePrize)
	admin.GET("/inventory", h.Stock)
	admin.POST("/prizes/:id/inventory", h.ImportStock)
	admin.POST("/inventory/:id/disable", h.DisableStock)
	admin.GET("/winners", h.Winners)
	admin.GET("/winners/:id/contact", h.Contact)
	admin.POST("/winners/:id/:action", h.WinnerAction)
	admin.GET("/audit", h.Audit)

	e.Static("/assets", static+"/assets")
	e.RouteNotFound("/api/*", func(_ *echo.Context) error { return model.Fail(404, "notFound") })
	spa := func(c *echo.Context) error {
		path := strings.TrimRight(c.Request().URL.Path, "/")
		if path == "/zh-cn" || strings.HasPrefix(path, "/zh-cn/") {
			canonical := &url.URL{Path: "/" + strings.TrimLeft(strings.TrimPrefix(path, "/zh-cn"), "/"), RawQuery: c.Request().URL.RawQuery}
			return c.Redirect(http.StatusPermanentRedirect, canonical.String())
		}
		if path == "/en" || strings.HasPrefix(path, "/en/") {
			path = strings.TrimPrefix(path, "/en")
		}
		valid := slices.Contains([]string{"", "/giveaways", "/demo", "/demo/results", "/my/prizes", "/legal/privacy-policy", "/legal/terms", "/legal/cookies"}, path) || adminPage.MatchString(path)
		if !valid && strings.HasPrefix(path, "/giveaways/") {
			_, err := s.PublicEvent(c.Request().Context(), strings.TrimPrefix(path, "/giveaways/"))
			var failure *model.Error
			if err != nil && (!errors.As(err, &failure) || failure.Status != http.StatusNotFound) {
				return err
			}
			valid = err == nil
		}
		if !valid {
			if c.Request().Method == http.MethodHead {
				return c.NoContent(http.StatusNotFound)
			}
			document, err := os.ReadFile(static + "/index.html")
			if err != nil {
				return echo.ErrNotFound
			}
			return c.HTMLBlob(http.StatusNotFound, document)
		}
		if _, err := os.Stat(static + "/index.html"); err != nil {
			return echo.ErrNotFound
		}
		if strings.HasPrefix(path, "/admin") || path == "/my/prizes" || strings.HasPrefix(path, "/demo") {
			c.Response().Header().Set("X-Robots-Tag", "noindex")
		}
		c.Response().Header().Set("Cache-Control", "no-cache")
		return c.File(static + "/index.html")
	}
	e.GET("/*", spa)
	e.HEAD("/*", spa)
}
