// Package http_test drives the whole application through HTTP, the same way a
// browser does: the full fx graph, middlewares, templates and handlers.
package http_test

import (
	"bytes"
	"encoding/json"
	"html"
	"image"
	"image/color"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/audryus/steganocc/server"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/fx"
	"go.uber.org/fx/fxtest"
)

const (
	password = "password123"
	phrase   = "staff update garment toy tornado bamboo wrap sign skin spike oak toddler harvest void slow champion push spread exercise giraffe citizen check reject wagon"
	// produced by the original stegano.cc; must keep decrypting forever
	legacy = "ImpGrFNZik8V/8ikw8ZWjGUNEbLYtgVqbpKycZ4DDbA2CRxAkdMF/1AhwSmTyP3br1epJNoIof/45Lqj1DEaxHNIA2dSWMEEPeCUV/URhJ6pTp6wFVnjUGE+atGDpX0dua+wpYSitFXMaKpQOFU05BVHDVblI8KzCYP3FV7XnSXpy1vdmD1kip2YqhZ6YrJ4EbzThvIids3FImv/iymUTEvh5U/WDQhd8/kMPUhCk5Z6NlL6o5hxudIUseHQhd4pZGA0he5upw=="
)

func newApp(t *testing.T) *fiber.App {
	t.Helper()
	return newAppEnv(t, "local") // no rate limit
}

func newAppEnv(t *testing.T, env string) *fiber.App {
	t.Helper()
	t.Setenv("ENV", env)
	t.Setenv("LOGGER_LEVEL", "error")
	var app *fiber.App
	fxtest.New(t, server.Module, fx.NopLogger, fx.Populate(&app)).RequireStart()
	return app
}

func do(t *testing.T, app *fiber.App, req *http.Request) (*http.Response, string) {
	t.Helper()
	res, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("%s %s: %v", req.Method, req.URL, err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return res, string(b)
}

// multipartReq builds a multipart form POST; files maps field -> (name, bytes).
func multipartReq(t *testing.T, path string, fields map[string]string, files map[string][2]any) *http.Request {
	t.Helper()
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	for k, v := range fields {
		_ = w.WriteField(k, v)
	}
	for field, f := range files {
		fw, err := w.CreateFormFile(field, f[0].(string))
		if err != nil {
			t.Fatal(err)
		}
		_, _ = fw.Write(f[1].([]byte))
	}
	_ = w.Close()
	req := httptest.NewRequest(http.MethodPost, path, &body)
	req.Header.Set("Content-Type", w.FormDataContentType())
	return req
}

func formReq(path string, v url.Values) *http.Request {
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(v.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return req
}

func coverPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 200, 150))
	for y := 0; y < 150; y++ {
		for x := 0; x < 200; x++ {
			img.Set(x, y, color.NRGBA{uint8(x), uint8(y), uint8(x ^ y), 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestPages(t *testing.T) {
	app := newApp(t)
	for path, title := range map[string]string{
		"/":        "Stegano.cc",
		"/encrypt": "Encrypt",
		"/embed":   "Hide",
		"/decrypt": "Reveal",
	} {
		t.Run(path, func(t *testing.T) {
			res, body := do(t, app, httptest.NewRequest(http.MethodGet, path, nil))
			if res.StatusCode != http.StatusOK {
				t.Fatalf("status %d", res.StatusCode)
			}
			if !strings.Contains(body, "<title>") || !strings.Contains(body, title) {
				t.Errorf("title missing %q", title)
			}
			if !strings.Contains(body, `<link rel="canonical" href="http://localhost:3000`+path) {
				t.Error("canonical link missing")
			}
			if !strings.Contains(body, `application/ld+json`) {
				t.Error("structured data missing")
			}
			if strings.Contains(body, "noindex") {
				t.Error("GET page must be indexable")
			}
			if csp := res.Header.Get("Content-Security-Policy"); !strings.Contains(csp, "script-src 'self'") {
				t.Errorf("CSP header = %q", csp)
			}
			if res.Header.Get("X-Content-Type-Options") != "nosniff" {
				t.Error("nosniff missing")
			}
		})
	}
}

func TestNotFound(t *testing.T) {
	app := newApp(t)
	res, body := do(t, app, httptest.NewRequest(http.MethodGet, "/nope", nil))
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("status %d", res.StatusCode)
	}
	if !strings.Contains(body, "Page not found") || !strings.Contains(body, "noindex") {
		t.Error("404 page should be rendered and noindex")
	}
}

func TestSEOFiles(t *testing.T) {
	app := newApp(t)
	res, body := do(t, app, httptest.NewRequest(http.MethodGet, "/sitemap.xml", nil))
	if res.StatusCode != http.StatusOK || !strings.Contains(body, "<loc>http://localhost:3000/decrypt</loc>") {
		t.Errorf("sitemap: %d %s", res.StatusCode, body)
	}
	res, body = do(t, app, httptest.NewRequest(http.MethodGet, "/robots.txt", nil))
	if res.StatusCode != http.StatusOK || !strings.Contains(body, "Sitemap: http://localhost:3000/sitemap.xml") {
		t.Errorf("robots: %d %s", res.StatusCode, body)
	}
}

func TestStaticAssets(t *testing.T) {
	app := newApp(t)
	for path, ctype := range map[string]string{
		"/public/js/app.js?v=1":   "javascript",
		"/public/js/htmx.js?v=1":  "javascript",
		"/public/css/app.css?v=1": "text/css",
		"/favicon.ico":            "image/",
		"/public/images/og.png":   "image/png",
		"/site.webmanifest":       "",
	} {
		res, _ := do(t, app, httptest.NewRequest(http.MethodGet, path, nil))
		if res.StatusCode != http.StatusOK {
			t.Errorf("%s: status %d", path, res.StatusCode)
			continue
		}
		if !strings.Contains(res.Header.Get("Content-Type"), ctype) {
			t.Errorf("%s: content type %q", path, res.Header.Get("Content-Type"))
		}
	}
	// locally assets change without a version bump, so nothing is cached
	res, _ := do(t, app, httptest.NewRequest(http.MethodGet, "/public/js/app.js?v=1", nil))
	if got := res.Header.Get("Cache-Control"); got != "no-cache" {
		t.Errorf("local asset Cache-Control = %q", got)
	}
}

func TestStaticAssetsCachedInProduction(t *testing.T) {
	app := newAppEnv(t, "prod")
	res, _ := do(t, app, httptest.NewRequest(http.MethodGet, "/public/js/app.js?v=1.2.3", nil))
	if got := res.Header.Get("Cache-Control"); !strings.Contains(got, "immutable") {
		t.Errorf("versioned asset Cache-Control = %q", got)
	}
	res, _ = do(t, app, httptest.NewRequest(http.MethodGet, "/public/js/app.js", nil))
	if got := res.Header.Get("Cache-Control"); strings.Contains(got, "immutable") {
		t.Errorf("unversioned asset must not be immutable: %q", got)
	}
}

// Regression: in production, POST /decrypt with only password + encrypted text
// (no file) panicked with "index out of range [0]" and the user could not
// recover a phrase they had just encrypted. It must reveal the phrase.
func TestDecryptTextOnlyRegression(t *testing.T) {
	app := newApp(t)
	for name, req := range map[string]*http.Request{
		"multipart":  multipartReq(t, "/decrypt", map[string]string{"password": password, "message": legacy}, nil),
		"urlencoded": formReq("/decrypt", url.Values{"password": {password}, "message": {legacy}}),
		// the old result page rendered " {{ encrypted }}" with a leading space,
		// so copied text often carries extra whitespace
		"padded": formReq("/decrypt", url.Values{"password": {password}, "message": {"  " + legacy + "\n"}}),
	} {
		t.Run(name, func(t *testing.T) {
			res, body := do(t, app, req)
			if res.StatusCode != http.StatusOK {
				t.Fatalf("status %d", res.StatusCode)
			}
			if !strings.Contains(html.UnescapeString(body), phrase) {
				t.Error("phrase not revealed")
			}
			if res.Header.Get("Cache-Control") != "no-store" || !strings.Contains(body, "noindex") {
				t.Error("result page must be no-store and noindex")
			}
		})
	}
}

func TestDecryptErrors(t *testing.T) {
	app := newApp(t)
	cases := map[string]url.Values{
		"wrong password": {"password": {"nope-nope"}, "message": {legacy}},
		"no password":    {"message": {legacy}},
		"nothing":        {"password": {password}},
		"garbage":        {"password": {password}, "message": {"hello world"}},
	}
	for name, v := range cases {
		t.Run(name, func(t *testing.T) {
			res, body := do(t, app, formReq("/decrypt", v))
			if res.StatusCode != http.StatusUnprocessableEntity {
				t.Fatalf("status %d", res.StatusCode)
			}
			if !strings.Contains(body, "alert-error") {
				t.Error("error message not shown")
			}
		})
	}
}

var ciphertextRe = regexp.MustCompile(`id="ciphertext"[^>]*>([^<]+)<`)

func TestEncryptThenDecrypt(t *testing.T) {
	app := newApp(t)
	res, body := do(t, app, formReq("/encrypt", url.Values{"phrase": {phrase}, "password": {password}, "confirm": {password}}))
	if res.StatusCode != http.StatusOK {
		t.Fatalf("encrypt status %d", res.StatusCode)
	}
	m := ciphertextRe.FindStringSubmatch(body)
	if m == nil {
		t.Fatal("ciphertext not found in result page")
	}
	sealed := html.UnescapeString(m[1])

	_, body = do(t, app, formReq("/decrypt", url.Values{"password": {password}, "message": {sealed}}))
	if !strings.Contains(html.UnescapeString(body), phrase) {
		t.Error("round trip did not reveal the phrase")
	}
}

func TestEncryptValidation(t *testing.T) {
	app := newApp(t)
	res, body := do(t, app, formReq("/encrypt", url.Values{"phrase": {phrase}, "password": {password}, "confirm": {"different1"}}))
	if res.StatusCode != http.StatusUnprocessableEntity || !strings.Contains(body, "alert-error") {
		t.Errorf("mismatch: status %d", res.StatusCode)
	}
	if strings.Contains(body, password) {
		t.Error("password must never be echoed back")
	}
}

func TestEmbedThenDecryptImage(t *testing.T) {
	app := newApp(t)
	req := multipartReq(t, "/embed",
		map[string]string{"mode": "encrypt", "phrase": phrase, "password": password, "confirm": password},
		map[string][2]any{"file": {"holiday photo.png", coverPNG(t)}})
	req.Header.Set("Accept", "application/json")
	res, body := do(t, app, req)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("embed status %d: %s", res.StatusCode, body)
	}
	if res.Header.Get("Content-Type") != "image/png" {
		t.Fatalf("content type %q", res.Header.Get("Content-Type"))
	}
	if cd := res.Header.Get("Content-Disposition"); !strings.Contains(cd, "-stegano.png") {
		t.Errorf("Content-Disposition = %q", cd)
	}
	if res.Header.Get("Cache-Control") != "no-store" {
		t.Error("PNG with a secret must be no-store")
	}

	res, out := do(t, app, multipartReq(t, "/decrypt",
		map[string]string{"password": password},
		map[string][2]any{"file": {"x.png", []byte(body)}}))
	if res.StatusCode != http.StatusOK || !strings.Contains(html.UnescapeString(out), phrase) {
		t.Errorf("decrypt image: status %d", res.StatusCode)
	}
}

func TestEmbedErrorsJSON(t *testing.T) {
	app := newApp(t)
	req := multipartReq(t, "/embed", map[string]string{"mode": "encrypt", "phrase": phrase, "password": "short"}, nil)
	req.Header.Set("Accept", "application/json")
	res, body := do(t, app, req)
	if res.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("status %d", res.StatusCode)
	}
	var out struct{ Errors []string }
	if err := json.Unmarshal([]byte(body), &out); err != nil || len(out.Errors) == 0 {
		t.Fatalf("want JSON errors, got %q (%v)", body, err)
	}
}

func TestEmbedErrorsHTML(t *testing.T) {
	app := newApp(t)
	res, body := do(t, app, multipartReq(t, "/embed", map[string]string{"mode": "sealed", "phrase": "not encrypted"}, nil))
	if res.StatusCode != http.StatusUnprocessableEntity || !strings.Contains(body, "alert-error") {
		t.Errorf("status %d", res.StatusCode)
	}
	if !strings.Contains(body, "not encrypted") {
		t.Error("form should keep the user's text")
	}
}

func TestEmbedPrefill(t *testing.T) {
	app := newApp(t)
	res, body := do(t, app, formReq("/embed", url.Values{"intent": {"prefill"}, "mode": {"sealed"}, "phrase": {legacy}}))
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status %d", res.StatusCode)
	}
	if !strings.Contains(html.UnescapeString(body), legacy) {
		t.Error("ciphertext not prefilled")
	}
	if !regexp.MustCompile(`id="mode-sealed"\s+checked`).MatchString(body) {
		t.Error("sealed mode not selected")
	}
}
