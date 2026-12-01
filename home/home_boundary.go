// Package home serves the landing page.
package home

import (
	_ "embed"

	"github.com/audryus/steganocc/view"
	"github.com/gofiber/fiber/v2"
)

//go:embed index.html
var src string

// QA is one FAQ entry. It feeds both the visible FAQ and the FAQPage structured data.
type QA struct {
	Q, A string
}

// FAQ is shown on the landing page.
var FAQ = []QA{
	{"What is steganography?",
		"Steganography is the practice of hiding information inside something that looks ordinary. Stegano.cc hides your encrypted secret in the tiniest colour details of a photo's pixels, so the image looks exactly the same as before."},
	{"Is it safe to protect my Bitcoin seed phrase with Stegano.cc?",
		"Your phrase is encrypted with AES-256-GCM using a key derived from your password before it is hidden, so the image alone reveals nothing. Requests are processed in memory and nothing you submit is stored or logged. For maximum safety, use a long unique password and keep more than one backup of the image."},
	{"What happens if I forget my password?",
		"The secret cannot be recovered. There is no reset and no back door, which is exactly what keeps it safe. Store your password separately from the image, for example in a password manager."},
	{"Can I send the image through WhatsApp, Telegram or social media?",
		"Not as a photo. Chat apps and social networks re-compress images, which destroys the hidden data. Send or store the PNG as a file or document (email attachment, cloud drive, USB stick) so it stays byte-for-byte identical."},
	{"Why is the result always a PNG?",
		"PNG is lossless: every pixel is saved exactly. Formats like JPEG or WebP discard tiny details to save space, which is precisely where the secret lives."},
	{"Which images work best?",
		"Any ordinary photo in PNG or JPEG up to 10 MB works. A typical encrypted 24-word phrase needs fewer than 1,000 pixels, so even a small picture is plenty. Busy, colourful photos are the least suspicious."},
	{"Can I hide something other than a seed phrase?",
		"Yes. Any text up to 4,096 characters works: passwords, private notes, PINs or recovery codes."},
	{"Do I need an account?",
		"No. Stegano.cc is free, needs no sign-up and sets no tracking cookies."},
}

// New registers the landing page.
func New(app *fiber.App, r *view.Renderer) {
	page := r.MustPage(src)
	site := r.Site()

	faq := make([]map[string]any, 0, len(FAQ))
	for _, qa := range FAQ {
		faq = append(faq, map[string]any{
			"@type":          "Question",
			"name":           qa.Q,
			"acceptedAnswer": map[string]any{"@type": "Answer", "text": qa.A},
		})
	}

	meta := view.Meta{
		Title:       "Stegano.cc: Hide Your BIP39 Seed Phrase in an Image (Free & Encrypted)",
		Description: "Encrypt your Bitcoin seed phrase with AES-256 and hide it invisibly inside a photo. Free steganography tool: no sign-up, nothing stored.",
		Path:        "/",
		JSONLD: []any{
			map[string]any{
				"@context":            "https://schema.org",
				"@type":               "WebApplication",
				"name":                site.Name,
				"url":                 site.BaseURL + "/",
				"applicationCategory": "SecurityApplication",
				"operatingSystem":     "Any (web browser)",
				"browserRequirements": "Requires a modern web browser",
				"description":         "Encrypt a BIP39 seed phrase or any secret with AES-256-GCM and hide it inside an image using LSB steganography.",
				"offers":              map[string]any{"@type": "Offer", "price": "0", "priceCurrency": "USD"},
				"featureList": []string{
					"AES-256-GCM encryption with PBKDF2-SHA256 key derivation",
					"LSB steganography in PNG and JPEG images",
					"Lossless PNG output",
					"No account, nothing stored",
				},
			},
			map[string]any{
				"@context": "https://schema.org",
				"@type":    "WebSite",
				"name":     site.Name,
				"url":      site.BaseURL + "/",
			},
			map[string]any{
				"@context":   "https://schema.org",
				"@type":      "FAQPage",
				"mainEntity": faq,
			},
		},
	}

	app.Get("/", func(c *fiber.Ctx) error {
		return r.Render(c, fiber.StatusOK, page, view.Data{Meta: meta, Result: FAQ})
	})
}
