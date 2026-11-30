//go:build embed

package web

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCanvasSPAFallbackAndMissingAsset404(t *testing.T) {
	server, err := NewFrontendServer(nil)
	require.NoError(t, err)

	router := gin.New()
	router.Use(server.Middleware())

	routeW := httptest.NewRecorder()
	router.ServeHTTP(routeW, httptest.NewRequest(http.MethodGet, "/canvas/create", nil))
	assert.Equal(t, http.StatusOK, routeW.Code)
	assert.Contains(t, routeW.Header().Get("Content-Type"), "text/html")
	assert.Equal(t, canvasNoCacheControl, routeW.Header().Get("Cache-Control"))
	assert.Equal(t, canvasCDNCacheControl, routeW.Header().Get("CDN-Cache-Control"))
	assert.Contains(t, routeW.Body.String(), "/canvas/config.js")

	missingW := httptest.NewRecorder()
	router.ServeHTTP(missingW, httptest.NewRequest(http.MethodGet, "/canvas/assets/missing-12345678.js", nil))
	assert.Equal(t, http.StatusNotFound, missingW.Code)
}
