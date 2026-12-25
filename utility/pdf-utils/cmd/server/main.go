// Command server runs the PDF joiner HTTP API.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/mrflick72/onlyone-portal/utility/pdf-utils/internal/auth"
	"github.com/mrflick72/onlyone-portal/utility/pdf-utils/internal/config"
	"github.com/mrflick72/onlyone-portal/utility/pdf-utils/internal/handler"
	"github.com/mrflick72/onlyone-portal/utility/pdf-utils/internal/pdf"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	// Cancelled on SIGINT/SIGTERM: stops the JWKS refresh and triggers shutdown.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg := config.Load()
	if cfg.IDPJWKSEndpoint == "" {
		log.Error("IDP_JWKS_ENDPOINT is required")
		os.Exit(1)
	}
	keySet, err := auth.NewCachedJWKSet(ctx, cfg.IDPJWKSEndpoint)
	if err != nil {
		log.Error("could not load the IDP signing keys", "err", err)
		os.Exit(1)
	}

	proc := pdf.NewProcessor(cfg.GSSettings)
	h := handler.New(proc, handler.Limits{
		MaxUploadMB:       cfg.MaxUploadMB,
		MaxConcurrentJobs: cfg.MaxConcurrentJobs,
		ProcessingTimeout: cfg.ProcessingTimeout,
	}, cfg.CORSAllowedOrigins, auth.Middleware(keySet, cfg.RequiredRole, log), log)

	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: h.Routes(),
		// Only bound header reads. Compressing large PDFs can take a while, so we
		// deliberately leave the overall write deadline open.
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Info("server listening", "addr", srv.Addr, "default_gs_settings", cfg.GSSettings, "required_role", cfg.RequiredRole)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("server error", "err", err)
			os.Exit(1)
		}
	}()

	// Block until SIGINT/SIGTERM, then shut down gracefully.
	<-ctx.Done()

	log.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error("shutdown error", "err", err)
	}
}
