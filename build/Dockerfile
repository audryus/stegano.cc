FROM golang:1.27 AS builder

FROM scratch
WORKDIR /app
# templates, static files and the default config are embedded in the binary
COPY ./bin/app ./bin/app
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
EXPOSE 3000
ENTRYPOINT ["/app/bin/app"]
