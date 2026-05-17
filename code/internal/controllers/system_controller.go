package controllers

import (
	"net/http"

	"fc_api_go/internal/core"

	"github.com/gin-gonic/gin"
)

func RegisterSystemController(engine *gin.Engine) {
	engine.POST("/initialize", func(c *gin.Context) {
		logger := core.GetLogger("health")
		logger.Info("Instance initialized", nil)
		logger.Info("Initialization completed", nil)
		c.Status(http.StatusOK)
	})

	engine.GET("/pre-stop", func(c *gin.Context) {
		logger := core.GetLogger("health")
		logger.Info("Instance is being destroyed", nil)
		logger.Info("No explicit resource cleanup required", nil)
		c.Status(http.StatusOK)
	})
}
