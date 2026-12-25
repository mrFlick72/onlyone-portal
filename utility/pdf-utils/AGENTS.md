# AGENTS.md

Guidance for AI coding agents working in `utility/pdf-utils/`. See `README.md` for the API and config.

## Layout: hexagonal, same shape as plan-api

```
domain/pdf/                # the hexagon: no Gin, no framework, no engine imports
  model.go                 #   CompressionLevel, Document, MergedDocument, ErrNoDocuments, NotAPDFError
  service.go               #   MergeService: the merge use case and its rules
  merger.go                #   Merger: the driven port to the PDF engine
adapter/pdf/ghostscript/   # driven adapter: implements Merger (workspace, gs, pdfcpu fallback)
web/pdf/                   # driving adapter: Gin endpoint, HTTP limits, error → status mapping
config/                    # wiring: framework config → MergeService(ghostscript.Merger), web Limits
main.go                    # WebServerProvisioner.ConfigureEngine → RegisterEndpoints → StartEngine
internal/test/             # test fixtures (//go:build test)
test/application.yml       # local config
Dockerfile                 # runtime-only: alpine + ghostscript + the prebuilt ./app
```

Dependencies point inward: `web` and `adapter` import `domain`, never the reverse, and `domain` imports
only the standard library. Where things belong:
- **domain** — rules about *what* may be merged and how: at least one document, `.pdf` name + `%PDF-`
  signature, compression-level fallback, the processing timeout.
- **adapter** — *how* the engine runs: temp workspace, Ghostscript flags, `TMPDIR`, SIGTERM/kill, output cap,
  pdfcpu fallback. A new engine is a new `Merger` implementation, wired in `config`.
- **web** — HTTP only: job slots (taken before the body is read), upload size, multipart memory, mapping
  `ErrNoDocuments`/`NotAPDFError` → 400 and other errors → 422 (without leaking engine output).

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
- **Only real PDFs reach the engine.** gs picks its interpreter from the content, so `MergeService` requires
  every document to start with `%PDF-` at offset 0, or the request gets 400; otherwise a renamed PostScript
  program would run in gs's PostScript interpreter. The rule lives in the domain so every driving adapter gets it.
- **Temp files, not in-memory buffers.** Ghostscript needs file paths: the adapter copies documents into an
  `os.MkdirTemp` workspace (also gs's `TMPDIR`), removed by `MergedDocument.Cleanup` or on error.
- **Order preservation.** Files are merged in upload order. Do not sort or deduplicate server-side.

## Commands

```bash
go build ./... && go vet -tags test ./... && go test -tags test ./...   # -tags test: fixtures in internal/test
```
