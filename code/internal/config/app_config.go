package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"sync"

	"fc_api_go/internal/core"

	"github.com/joho/godotenv"
)

var bootstrapOnce sync.Once

func BootstrapRuntime() {
	bootstrapOnce.Do(func() {
		envName := os.Getenv("ENV")
		if envName == "" {
			envName = os.Getenv("APP_ENV")
		}
		if envName == "" {
			envName = "dev"
		}

		envFile := filepath.Join(core.BaseDir(), fmt.Sprintf(".env.%s", envName))
		if _, err := os.Stat(envFile); err == nil {
			_ = godotenv.Load(envFile)
			fmt.Printf("[ENV] 已加载环境配置: %s\n", envFile)
			return
		}

		if envName != "test" {
			fmt.Printf("[ENV] 警告: 环境配置文件不存在: %s\n", envFile)
		}
	})
}

func IsFCEnvironment() bool {
	return os.Getenv("FC_FUNCTION_NAME") != ""
}

func GetListenPort() int {
	rawPort := os.Getenv("FC_CUSTOM_LISTEN_PORT")
	if rawPort == "" {
		rawPort = os.Getenv("PORT")
	}
	if rawPort == "" {
		rawPort = "9000"
	}

	port, err := strconv.Atoi(rawPort)
	if err != nil || port <= 0 {
		return 9000
	}
	return port
}
