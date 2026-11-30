//go:build unit

package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestSecurityHeadersCanvasAllowsSameOriginFrameAndBlobMedia(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(SecurityHeaders(config.CSPConfig{Enabled: true, Policy: config.DefaultCSPPolicy}, nil))
	r.GET("/canvas/", func(c *gin.Context) { c.String(http.StatusOK, "ok") })
	r.GET("/dashboard", func(c *gin.Context) { c.String(http.StatusOK, "ok") })

	canvasW := httptest.NewRecorder()
	r.ServeHTTP(canvasW, httptest.NewRequest(http.MethodGet, "/canvas/", nil))
	require.Equal(t, http.StatusOK, canvasW.Code)
	require.Equal(t, "SAMEORIGIN", canvasW.Header().Get("X-Frame-Options"))
	canvasCSP := canvasW.Header().Get("Content-Security-Policy")
	require.Contains(t, canvasCSP, "frame-ancestors 'self'")
	require.Contains(t, canvasCSP, "media-src 'self' blob: data: https:")
	require.Contains(t, canvasCSP, "'unsafe-eval'")
	require.Contains(t, canvasCSP, "connect-src")
	require.Contains(t, canvasCSP, "blob:")
	require.Contains(t, canvasCSP, "data:")

	dashW := httptest.NewRecorder()
	r.ServeHTTP(dashW, httptest.NewRequest(http.MethodGet, "/dashboard", nil))
	require.Equal(t, http.StatusOK, dashW.Code)
	require.Equal(t, "DENY", dashW.Header().Get("X-Frame-Options"))
	dashCSP := dashW.Header().Get("Content-Security-Policy")
	require.Contains(t, dashCSP, "frame-ancestors 'none'")
	require.NotContains(t, dashCSP, "media-src")
	require.NotContains(t, dashCSP, "'unsafe-eval'")
}
