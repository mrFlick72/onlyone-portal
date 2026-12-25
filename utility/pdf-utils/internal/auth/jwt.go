// Package auth verifies the vauthenticator-issued bearer tokens the portal's
// application shell sends, applying the same rules as the shared Go web
// framework's OAuth2 middleware (core-services/golang-web-framework/middleware/security)
// without pulling in Gin or its YAML config manager.
package auth

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/lestrrat-go/httprc/v3"
	"github.com/lestrrat-go/jwx/v3/jwk"
	"github.com/lestrrat-go/jwx/v3/jws"
	"github.com/lestrrat-go/jwx/v3/jwt"
)

const (
	jwkRefreshInterval  = 15 * time.Minute
	jwkBootFetchTimeout = 10 * time.Second
)

// NewCachedJWKSet fetches the IDP's JWKS and keeps it fresh in the background
// until ctx is cancelled. The initial fetch is bounded so an unreachable IDP
// fails startup fast instead of hanging.
func NewCachedJWKSet(ctx context.Context, jwksURL string) (jwk.Set, error) {
	cache, err := jwk.NewCache(ctx, httprc.NewClient())
	if err != nil {
		return nil, fmt.Errorf("jwk: new cache: %w", err)
	}

	bootCtx, cancel := context.WithTimeout(ctx, jwkBootFetchTimeout)
	defer cancel()
	if err := cache.Register(bootCtx, jwksURL, jwk.WithMinInterval(jwkRefreshInterval)); err != nil {
		return nil, fmt.Errorf("jwk: register %q: %w", jwksURL, err)
	}

	set, err := cache.CachedSet(jwksURL)
	if err != nil {
		return nil, fmt.Errorf("jwk: cached set %q: %w", jwksURL, err)
	}
	return set, nil
}

// Middleware rejects requests without a valid bearer token signed by a key in
// keySet: 401 when the token is missing, malformed, badly signed, expired or
// lacks a user_name claim; 403 when its authorities claim does not include
// requiredRole. OPTIONS (CORS preflight) requests pass through.
func Middleware(keySet jwk.Set, requiredRole string, log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodOptions {
				next.ServeHTTP(w, r)
				return
			}

			bearer, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
			if !ok || bearer == "" {
				reject(w, log, http.StatusUnauthorized, "missing or malformed Authorization header")
				return
			}

			// jwt.Parse also validates exp/nbf/iat.
			token, err := jwt.Parse([]byte(bearer), jwt.WithKeySet(keySet, jws.WithInferAlgorithmFromKey(true)))
			if err != nil {
				reject(w, log, http.StatusUnauthorized, "invalid token", "err", err)
				return
			}

			var userName string
			if err := token.Get("user_name", &userName); err != nil || userName == "" {
				reject(w, log, http.StatusUnauthorized, "token missing claim user_name")
				return
			}

			authorities, ok := authoritiesOf(token)
			if !ok || !slices.Contains(authorities, requiredRole) {
				reject(w, log, http.StatusForbidden, "user lacks required authority", "user", userName, "role", requiredRole)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func authoritiesOf(token jwt.Token) ([]string, bool) {
	var raw []any
	if err := token.Get("authorities", &raw); err != nil {
		return nil, false
	}
	out := make([]string, 0, len(raw))
	for _, v := range raw {
		s, ok := v.(string)
		if !ok {
			return nil, false
		}
		out = append(out, s)
	}
	return out, true
}

func reject(w http.ResponseWriter, log *slog.Logger, code int, msg string, args ...any) {
	log.Warn(msg, append(args, "status", code)...)
	http.Error(w, http.StatusText(code), code)
}
