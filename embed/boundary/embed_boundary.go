// Package boundary exposes the embed (hide in image) use case over HTTP.
package boundary

import (
	_ "embed"

	"github.com/audryus/steganocc/embed/control"
	"github.com/audryus/steganocc/entity/problem"
	"github.com/audryus/steganocc/logger"
	"github.com/audryus/steganocc/view"
	"github.com/gofiber/fiber/v2"
)

//go:embed embed.html
var src string

var meta = view.Meta{
	Title:       "Hide a Seed Phrase in an Image: Free Steganography Tool | Stegano.cc",
	Description: "Encrypt your BIP39 seed phrase and hide it invisibly inside a photo. Download a normal-looking PNG that only your password can unlock. Free, nothing stored.",
	Path:        "/embed",
	Nav:         "embed",
	Crumbs:      []view.Crumb{{Name: "Hide in image", Path: "/embed"}},
}

// New registers the embed routes.
func New(app *fiber.App, r *view.Renderer, log *logger.Log) {
	page := r.MustPage(src)

	render := func(c *fiber.Ctx, status int, errs []string, form map[string]string) error {
		if form == nil {
			form = map[string]string{}
		}
		if form["mode"] == "" {
			form["mode"] = string(control.ModeEncrypt)
		}
		return r.Render(c, status, page, view.Data{Meta: meta, Errors: errs, Form: form})
	}

	app.Get("/embed", func(c *fiber.Ctx) error {
		return render(c, fiber.StatusOK, nil, nil)
	})

	app.Post("/embed", func(c *fiber.Ctx) error {
		mode := control.ParseMode(c.FormValue("mode"))
		form := map[string]string{"phrase": c.FormValue("phrase"), "mode": string(mode)}

		// Coming from the Encrypt result page: just pre-fill the form.
		if c.FormValue("intent") == "prefill" {
			return render(c, fiber.StatusOK, nil, form)
		}

		file, header, err := view.OptionalFile(c, "file")
		if err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "invalid upload")
		}
		if file != nil {
			defer file.Close()
		}

		out, err := control.Embed(control.Input{
			Mode:     mode,
			Secret:   form["phrase"],
			Password: c.FormValue("password"),
			Confirm:  c.FormValue("confirm"),
			Image:    view.Reader(file),
		})
		if err != nil {
			msgs, known := problem.Messages(err)
			status := fiber.StatusUnprocessableEntity
			if !known {
				log.Error("embed failed", err)
				status = fiber.StatusInternalServerError
			}
			if view.WantsJSON(c) {
				c.Set(fiber.HeaderCacheControl, "no-store")
				return c.Status(status).JSON(fiber.Map{"errors": msgs})
			}
			return render(c, status, msgs, form)
		}

		c.Set(fiber.HeaderCacheControl, "no-store")
		c.Set(fiber.HeaderContentType, "image/png")
		c.Attachment(control.OutputName(header.Filename))
		return c.Send(out.Bytes())
	})
}
