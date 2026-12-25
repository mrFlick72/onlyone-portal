# AGENTS.md

Guidance for AI coding agents working in `utility/pdf-utils/`. See `README.md` for the API and config.

## Layout

```
cmd/server/         # main.go — config, wiring, graceful shutdown (stdlib net/http, not the shared Gin framework)
internal/auth/      # bearer-token check: cached JWKS + net/http middleware
internal/config/    # env-based config
internal/handler/   # HTTP handlers (merge, health) + CORS wrapper
internal/pdf/       # pdfcpu merge + Ghostscript compression wrapper
```

## Key decisions (inherited from pdf-joiner)

- **Ghostscript merges and compresses in one run.** `pdfcpu optimize` does not re-encode images; Ghostscript
  does. Unlike upstream pdf-joiner (pdfcpu merge → gs compress), the merge is done by Ghostscript too: a subprocess
  can be killed when the processing deadline expires, an in-process pdfcpu merge of a hostile file cannot. pdfcpu
  merges only when `gs` is missing (local dev); do not move merging back in-process.
- **Only real PDFs reach Ghostscript.** gs picks its interpreter from the content, so every upload must start
  with `%PDF-` at offset 0 (`hasPDFSignature`), or it is rejected with 400; otherwise a renamed PostScript
  program would run in gs's PostScript interpreter. Keep this check if the upload path changes.
- **Temp files, not in-memory buffers.** Ghostscript needs file paths: uploads go to `os.MkdirTemp`, removed
  in a `defer`. Do not stream PDFs through Ghostscript's stdin/stdout.
- **Order preservation.** Files are merged in upload order. Do not sort or deduplicate server-side.
- **JWT like the rest of the portal, without the framework.** `internal/auth` mirrors
  `core-services/golang-web-framework/middleware/security` (same jwx version, same claims: `user_name` → 401,
  `authorities ∋ REQUIRED_ROLE` → 403, `OPTIONS` skipped) but in plain `net/http`, so the service does not need Gin or
  the YAML config manager. Keep the two in step if the framework's rules change.
- **CORS before the mux.** The application shell calls from another origin; `withCORS` answers preflight
  itself because the mux's `POST /api/merge` pattern would reply 405 to `OPTIONS`.

## Commands

```bash
go build ./... && go vet ./... && go test ./...   # no build tags needed
```
