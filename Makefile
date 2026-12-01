.PHONY: build run air test cover version release-check docker
.SILENT: build run
.DEFAULT_GOAL := run

# The release version comes from lazyver and is baked into the binary.
VERSION ?= $(shell sed -n 's/^version: *v//p' .lazyver.yaml)
LDFLAGS := -s -w -X github.com/audryus/steganocc/config.Version=$(VERSION)

# CGO off: the binary runs in a scratch image. GOOS/GOARCH come from the env.
build:
	@CGO_ENABLED=0 go build -trimpath -ldflags="$(LDFLAGS)" -o bin/app -buildvcs=false

run: build
	@./bin/app

# used by .air.toml
air:
	@go build -ldflags="$(LDFLAGS)" -o bin/app -buildvcs=false

# bump .lazyver.yaml from the commit history and (re)install the git hooks
version:
	@lazyver semver -o

# what CI checks on a pull request: the version must be new
release-check:
	@sh .github/scripts/check-version.sh

test:
	@go clean -testcache
	@go run gotest.tools/gotestsum@latest --packages="./..." --format testdox

cover:
	@go test -coverprofile=coverage.out ./... && go tool cover -func=coverage.out | tail -1

docker: build
	docker build -f ./build/Dockerfile -t audryus/stegano-cc:v$(VERSION) .
