// Package boundary serves the embedded static assets and the SEO endpoints
// (robots.txt, sitemap.xml, web manifest).
package boundary

import (
	"embed"
	"encoding/xml"
	"io/fs"
	"net/http"
	"strings"

	"github.com/audryus/steganocc/config"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/filesystem"
)

//go:embed css js favicon images robots.txt
var assets embed.FS

// Pages lists the indexable URLs, in sitemap order, with their priority.
var Pages = []struct {
	Path     string
	Priority string
}{
	{"/", "1.0"},
	{"/embed", "0.9"},
	{"/decrypt", "0.9"},
	{"/encrypt", "0.8"},
}

// Handle registers the static routes.
func Handle(app *fiber.App, cfg config.Config) {
	base := cfg.BaseURL()

	// Versioned URLs (?v=…) are immutable; others get a short cache. Locally
	// the version doesn't change between edits, so nothing is cached.
	app.Use("/public", func(c *fiber.Ctx) error {
		switch {
		case cfg.IsLocal():
			c.Set(fiber.HeaderCacheControl, "no-cache")
		case c.Query("v") != "":
			c.Set(fiber.HeaderCacheControl, "public, max-age=31536000, immutable")
		default:
			c.Set(fiber.HeaderCacheControl, "public, max-age=86400")
		}
		return c.Next()
	}, filesystem.New(filesystem.Config{Root: http.FS(assets)}))

	app.Get("/favicon.ico", file("favicon/favicon.ico", "image/x-icon"))
	app.Get("/site.webmanifest", file("favicon/site.webmanifest", "application/manifest+json"))

	robots := mustRead("robots.txt") + "\nSitemap: " + base + "/sitemap.xml\n"
	app.Get("/robots.txt", func(c *fiber.Ctx) error {
		c.Set(fiber.HeaderCacheControl, "public, max-age=86400")
		c.Type("txt", "utf-8")
		return c.SendString(robots)
	})

	sitemap := buildSitemap(base)
	app.Get("/sitemap.xml", func(c *fiber.Ctx) error {
		c.Set(fiber.HeaderCacheControl, "public, max-age=86400")
		c.Set(fiber.HeaderContentType, "application/xml; charset=utf-8")
		return c.Send(sitemap)
	})
}

func file(name, contentType string) fiber.Handler {
	body := []byte(mustRead(name))
	return func(c *fiber.Ctx) error {
		c.Set(fiber.HeaderCacheControl, "public, max-age=86400")
		c.Set(fiber.HeaderContentType, contentType)
		return c.Send(body)
	}
}

func mustRead(name string) string {
	b, err := fs.ReadFile(assets, name)
	if err != nil {
		panic(err)
	}
	return string(b)
}

type urlset struct {
	XMLName xml.Name `xml:"urlset"`
	NS      string   `xml:"xmlns,attr"`
	URLs    []struct {
		Loc      string `xml:"loc"`
		Priority string `xml:"priority"`
	} `xml:"url"`
}

func buildSitemap(base string) []byte {
	s := urlset{NS: "http://www.sitemaps.org/schemas/sitemap/0.9"}
	for _, p := range Pages {
		s.URLs = append(s.URLs, struct {
			Loc      string `xml:"loc"`
			Priority string `xml:"priority"`
		}{strings.TrimRight(base, "/") + p.Path, p.Priority})
	}
	out, err := xml.MarshalIndent(s, "", "  ")
	if err != nil {
		panic(err)
	}
	return append([]byte(xml.Header), out...)
}
