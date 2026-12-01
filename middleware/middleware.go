// Package middleware registers the cross-cutting HTTP middlewares.
package middleware

import (
	"fmt"
	"runtime/debug"
	"strings"
	"time"

	"github.com/audryus/steganocc/config"
	"github.com/audryus/steganocc/logger"
	"github.com/gofiber/contrib/fiberzerolog"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/compress"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"
)

// RequestIDHeader carries the request id (kept for compatibility with the proxy setup).
const RequestIDHeader = "X-Kong-Request-Id"

// Fiber registers the middlewares, in order:
// recover → request id → access log → security headers → compression → rate limit.
func Fiber(app *fiber.App, cfg config.Config, log *logger.Log) {
	app.Use(recover.New(recover.Config{
		EnableStackTrace: true,
		StackTraceHandler: func(c *fiber.Ctx, e any) {
			log.Error("panic recovered", fmt.Errorf("%v", e), "%s %s\n%s", c.Method(), c.Path(), debug.Stack())
		},
	}))

	app.Use(requestid.New(requestid.Config{Header: RequestIDHeader}))

	// Never add body/query fields here: forms carry passwords and secrets.
	app.Use(fiberzerolog.New(fiberzerolog.Config{
		Logger: log.Engine(),
		Next:   func(c *fiber.Ctx) bool { return strings.HasPrefix(c.Path(), "/public/") },
		Fields: []string{fiberzerolog.FieldIP, fiberzerolog.FieldLatency, fiberzerolog.FieldStatus, fiberzerolog.FieldMethod, fiberzerolog.FieldPath, fiberzerolog.FieldError},
	}))

	app.Use(SecurityHeaders(!cfg.IsLocal()))

	app.Use(compress.New())

	if !cfg.IsLocal() {
		app.Use(RateLimit(cfg.App.RateLimit))
	}
}

// ContentSecurityPolicy only allows same-origin resources: no inline scripts,
// no inline styles, no eval. blob: images are used for upload previews.
const ContentSecurityPolicy = "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data: blob:; " +
	"font-src 'self'; connect-src 'self'; form-action 'self'; frame-ancestors 'none'; base-uri 'self'; object-src 'none'; manifest-src 'self'"

// SecurityHeaders sets the security headers before the handler runs, so they
// are present on every response, errors included. https enables HSTS and
// upgrade-insecure-requests (off locally, where the site is served over http).
func SecurityHeaders(https bool) fiber.Handler {
	csp := ContentSecurityPolicy
	if https {
		csp += "; upgrade-insecure-requests"
	}
	return func(c *fiber.Ctx) error {
		h := &c.Response().Header
		h.Set("Content-Security-Policy", csp)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=(), usb=()")
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		h.Set("X-XSS-Protection", "0") // legacy auditor is harmful; CSP covers it
		if https {
			h.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		return c.Next()
	}
}

// RateLimit limits form submissions (POST) per client IP and minute. Page
// views and static assets are not limited.
func RateLimit(perMinute int) fiber.Handler {
	if perMinute <= 0 {
		perMinute = 20
	}
	return limiter.New(limiter.Config{
		Next:              func(c *fiber.Ctx) bool { return c.Method() != fiber.MethodPost },
		Max:               perMinute,
		Expiration:        time.Minute,
		KeyGenerator:      ClientIP,
		LimiterMiddleware: limiter.SlidingWindow{},
		LimitReached: func(c *fiber.Ctx) error {
			c.Set(fiber.HeaderRetryAfter, "60")
			return fiber.ErrTooManyRequests
		},
	})
}

// ClientIP returns the visitor IP behind Cloudflare (CF-Connecting-IP), then
// the first X-Forwarded-For hop, then the socket address.
func ClientIP(c *fiber.Ctx) string {
	if ip := strings.TrimSpace(c.Get("CF-Connecting-IP")); ip != "" {
		return ip
	}
	if xff := c.Get(fiber.HeaderXForwardedFor); xff != "" {
		first, _, _ := strings.Cut(xff, ",")
		if ip := strings.TrimSpace(first); ip != "" {
			return ip
		}
	}
	return c.IP()
}
