// Package config loads runtime configuration from the environment.
package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds runtime configuration sourced from environment variables.
type Config struct {
	Port string // HTTP listen port
	// GSSettings is the default Ghostscript -dPDFSETTINGS preset (no leading
	// slash) used when a request does not specify a compression level.
	GSSettings  string
	MaxUploadMB int64 // max total upload size, in megabytes
	// CORSAllowedOrigins are the browser origins (e.g. the application shell)
	// allowed to call the API cross-origin.
	CORSAllowedOrigins []string
	// IDPJWKSEndpoint is vauthenticator's JWKS URL, used to verify bearer
	// tokens. Required: the server refuses to start without it.
	IDPJWKSEndpoint string
	// RequiredRole is the authority a token must carry to use the API.
	RequiredRole string
	// MaxConcurrentJobs bounds how many merges run at once; further requests
	// get 503 instead of queueing, so memory and disk use stay bounded.
	MaxConcurrentJobs int64
	// ProcessingTimeout caps one merge + compression; Ghostscript is killed
	// when it expires.
	ProcessingTimeout time.Duration
}

// Load reads configuration from the environment, applying defaults for any
// value that is unset or invalid.
func Load() Config {
	return Config{
		Port:               envOr("PORT", "8080"),
		GSSettings:         envOr("GS_SETTINGS", "ebook"),
		MaxUploadMB:        envInt("MAX_UPLOAD_MB", 200),
		CORSAllowedOrigins: envList("CORS_ALLOWED_ORIGINS"),
		IDPJWKSEndpoint:    os.Getenv("IDP_JWKS_ENDPOINT"),
		RequiredRole:       envOr("REQUIRED_ROLE", "ROLE_USER"),
		MaxConcurrentJobs:  envInt("MAX_CONCURRENT_JOBS", 2),
		ProcessingTimeout:  time.Duration(envInt("PROCESSING_TIMEOUT_SECONDS", 120)) * time.Second,
	}
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func envInt(key string, def int64) int64 {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil && n > 0 {
			return n
		}
	}
	return def
}

// envList reads a comma-separated list, dropping blank entries.
func envList(key string) []string {
	var out []string
	for _, v := range strings.Split(os.Getenv(key), ",") {
		if v = strings.TrimSpace(v); v != "" {
			out = append(out, v)
		}
	}
	return out
}
