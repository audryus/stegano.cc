// Package boundary exposes the decrypt (reveal) use case over HTTP.
package boundary

import (
	_ "embed"

	"github.com/audryus/steganocc/decrypt/control"
	"github.com/audryus/steganocc/entity/problem"
	"github.com/audryus/steganocc/logger"
	"github.com/audryus/steganocc/view"
	"github.com/gofiber/fiber/v2"
)

//go:embed decrypt.html
var src string

var meta = view.Meta{
	Title:       "Reveal a Hidden Seed Phrase from an Image | Stegano.cc",
	Description: "Recover a secret hidden with Stegano.cc. Upload the PNG or paste the encrypted text, enter your password, and reveal your seed phrase. Free, nothing stored.",
	Path:        "/decrypt",
	Nav:         "decrypt",
	Crumbs:      []view.Crumb{{Name: "Reveal", Path: "/decrypt"}},
}

// Item is one decrypted source shown on the result page.
type Item struct {
	Source string
	Secret string
	Words  int
	Error  string
}

// New registers the decrypt routes.
func New(app *fiber.App, r *view.Renderer, log *logger.Log) {
	page := r.MustPage(src)

	app.Get("/decrypt", func(c *fiber.Ctx) error {
		return r.Render(c, fiber.StatusOK, page, view.Data{Meta: meta})
	})

	app.Post("/decrypt", func(c *fiber.Ctx) error {
		file, _, err := view.OptionalFile(c, "file")
		if err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "invalid upload")
		}
		if file != nil {
			defer file.Close()
		}

		text := c.FormValue("message")
		res, err := control.Decrypt(control.Input{
			Password: c.FormValue("password"),
			Text:     text,
			Image:    view.Reader(file),
		})
		if err != nil {
			msgs, known := problem.Messages(err)
			status := fiber.StatusUnprocessableEntity
			if !known {
				log.Error("decrypt failed", err)
				status = fiber.StatusInternalServerError
			}
			return r.Render(c, status, page, view.Data{Meta: meta, Errors: msgs, Form: map[string]string{"message": text}})
		}

		var items []Item
		for _, s := range []struct {
			name string
			o    *control.Outcome
		}{{"Image", res.Image}, {"Encrypted text", res.Text}} {
			if s.o == nil {
				continue
			}
			it := Item{Source: s.name}
			if s.o.OK() {
				it.Secret, it.Words = s.o.Secret, words(s.o.Secret)
			} else {
				msg, known := problem.Messages(s.o.Err)
				if !known {
					log.Error("decrypt source failed", s.o.Err, "source=%s", s.name)
				}
				it.Error = msg[0]
			}
			items = append(items, it)
		}

		status := fiber.StatusOK
		if !anyOK(items) {
			status = fiber.StatusUnprocessableEntity
		}
		return r.Render(c, status, page, view.Data{Meta: meta, Result: items, Form: map[string]string{"message": text}})
	})
}

func anyOK(items []Item) bool {
	for _, it := range items {
		if it.Error == "" {
			return true
		}
	}
	return false
}

func words(s string) int {
	n, in := 0, false
	for _, r := range s {
		space := r == ' ' || r == '\n' || r == '\t' || r == '\r'
		if !space && !in {
			n++
		}
		in = !space
	}
	return n
}
