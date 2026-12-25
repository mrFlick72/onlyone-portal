# AGENTS.md

Guidance for AI coding agents working in `utility/pdf-utils/`. See `README.md` for the API and config.

## Layout (same shape as plan-api)

```
main.go             # WebServerProvisioner.ConfigureEngine → RegisterEndpoints → StartEngine
config/             # wiring from the framework's config manager (pdf.* keys)
web/pdf/            # Gin endpoint: upload limits, %PDF- check, job slots, timeout
internal/pdf/       # Ghostscript merge + compression (pdfcpu fallback)
test/application.yml  # local config
Dockerfile          # runtime-only: alpine + ghostscript + the prebuilt ./app
```

## Key decisions

- **Shared framework, like every Go service.** Auth (`middleware/security`), CORS, health
  (`/management/health`), logging and OTel come from `core-services/golang-web-framework` through the local
  `replace`. Do not reimplement them here.
- **Built like plan-api, not as a self-contained Docker build.** The `replace` points at
  `../../core-services`, outside a Docker context rooted here, so the pipeline's go buildspec compiles `./app`
  from the repo checkout and the Dockerfile only adds Ghostscript and the binary. `main.go` must stay at the
  module root (`go build -o app .`).
- **Raise the framework's server timeouts.** Its 30s `read-timeout`/`write-timeout` defaults drop large
  merges (`write-timeout` runs from the request headers). Keep them raised in every config.
- **Ghostscript merges and compresses in one run.** Unlike upstream pdf-joiner (pdfcpu merge → gs compress),
  the merge is a subprocess too, so the processing deadline can kill it; an in-process pdfcpu merge of a hostile
  file cannot be cancelled. pdfcpu merges only when `gs` is missing; do not move merging back in-process.
- **Only real PDFs reach Ghostscript.** gs picks its interpreter from the content, so every upload must start
  with `%PDF-` at offset 0 (`hasPDFSignature`), or it is rejected with 400; otherwise a renamed PostScript
  program would run in gs's PostScript interpreter.
- **Temp files, not in-memory buffers.** Ghostscript needs file paths: uploads go to `os.MkdirTemp` (also gs's
  `TMPDIR`), removed in a `defer`.
- **Order preservation.** Files are merged in upload order. Do not sort or deduplicate server-side.

## Commands

```bash
go build ./... && go vet ./... && go test ./...
```
