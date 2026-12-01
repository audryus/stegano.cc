// Package view renders HTML pages: a shared layout (layout.html, partials.html)
// plus one content template per page, kept next to its feature boundary.
package view

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"strings"
	"time"

	"github.com/audryus/steganocc/config"
	"github.com/gofiber/fiber/v2"
)

//go:embed layout.html partials.html icons.html
var files embed.FS

//go:embed error.html
var errorSrc string

// Site holds values shared by every page.
type Site struct {
	Name    string
	BaseURL string
	Version string
	Year    int
}

// Crumb is one breadcrumb entry.
type Crumb struct {
	Name string
	Path string
}

// Meta describes a page for navigation and search engines.
type Meta struct {
	Title       string // full <title>
	Description string // meta description, ~150 chars
	Path        string // canonical path, e.g. "/encrypt"
	Nav         string // active navigation item
	NoIndex     bool   // ask search engines not to index (results, errors)
	Crumbs      []Crumb
	JSONLD      []any // extra structured data objects
}

// Data is passed to every template.
type Data struct {
	Site   Site
	Meta   Meta
	Errors []string
	Form   map[string]string
	Result any
}

// Renderer parses and executes page templates.
type Renderer struct {
	base      *template.Template
	site      Site
	errorPage *Page
}

// Page is a parsed page template.
type Page struct {
	t *template.Template
}

// New parses the shared layout.
func New(cfg config.Config) (*Renderer, error) {
	site := Site{
		Name:    cfg.App.Name,
		BaseURL: cfg.BaseURL(),
		Version: cfg.App.Version,
		Year:    time.Now().Year(),
	}
	base, err := template.New("").Funcs(funcs(site)).ParseFS(files, "layout.html", "partials.html", "icons.html")
	if err != nil {
		return nil, fmt.Errorf("view: parse layout: %w", err)
	}
	r := &Renderer{base: base, site: site}
	if r.errorPage, err = r.Page(errorSrc); err != nil {
		return nil, err
	}
	return r, nil
}

// Page parses a page template source (defining a "content" block) on top of the layout.
func (r *Renderer) Page(src string) (*Page, error) {
	t, err := r.base.Clone()
	if err != nil {
		return nil, err
	}
	if _, err := t.Parse(src); err != nil {
		return nil, fmt.Errorf("view: parse page: %w", err)
	}
	return &Page{t: t}, nil
}

// MustPage is Page that panics on error; use it at start-up.
func (r *Renderer) MustPage(src string) *Page {
	p, err := r.Page(src)
	if err != nil {
		panic(err)
	}
	return p
}

// Site returns the shared site values.
func (r *Renderer) Site() Site { return r.site }

// Render writes page with status. Responses to anything but GET/HEAD carry
// user input or secrets, so they are marked no-store and noindex.
func (r *Renderer) Render(c *fiber.Ctx, status int, p *Page, d Data) error {
	d.Site = r.site
	switch {
	case c.Method() != fiber.MethodGet && c.Method() != fiber.MethodHead:
		d.Meta.NoIndex = true
		c.Set(fiber.HeaderCacheControl, "no-store")
	case status == fiber.StatusOK:
		c.Set(fiber.HeaderCacheControl, "public, max-age=300")
	default:
		c.Set(fiber.HeaderCacheControl, "no-cache")
	}
	var buf bytes.Buffer
	if err := p.t.ExecuteTemplate(&buf, "layout", d); err != nil {
		return fmt.Errorf("view: render: %w", err)
	}
	c.Set(fiber.HeaderContentType, fiber.MIMETextHTMLCharsetUTF8)
	return c.Status(status).Send(buf.Bytes())
}

func funcs(site Site) template.FuncMap {
	return template.FuncMap{
		// asset returns a cache-busted static file URL.
		"asset": func(p string) string {
			return "/public/" + strings.TrimLeft(p, "/") + "?v=" + site.Version
		},
		// abs returns an absolute URL on the public site.
		"abs": func(p string) string { return site.BaseURL + p },
		// jsonld marshals v for a <script type="application/ld+json"> block.
		// json.Marshal escapes <, > and &, so the output cannot close the tag.
		"jsonld": func(v any) (template.JS, error) {
			b, err := json.Marshal(v)
			return template.JS(b), err
		},
		// dict builds a map for passing several values to a partial.
		"dict": func(kv ...any) (map[string]any, error) {
			if len(kv)%2 != 0 {
				return nil, fmt.Errorf("dict: odd number of arguments")
			}
			m := make(map[string]any, len(kv)/2)
			for i := 0; i < len(kv); i += 2 {
				k, ok := kv[i].(string)
				if !ok {
					return nil, fmt.Errorf("dict: key %v is not a string", kv[i])
				}
				m[k] = kv[i+1]
			}
			return m, nil
		},
		// breadcrumbs builds BreadcrumbList structured data.
		"breadcrumbs": func(crumbs []Crumb) map[string]any {
			items := make([]map[string]any, 0, len(crumbs)+1)
			items = append(items, map[string]any{"@type": "ListItem", "position": 1, "name": "Home", "item": site.BaseURL + "/"})
			for i, c := range crumbs {
				items = append(items, map[string]any{"@type": "ListItem", "position": i + 2, "name": c.Name, "item": site.BaseURL + c.Path})
			}
			return map[string]any{"@context": "https://schema.org", "@type": "BreadcrumbList", "itemListElement": items}
		},
	}
}

// ErrorInfo is the Result of the error page.
type ErrorInfo struct {
	Code    int
	Heading string
	Text    string
}

// RenderError writes the HTML error page for status.
func (r *Renderer) RenderError(c *fiber.Ctx, status int) error {
	info := ErrorInfo{Code: status, Heading: "Something went wrong", Text: "An unexpected error happened on our side. Nothing you submitted was stored. Please try again."}
	switch status {
	case fiber.StatusNotFound:
		info.Heading, info.Text = "Page not found", "The page you are looking for doesn't exist or has moved."
	case fiber.StatusMethodNotAllowed:
		info.Heading, info.Text = "Method not allowed", "This page can't handle that kind of request."
	case fiber.StatusRequestEntityTooLarge:
		info.Heading, info.Text = "File too large", "Uploads are limited to 10 MB. Please choose a smaller image."
	case fiber.StatusTooManyRequests:
		info.Heading, info.Text = "Slow down", "Too many requests from your network. Please wait a minute and try again."
	}
	return r.Render(c, status, r.errorPage, Data{
		Meta: Meta{
			Title:       fmt.Sprintf("%s | %s", info.Heading, r.site.Name),
			Description: info.Text,
			Path:        "/",
			NoIndex:     true,
		},
		Result: info,
	})
}
