.PHONY: build run air test cover version release docker
.SILENT: build run
.DEFAULT_GOAL := run

# CGO off: the binary runs in a scratch image.
build:
	@CGO_ENABLED=0 go build -ldflags="-w -s" -o bin/app -buildvcs=false

run: build
	@./bin/app

# used by .air.toml
air:
	@go build -o bin/app -buildvcs=false

version:
	@lazyver semver

test:
	@go clean -testcache
	@go run gotest.tools/gotestsum@latest --packages="./..." --format testdox

cover:
	@go test -coverprofile=coverage.out ./... && go tool cover -func=coverage.out | tail -1

release:
	@goreleaser release --clean

docker: build
	docker build -f ./build/Dockerfile -t audryus/stegano-site .
