# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project

stegano.cc is a Go (1.27+) web app built on Fiber v2. It encrypts a secret with a password (AES-256-GCM, PBKDF2 key), hides the ciphertext in an image with LSB steganography, and reverses both. It is aimed at protecting BIP39 wallet phrases. The UI is server-rendered `html/template` pages, enhanced with htmx (`hx-boost`) and a vanilla `public/js/app.js`. There is no CSS framework: `public/css/app.css` is hand-written.

## Commands

- `make run` (the default target): builds `bin/app` (CGO off) and serves http://localhost:3000
- `make test`: runs every package through gotestsum (testdox format). Plain `go test ./...` also works.
- Run a single test: `go test ./decrypt/control -run TestDecryptTextOnly -v`
- `air`: live reload via `make air` (Linux paths)
- `make docker`: `build/Dockerfile` does **not** compile anything. It copies a prebuilt `bin/app` into a `scratch` image, because building inside Docker is too slow in GitHub Actions. Keep it that way. `build/Dockerfile.local` (used by docker-compose) does compile inside Docker.
- Versioning: `make version` runs lazyver (github.com/audryus/lazyver). It installs git hooks that bump `.lazyver.yaml` from the conventional-commit prefix (`feat:`, `docs:`, `chore:` → minor; `fix:`, `refactor:` → patch) and amend the file into the same commit. `make build` injects that version with `-ldflags -X …/config.Version`, so `config.yaml`'s `version: dev` is never edited by hand.
- Pushing any branch other than `trunk` opens or updates a PR to trunk (`auto-pr.yml`, authored with the `TOKEN` PAT so the PR's CI is triggered).
- CI (`.github/workflows/ci.yml`): PRs run tests plus `make release-check` (`.github/scripts/check-version.sh`: the version must be new). Pushes to `trunk` test, create the `vX.Y.Z` tag, then dispatch `release.yml` on that tag. A tag pushed with GITHUB_TOKEN doesn't trigger workflows, but a dispatch does. Release builds linux/arm64, pushes `audryus/stegano-cc:vX.Y.Z` and `:latest`, and creates the GitHub release.

## Architecture

**Single binary.** Templates (`//go:embed` in each boundary and in `view/`), static files (`public/`) and the default `config/config.yaml` are embedded. The binary runs from any working directory.

**fx wiring** is in `server/server.go`: `server.Module` provides config, logger, `view.Renderer` and the `*fiber.App`, then invokes, in order, `middleware.Fiber`, `public.Handle`, the page boundaries and finally `NotFound`. `main.go` adds `server.Start`. Tests use `server.Module` without `Start`. To add a page, add its `New` to the `fx.Invoke` list before `NotFound`, and add it to `public.Pages` (the sitemap).

**BCE layout:**
- `entity/cipher`: Seal/Open plus the ciphertext format. `entity/stego`: Embed/Extract/Decode (with pixel limits) and Capacity. `entity/problem`: `problem.Error` is a user-facing validation error. `problem.Messages(err)` flattens `errors.Join` trees into friendly strings and turns unknown errors into a generic message.
- `<feature>/control`: an `Input` struct, validation and the use case. No HTTP. Validation errors are `problem.Error` sentinels joined with `errors.Join`.
- `<feature>/boundary`: Fiber handlers plus the `.html` page (defines `{{define "content"}}`), parsed with `r.MustPage(src)` on top of `view/layout.html`, `partials.html` and `icons.html`.

**Wire formats that must stay compatible** (existing images and ciphertexts depend on them, and the legacy fixtures in the tests enforce it):
- Ciphertext is `base64std(nonce[12] || AES-GCM ciphertext+tag || salt[16])`, with the salt at the **end**. PBKDF2-SHA256 runs 100k iterations.
- Embedded payload is a 4-byte big-endian length followed by the ciphertext string bytes. Bits are written MSB-first into the LSB of R, G, then B, row-major. Alpha is untouched, and the output is always PNG. `stego` works on NRGBA (straight alpha), so the LSBs survive in transparent pixels.

**Rendering.** `view.Renderer.Render(c, status, page, view.Data{Meta, Errors, Form, Result})`. `Meta` drives the title, description, canonical, breadcrumbs, JSON-LD and the active nav item. Responses to anything other than GET/HEAD are automatically `no-store` and `noindex`, because they contain secrets. Never echo passwords back into `Form`. Use `view.OptionalFile` for uploads: a missing file is not an error, and an old `files[0]` panic came from exactly this. Errors from handlers go to `server.ErrorHandler`, which returns JSON when `Accept: application/json` and the HTML error page otherwise.

**Frontend constraints.**
- The CSP is strict (`script-src 'self'`, `style-src 'self'`): no inline scripts, styles or `style=` attributes. JS changes classes and data attributes only.
- htmx config is in the `<meta name="htmx-config">` of `view/layout.html`. `historyCacheSize: 0` keeps secrets out of sessionStorage. 4xx/5xx responses are swapped so validation pages render.
- `app.js` initialises idempotently on `DOMContentLoaded` and `htmx:load` (`data-*` hooks: `data-toggle-password`, `data-strength`, `data-match`, `data-wordcount`, `data-dropzone`, `data-copy`, `data-secret`, `data-embed-form`, …).
- The embed form opts out of boost and posts with `fetch` to download the PNG. Everything must still work with JS disabled.
- Static URLs use the `asset` template func (`?v=<version>`, cached as immutable).

**Middleware** (`middleware/middleware.go`): recover, request id (`X-Kong-Request-Id`), zerolog access log (never logs bodies; skips `/public/`), security headers + CSP, compression, and a POST-only rate limiter keyed by `CF-Connecting-IP` / the first `X-Forwarded-For` hop. The rate limiter is disabled when `ENV=local`.

**Config.** `config.New()` layers the embedded YAML, then `$CONF_DIR/config.yaml` if that file exists (partial overrides; a missing file is ignored because the image ships only the binary), then env overrides: `ENV`, `SERVER_ADDR` (public base URL for canonical/OG/sitemap), `HTTP_ADDR`, `LOGGER_LEVEL`, `RATE_LIMIT`, `APP_VERSION`.

## Tests

Unit tests live next to the code (`*_test.go` with fixtures under `testdata/`). `tests/http` drives the whole app with `fxtest` + `app.Test`, covering pages, SEO files, headers, the encrypt→decrypt and embed→decrypt round trips, and the text-only decrypt regression. The decrypt tests use a fixed legacy ciphertext and legacy embedded images, so a wire-format change breaks them on purpose.
