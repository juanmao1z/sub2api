//go:build unit || embed

package web

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestApplyStaticAssetCacheHeadersCanvasNoCache(t *testing.T) {
	for _, target := range []string{
		"canvas",
		"canvas/index.html",
		"canvas/canvas.js",
		"canvas/canvas-core.mjs",
		"canvas/canvas.css",
		"/canvas/canvas.js",
	} {
		header := make(http.Header)
		applyStaticAssetCacheHeaders(header, target)
		assert.Equal(t, canvasNoCacheControl, header.Get("Cache-Control"), "path=%s", target)
		assert.Equal(t, canvasCDNCacheControl, header.Get("CDN-Cache-Control"), "path=%s", target)
	}

	assetHeader := make(http.Header)
	applyStaticAssetCacheHeaders(assetHeader, "assets/index-AbCd1234.js")
	assert.Equal(t, staticAssetsCacheControl, assetHeader.Get("Cache-Control"))
	assert.Empty(t, assetHeader.Get("CDN-Cache-Control"))
}
