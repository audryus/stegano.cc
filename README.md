# stegano.cc

[![CI](https://github.com/audryus/stegano.cc/actions/workflows/ci.yml/badge.svg?branch=trunk)](https://github.com/audryus/stegano.cc/actions/workflows/ci.yml?query=branch%3Atrunk)
[![Release](https://github.com/audryus/stegano.cc/actions/workflows/release.yml/badge.svg)](https://github.com/audryus/stegano.cc/actions/workflows/release.yml)
[![Latest release](https://img.shields.io/github/v/release/audryus/stegano.cc?sort=semver)](https://github.com/audryus/stegano.cc/releases/latest)
[![Docker image](https://img.shields.io/docker/v/audryus/stegano-cc?sort=semver&label=docker&arch=arm64)](https://hub.docker.com/r/audryus/stegano-cc)
[![Go version](https://img.shields.io/github/go-mod/go-version/audryus/stegano.cc)](go.mod)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

**stegano.cc** encrypts a secret, such as a BIP39 wallet recovery phrase, with a password, then hides it invisibly inside an ordinary photo. To get the secret back you need both the image **and** the password.

- 🔐 **Encrypt**: AES-256-GCM, key derived with PBKDF2-SHA256 (100,000 rounds, random 16-byte salt).
- 🖼️ **Hide**: LSB steganography in the red, green and blue channels. The output is a lossless PNG that looks like the original.
- 🔓 **Reveal**: upload the PNG and/or paste the encrypted text, then enter the password. A wrong password or a modified image is detected. You never get garbage back.
- 🧾 **Nothing stored**: everything is processed in memory. Form contents are never logged and results are sent with `Cache-Control: no-store`.

Built with Go and [Fiber](https://gofiber.io). The pages are server-rendered with `html/template`, enhanced with [htmx](https://htmx.org) and a small vanilla script. They work with JavaScript disabled.

## Running

Requires Go 1.27+.

```bash
make run          # build bin/app and serve http://localhost:3000
air               # live reload (uses `make air`)
make test         # all tests (gotestsum, testdox output)
go test ./...     # same, plain
```

Templates, static files and the default `config/config.yaml` are embedded, so `bin/app` is a self-contained binary that runs from any directory.

### Docker

The image does not compile anything. Build the binary first (CI does this), then:

```bash
make docker                                         # builds bin/app (CGO off) + scratch image
docker compose -f ./build/docker-compose.yaml up --build   # local image that compiles inside Docker
```

## Versioning, CI and releases

The version lives in `.lazyver.yaml` and is managed by [lazyver](https://github.com/audryus/lazyver). `make build` bakes it into the binary, which is why `config.yaml` says `dev`.

1. Run `make version` once per clone. It installs the git hooks.
2. Commit with conventional messages (`feat:`, `fix:`, …). The hook bumps `.lazyver.yaml` inside the same commit.
3. Push a branch. **Auto PR** opens a PR to `trunk`, or refreshes the description of the open one, showing the commits and the version that will be released. **CI** runs `go mod tidy -diff`, gofmt, vet, the race-enabled tests and a build. It also checks that the version is new: no existing tag, and higher than both the latest tag and trunk's version. You can run the same check locally with `make release-check`. govulncheck runs too, but only for information.
4. Merge. CI tests the merged result on `trunk`, creates the `vX.Y.Z` tag and starts **Release** on that tag, as its own run. Release builds `linux/arm64`, pushes `audryus/stegano-cc:vX.Y.Z` and `:latest` to Docker Hub, and creates a GitHub release with generated notes.

Pushing a `v*` tag by hand also triggers Release. To re-release an existing tag, open Release in the Actions tab, click "Run workflow" and pick the tag under "Use workflow from".

### Configuration

Defaults come from the embedded `config/config.yaml`. If `CONF_DIR` is set and contains a `config.yaml`, its keys override the defaults (a missing file is ignored). Environment variables always win:

| Variable       | Meaning                                                    |
|----------------|------------------------------------------------------------|
| `ENV`          | `local` disables the rate limiter and HTTPS upgrades       |
| `SERVER_ADDR`  | public base URL, used for canonical links, sitemap and OG tags |
| `HTTP_ADDR`    | listen address (default `0.0.0.0:3000`)                    |
| `LOGGER_LEVEL` | `debug`, `info`, `warn`, `error`                           |
| `RATE_LIMIT`   | POST requests per minute per client IP (default 20)        |
| `APP_VERSION`  | version shown in the footer and used to bust asset caches  |

## Project structure

The project follows **Boundary–Control–Entity**:

```plaintext
entity/      core domain, no HTTP
  cipher/    AES-GCM + PBKDF2, ciphertext wire format
  stego/     LSB embed/extract, image decoding with size limits
  problem/   user-facing error messages
encrypt/ embed/ decrypt/
  control/   use cases + validation (plain Go, fully tested)
  boundary/  Fiber handlers + the page template
home/        landing page (FAQ, structured data)
view/        layout, partials, icons, renderer, request helpers
server/      fx wiring, Fiber app, error handler
middleware/  recover, request id, logging, security headers, rate limit
public/      embedded static files, robots.txt, sitemap.xml
config/ logger/
tests/http/  end-to-end tests through the whole HTTP stack
```

## Wire formats

Existing images and texts must keep working, so these never change:

- **Encrypted text**: `base64(nonce[12] ‖ AES-GCM ciphertext+tag ‖ salt[16])`.
- **Hidden payload**: a 4-byte big-endian length, then the encrypted text bytes. Bits are written MSB-first into the least significant bit of R, G, then B of each pixel, row by row. Alpha is untouched. The output is always PNG.

Keep the PNG as a *file*. Messaging apps and social networks re-compress images and erase the hidden data.

## License

[MIT](LICENSE)
