# syntax=docker/dockerfile:1

# --- Build stage ---
FROM golang:1.24-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

# --- Runtime stage ---
FROM alpine:3.20
# Ghostscript performs the PDF compression pass.
RUN apk add --no-cache ghostscript
COPY --from=build /out/server /usr/local/bin/server
# Numeric non-root user, so Kubernetes runAsNonRoot can verify it.
USER 65532:65532
ENV PORT=8080
EXPOSE 8080
ENTRYPOINT ["server"]
