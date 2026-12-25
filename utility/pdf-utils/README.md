# pdf-utils

General-purpose PDF API for the OnlyOne Portal **Utility** section. Imported from
[`mrFlick72/pdf-joiner`](https://github.com/mrFlick72/pdf-joiner) (backend only — the UI lives in the
application shell at `portal/application-shell/src/utility/`).

Merges uploaded PDFs in-process with [pdfcpu](https://github.com/pdfcpu/pdfcpu), then compresses the
result with [Ghostscript](https://www.ghostscript.com/). If `gs` is missing it returns the merged,
uncompressed PDF instead of failing.

Inputs are untrusted: Ghostscript runs with `-dSAFER`, uploads are kept in RAM only up to 32 MB (the
rest spills to `/tmp`), jobs are capped and time-limited, and the image runs as non-root uid 65532.

## API

```
POST /api/merge?level=<screen|ebook|printer|prepress>
  Content-Type: multipart/form-data
  Field: files  (one or more PDFs, order preserved)
  Response: application/pdf (merged.pdf)

GET /health  -> 200 ok
```

`/api/*` requires `Authorization: Bearer <vauthenticator access token>`, checked with the same rules as the shared
Go framework: 401 if the token is missing, invalid, expired or has no `user_name`; 403 if `authorities` lacks
`REQUIRED_ROLE`. `/health` is open.

## Run

```bash
IDP_JWKS_ENDPOINT=http://local.api.vauthenticator.com:9090/oauth2/jwks go run ./cmd/server   # :8080, Go 1.24+, optionally Ghostscript
go test ./...
docker build -t pdf-utils .
```

## Configuration

| Variable               | Default | Description                                                       |
|------------------------|---------|-------------------------------------------------------------------|
| `PORT`                 | `8080`  | HTTP listen port                                                  |
| `GS_SETTINGS`          | `ebook` | Default compression preset when a request omits `level`           |
| `MAX_UPLOAD_MB`        | `200`   | Max total upload size in MB                                       |
| `CORS_ALLOWED_ORIGINS` | (none)  | Comma-separated browser origins allowed cross-origin (the shell) |
| `IDP_JWKS_ENDPOINT`    | —       | **Required.** vauthenticator JWKS URL; startup fails without it   |
| `REQUIRED_ROLE`        | `ROLE_USER` | Authority a token must carry to use `/api/*`                  |
| `MAX_CONCURRENT_JOBS`  | `2`     | Merges running at once; further requests get 503                  |
| `PROCESSING_TIMEOUT_SECONDS` | `120` | Cap on one merge + compression; Ghostscript is killed past it |

Presets (`screen` < `ebook` < `printer` < `prepress`) map to Ghostscript's `-dPDFSETTINGS`.
