package app

import (
	"fc_api_go/internal/config"
	"fc_api_go/internal/controllers"
	"fc_api_go/internal/core"

	"github.com/gin-gonic/gin"
)

func New() *gin.Engine {
	config.BootstrapRuntime()

	gin.SetMode(gin.ReleaseMode)
	if err := core.SetupLogger(core.BaseDir(), config.IsFCEnvironment()); err != nil {
		panic(err)
	}

	engine := gin.New()
	engine.Use(core.RequestLifecycleMiddleware(config.GetRequestBodyLimit()))

	controllers.RegisterSystemController(engine)
	controllers.RegisterDemoController(engine)
	controllers.RegisterFileController(engine)
	controllers.RegisterRuntimeController(engine)
	controllers.RegisterFallbackController(engine)

	return engine
}
