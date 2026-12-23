package routes

import (
	"context"
	"net/http"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/pkg/sysutil"
	"github.com/Wei-Shaw/sub2api/internal/server/drain"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

type publicStatusProvider interface {
	GetPublicConcurrency(context.Context) (*service.PublicConcurrencyStatus, error)
	GetPublicHomepageStatus(context.Context) (*service.PublicHomepageStatus, error)
}

// RegisterCommonRoutes 注册通用路由（健康检查、状态等）
func RegisterCommonRoutes(r *gin.Engine, providers ...publicStatusProvider) {
	var statusProvider publicStatusProvider
	if len(providers) > 0 {
		statusProvider = providers[0]
	}
	// 健康检查（同时支持 GET 与 HEAD，兼容负载均衡器与 curl -I 探针）
	healthHandler := func(c *gin.Context) {
		c.Header(sysutil.BootIDHeader, sysutil.BootID())
		if drain.Draining() {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "draining"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	}
	r.GET("/health", healthHandler)
	r.HEAD("/health", healthHandler)

	r.GET("/api/v1/status/concurrency", func(c *gin.Context) {
		if statusProvider == nil {
			response.ErrorFrom(c, infraerrors.ServiceUnavailable(
				"CONCURRENCY_STATUS_UNAVAILABLE",
				"realtime concurrency unavailable",
			))
			return
		}
		status, err := statusProvider.GetPublicConcurrency(c.Request.Context())
		if err != nil {
			response.ErrorFrom(c, err)
			return
		}
		c.JSON(http.StatusOK, status)
	})

	r.GET("/api/v1/status/homepage", func(c *gin.Context) {
		if statusProvider == nil {
			response.ErrorFrom(c, infraerrors.ServiceUnavailable(
				"HOMEPAGE_STATUS_UNAVAILABLE",
				"homepage status unavailable",
			))
			return
		}
		status, err := statusProvider.GetPublicHomepageStatus(c.Request.Context())
		if err != nil {
			response.ErrorFrom(c, err)
			return
		}
		c.JSON(http.StatusOK, status)
	})

	// Claude Code 遥测日志（忽略，直接返回200）
	r.POST("/api/event_logging/batch", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	// Setup status endpoint (always returns needs_setup: false in normal mode)
	// This is used by the frontend to detect when the service has restarted after setup
	r.GET("/setup/status", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"data": gin.H{
				"needs_setup": false,
				"step":        "completed",
			},
		})
	})
}
