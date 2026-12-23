//go:build embed || unit

package web

import (
	"net/http"
	"path"
	"strings"
)

// Vite emits content-hashed filenames under assets/, so the backend can apply
// immutable caching without relying on a reverse proxy to classify paths.
const (
	staticAssetsCacheControl = "public, max-age=31536000, immutable"
	canvasNoCacheControl     = "no-cache, must-revalidate"
	canvasCDNCacheControl    = "no-store"
)

// missingAssetCacheControl prevents browsers and CDNs from caching a 404 for a
// missing file under assets/ during a blue-green or process-level version switch.
const missingAssetCacheControl = "no-store"

// isEmbeddedAssetPath covers both standard bundles and versioned console assets.
func isEmbeddedAssetPath(cleanPath string) bool {
	cleanPath = strings.TrimPrefix(cleanPath, "/")
	return strings.HasPrefix(cleanPath, "assets/") || strings.HasPrefix(cleanPath, "integration/")
}

// isFingerprintedEmbeddedAssetPath reports whether a cleaned URL path refers to
// a Vite asset whose filename contains the default eight-character build hash.
func isFingerprintedEmbeddedAssetPath(cleanPath string) bool {
	cleanPath = strings.TrimPrefix(cleanPath, "/")
	if !strings.HasPrefix(cleanPath, "assets/") {
		assetsIndex := strings.LastIndex(cleanPath, "/assets/")
		if assetsIndex < 0 {
			return false
		}
		cleanPath = cleanPath[assetsIndex+1:]
	}

	filename := path.Base(cleanPath)
	extension := path.Ext(filename)
	stem := strings.TrimSuffix(filename, extension)
	const fingerprintLength = 8
	delimiterIndex := len(stem) - fingerprintLength - 1
	if extension == "" || delimiterIndex < 1 || stem[delimiterIndex] != '-' {
		return false
	}

	// Vite hashes use URL-safe characters and are stable for immutable caching.
	fingerprint := stem[delimiterIndex+1:]
	for _, char := range fingerprint {
		if (char >= 'a' && char <= 'z') ||
			(char >= 'A' && char <= 'Z') ||
			(char >= '0' && char <= '9') ||
			char == '_' || char == '-' {
			continue
		}
		return false
	}
	return true
}

// applyStaticAssetCacheHeaders sets Cache-Control for long-cacheable static paths
// and disables browser/CDN caching for unhashed embedded /canvas/ resources.
// index.html / SPA routes must keep no-cache and are not handled here.
func applyStaticAssetCacheHeaders(header http.Header, cleanPath string) {
	if header == nil {
		return
	}
	normalized := strings.TrimPrefix(cleanPath, "/")
	if isFingerprintedEmbeddedAssetPath(normalized) {
		header.Set("Cache-Control", staticAssetsCacheControl)
		return
	}
	if normalized == "canvas" || strings.HasPrefix(normalized, "canvas/") {
		header.Set("Cache-Control", canvasNoCacheControl)
		header.Set("CDN-Cache-Control", canvasCDNCacheControl)
	}
}
