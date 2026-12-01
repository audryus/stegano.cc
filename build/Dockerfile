# Nothing is compiled here: build bin/app first (`make build`, CGO off, with
# GOOS/GOARCH for the target). Compiling on the CI runner is much faster.
FROM alpine:3 AS certs

FROM scratch
WORKDIR /app
COPY --from=certs /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
# templates, static files and the default config are embedded in the binary
COPY ./bin/app ./bin/app
USER 65534:65534
EXPOSE 3000
ENTRYPOINT ["/app/bin/app"]
