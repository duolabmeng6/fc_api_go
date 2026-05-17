package controllers

import (
	"fc_api_go/internal/core"

	"github.com/gin-gonic/gin"
)

func RegisterRuntimeController(engine *gin.Engine) {
	engine.POST("/get_env", func(c *gin.Context) {
		logger := core.GetLogger("api")
		logger.Info("当前时间: "+core.Now(), nil)
		logger.Info("开始执行 get_env", nil)

		variables := core.GetFCEnv()
		logger.Info("获取到环境变量", map[string]any{
			"count": len(variables),
		})

		environment := "local"
		if variables["FC_FUNCTION_NAME"] != "" {
			environment = "fc"
		}

		core.JSON(c, gin.H{
			"environment": environment,
			"count":       len(variables),
			"variables":   variables,
			"timestamp":   core.Now(),
		}, core.JSONOptions{})
	})
}
