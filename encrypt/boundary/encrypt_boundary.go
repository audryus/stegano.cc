// Package boundary exposes the encrypt use case over HTTP.
package boundary

import (
	_ "embed"

	"github.com/audryus/steganocc/encrypt/control"
	"github.com/audryus/steganocc/entity/problem"
	"github.com/audryus/steganocc/logger"
	"github.com/audryus/steganocc/view"
	"github.com/gofiber/fiber/v2"
)

//go:embed encrypt.html
var src string

var meta = view.Meta{
	Title:       "Encrypt a Seed Phrase or Secret Online (AES-256) | Stegano.cc",
	Description: "Encrypt a BIP39 seed phrase or any secret text with a password using AES-256-GCM. Free, no sign-up, nothing stored. Decrypt it anytime on Stegano.cc.",
	Path:        "/encrypt",
	Nav:         "encrypt",
	Crumbs:      []view.Crumb{{Name: "Encrypt", Path: "/encrypt"}},
}

// Result is shown after a successful encryption.
type Result struct {
	Encrypted string
}

// New registers the encrypt routes.
func New(app *fiber.App, r *view.Renderer, log *logger.Log) {
	page := r.MustPage(src)

	app.Get("/encrypt", func(c *fiber.Ctx) error {
		return r.Render(c, fiber.StatusOK, page, view.Data{Meta: meta})
	})

	app.Post("/encrypt", func(c *fiber.Ctx) error {
		in := control.Input{
			Password: c.FormValue("password"),
			Confirm:  c.FormValue("confirm"),
			Secret:   c.FormValue("phrase"),
		}
		encrypted, err := control.Encrypt(in)
		if err != nil {
			msgs, known := problem.Messages(err)
			if !known {
				log.Error("encrypt failed", err)
				return r.Render(c, fiber.StatusInternalServerError, page, view.Data{Meta: meta, Errors: msgs, Form: map[string]string{"phrase": in.Secret}})
			}
			return r.Render(c, fiber.StatusUnprocessableEntity, page, view.Data{Meta: meta, Errors: msgs, Form: map[string]string{"phrase": in.Secret}})
		}
		return r.Render(c, fiber.StatusOK, page, view.Data{Meta: meta, Result: Result{Encrypted: encrypted}})
	})
}
