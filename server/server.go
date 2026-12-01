// Package server wires the application together with fx.
package server

import (
	"context"
	"errors"
	"net"
	"time"

	"github.com/audryus/steganocc/config"
	decrypt "github.com/audryus/steganocc/decrypt/boundary"
	embed "github.com/audryus/steganocc/embed/boundary"
	encrypt "github.com/audryus/steganocc/encrypt/boundary"
	"github.com/audryus/steganocc/home"
	"github.com/audryus/steganocc/logger"
	"github.com/audryus/steganocc/middleware"
	public "github.com/audryus/steganocc/public"
	"github.com/audryus/steganocc/view"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/fx"
)

// BodyLimit caps request bodies (10 MB image + form overhead).
const BodyLimit = 11 << 20

// Module provides the configured *fiber.App with every route registered. It
// does not start listening: add fx.Invoke(Start) for that.
var Module = fx.Options(
	fx.Provide(config.New, logger.New, view.New, NewApp),
	// order matters: middlewares, static files, pages, then the 404 fallback
	fx.Invoke(
		middleware.Fiber,
		public.Handle,
		home.New,
		encrypt.New,
		embed.New,
		decrypt.New,
		NotFound,
	),
)

// NewApp creates the Fiber application.
func NewApp(cfg config.Config, log *logger.Log, r *view.Renderer) *fiber.App {
	return fiber.New(fiber.Config{
		AppName:               cfg.App.Name,
		ServerHeader:          cfg.Server.Header,
		ReadTimeout:           30 * time.Second,
		WriteTimeout:          30 * time.Second,
		IdleTimeout:           120 * time.Second,
		BodyLimit:             BodyLimit,
		DisableStartupMessage: true,
		ErrorHandler:          ErrorHandler(r, log),
	})
}

// ErrorHandler renders errors as HTML pages (or JSON for fetch clients) and
// logs server-side failures. Internal error text is never sent to clients.
func ErrorHandler(r *view.Renderer, log *logger.Log) fiber.ErrorHandler {
	return func(c *fiber.Ctx, err error) error {
		code := fiber.StatusInternalServerError
		var fe *fiber.Error
		if errors.As(err, &fe) {
			code = fe.Code
		}
		if code >= fiber.StatusInternalServerError {
			log.Error("request failed", err, "%s %s", c.Method(), c.Path())
		}
		if view.WantsJSON(c) {
			c.Set(fiber.HeaderCacheControl, "no-store")
			msg := statusMessage(code)
			return c.Status(code).JSON(fiber.Map{"errors": []string{msg}})
		}
		return r.RenderError(c, code)
	}
}

func statusMessage(code int) string {
	switch code {
	case fiber.StatusTooManyRequests:
		return "Too many requests from your network. Please wait a minute and try again."
	case fiber.StatusRequestEntityTooLarge:
		return "Uploads are limited to 10 MB. Please choose a smaller image."
	case fiber.StatusNotFound:
		return "Not found."
	}
	return "Something went wrong on our side. Please try again."
}

// NotFound registers the catch-all 404 handler; it must be invoked last.
func NotFound(app *fiber.App) {
	app.Use(func(c *fiber.Ctx) error { return fiber.ErrNotFound })
}

// Start binds the listener on fx start (failing fast if the port is taken)
// and shuts the server down gracefully on stop.
func Start(lc fx.Lifecycle, app *fiber.App, cfg config.Config, log *logger.Log) {
	lc.Append(fx.Hook{
		OnStart: func(context.Context) error {
			ln, err := net.Listen("tcp", cfg.Http.Addr)
			if err != nil {
				return err
			}
			log.Info("listening on %s (env=%s, version=%s)", cfg.Http.Addr, cfg.App.Env, cfg.App.Version)
			go func() {
				if err := app.Listener(ln); err != nil {
					log.Error("server stopped", err)
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			log.Info("shutting down")
			return app.ShutdownWithContext(ctx)
		},
	})
}
