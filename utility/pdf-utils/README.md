# pdf-utils

General-purpose PDF API for the OnlyOne Portal **Utility** section, built on the shared
[golang-web-framework](../../core-services/golang-web-framework) like plan-api. Imported from
[`mrFlick72/pdf-joiner`](https://github.com/mrFlick72/pdf-joiner) (backend only — the UI lives in the
application shell at `portal/application-shell/src/utility/`). Hexagonal like plan-api: see `AGENTS.md`.

Ghostscript merges the uploaded PDFs in order and compresses the result in one run. If `gs` is missing
(local dev) pdfcpu merges them, uncompressed.

## API

```
POST /api/merge?level=<screen|ebook|printer|prepress>
  Authorization: Bearer <vauthenticator access token>
  Content-Type: multipart/form-data
  Field: files  (one or more PDFs, order preserved)
  Response: application/pdf (merged.pdf)

GET /management/health  -> 200 {"status":"UP"}   (framework, unauthenticated)
```

Authentication, CORS, access logs and OpenTelemetry come from the framework's `WebServerProvisioner`:
401 for a missing/invalid token, 403 without `user.required-role`.

Inputs are untrusted: every upload must start with `%PDF-` (else 400) so only Ghostscript's PDF interpreter
runs, gs runs with `-dSAFER`, at most 32 MB of an upload stays in RAM, jobs are capped and time-limited, and
the image runs as non-root uid 65532.

## Run

```bash
CONFIG_FILE_LOCATION=test/application.yml go run .   # needs Go 1.25+, optionally Ghostscript
go test -tags test ./...   # fixtures in internal/test are behind the test tag

# image (what the build pipeline does: compile from the repo checkout, then a runtime-only image)
CGO_ENABLED=0 GOOS=linux go build -o app . && docker build -t pdf-utils .
```

## Configuration

YAML at `CONFIG_FILE_LOCATION` (see `test/application.yml`). Framework keys (`server.*`, `idp.jwks-endpoint`,
`user.required-role`, `cors.allowed.origins`, `logger.*`, `otel.*`) are documented in the framework's readme.
pdf-utils sets two of them on purpose and adds its own:

| Key                       | Default | Description                                                             |
|---------------------------|---------|-------------------------------------------------------------------------|
| `server.read-timeout`     | `30s`   | **Raise it** (e.g. `5m`): bounds a slow upload                          |
| `server.write-timeout`    | `30s`   | **Raise it** (e.g. `12m`): counted from the request headers, so it must cover upload + processing + download |
| `pdf.gs-settings`         | `ebook` | Default preset when a request omits `level`                             |
| `pdf.max-upload-mb`       | `200`   | Max total upload size per request                                       |
| `pdf.max-concurrent-jobs` | `2`     | Merges running at once; further requests get 503                        |
| `pdf.processing-timeout`  | `2m`    | Cap on one merge + compression; Ghostscript is killed past it           |

Presets (`screen` < `ebook` < `printer` < `prepress`) map to Ghostscript's `-dPDFSETTINGS`.
