package middleware

import (
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestClientIP(t *testing.T) {
	cases := []struct {
		name    string
		headers map[string]string
		want    string
	}{
		{"cloudflare wins", map[string]string{"CF-Connecting-IP": "1.1.1.1", "X-Forwarded-For": "2.2.2.2"}, "1.1.1.1"},
		{"first forwarded hop", map[string]string{"X-Forwarded-For": " 3.3.3.3 , 10.0.0.1"}, "3.3.3.3"},
		{"socket fallback", nil, "0.0.0.0"},
		{"empty forwarded", map[string]string{"X-Forwarded-For": " ,"}, "0.0.0.0"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			app := fiber.New()
			app.Get("/", func(c *fiber.Ctx) error { return c.SendString(ClientIP(c)) })
			req := httptest.NewRequest("GET", "/", nil)
			for k, v := range tc.headers {
				req.Header.Set(k, v)
			}
			resp, err := app.Test(req)
			if err != nil {
				t.Fatal(err)
			}
			body, _ := io.ReadAll(resp.Body)
			if string(body) != tc.want {
				t.Fatalf("got %q want %q", body, tc.want)
			}
		})
	}
}

func TestSecurityHeadersOnErrors(t *testing.T) {
	app := fiber.New()
	app.Use(SecurityHeaders(true))
	app.Get("/boom", func(c *fiber.Ctx) error { return fiber.ErrInternalServerError })
	resp, err := app.Test(httptest.NewRequest("GET", "/boom", nil))
	if err != nil {
		t.Fatal(err)
	}
	csp := resp.Header.Get("Content-Security-Policy")
	if !strings.Contains(csp, "script-src 'self';") || strings.Contains(csp, "unsafe") || !strings.Contains(csp, "upgrade-insecure-requests") {
		t.Fatalf("unexpected CSP: %q", csp)
	}
	for _, h := range []string{"X-Content-Type-Options", "X-Frame-Options", "Strict-Transport-Security", "Referrer-Policy"} {
		if resp.Header.Get(h) == "" {
			t.Errorf("missing %s on error response", h)
		}
	}
}

func TestSecurityHeadersLocal(t *testing.T) {
	app := fiber.New()
	app.Use(SecurityHeaders(false))
	app.Get("/", func(c *fiber.Ctx) error { return nil })
	resp, _ := app.Test(httptest.NewRequest("GET", "/", nil))
	if resp.Header.Get("Strict-Transport-Security") != "" || strings.Contains(resp.Header.Get("Content-Security-Policy"), "upgrade-insecure") {
		t.Fatal("HSTS / upgrade-insecure-requests must be off locally")
	}
}

func TestRateLimitOnlyPosts(t *testing.T) {
	app := fiber.New()
	app.Use(RateLimit(2))
	app.All("/", func(c *fiber.Ctx) error { return nil })

	do := func(method, ip string) int {
		req := httptest.NewRequest(method, "/", nil)
		req.Header.Set("CF-Connecting-IP", ip)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		return resp.StatusCode
	}

	for range 5 {
		if code := do("GET", "9.9.9.9"); code != 200 {
			t.Fatalf("GET must never be limited, got %d", code)
		}
	}
	if do("POST", "9.9.9.9") != 200 || do("POST", "9.9.9.9") != 200 {
		t.Fatal("first two POSTs must pass")
	}
	if code := do("POST", "9.9.9.9"); code != fiber.StatusTooManyRequests {
		t.Fatalf("third POST should be limited, got %d", code)
	}
	if code := do("POST", "8.8.8.8"); code != 200 {
		t.Fatalf("other clients must not be affected, got %d", code)
	}
}
