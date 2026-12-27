package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

// k8s liveness/readiness probes hit healthCheckPath every few seconds per
// pod; the default must skip it from the gin access log so probe traffic
// doesn't drown out real requests (see ADR 0005).
func TestAccessLogSkipPaths_DefaultSkipsHealthCheck(t *testing.T) {
	assert.Equal(t, []string{healthCheckPath}, accessLogSkipPaths(false))
}

// server.access-log.health-check-logging-enabled: true is the opt-in escape
// hatch to see health-check requests in the access log again.
func TestAccessLogSkipPaths_EnabledLogsHealthCheck(t *testing.T) {
	assert.Nil(t, accessLogSkipPaths(true))
}

// askedByABrowser sends the preflight a browser sends before a call that
// carries the given headers, and returns the headers the answer allows.
func askedByABrowser(origin, headers string) (int, []string) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.Use(corsConfigurer("https://onlyone-portal.com,https://qa.onlyone-portal.com"))

	request := httptest.NewRequest(http.MethodOptions, "/api/anything", nil)
	request.Header.Set("Origin", origin)
	request.Header.Set("Access-Control-Request-Method", http.MethodGet)
	request.Header.Set("Access-Control-Request-Headers", headers)
	response := httptest.NewRecorder()
	engine.ServeHTTP(response, request)

	allowed := strings.Split(strings.ToLower(response.Header().Get("Access-Control-Allow-Headers")), ",")
	return response.Code, allowed
}

func TestCors_ATracedCallIsAllowed(t *testing.T) {
	status, allowed := askedByABrowser("https://qa.onlyone-portal.com", "authorization,content-type,traceparent")

	assert.Equal(t, http.StatusNoContent, status)
	assert.Subset(t, allowed, []string{"authorization", "content-type", "traceparent"})
}

func TestCors_AnotherOriginIsRefused(t *testing.T) {
	status, allowed := askedByABrowser("https://evil.example.com", "traceparent")

	assert.Equal(t, http.StatusForbidden, status)
	assert.NotContains(t, allowed, "traceparent")
}
