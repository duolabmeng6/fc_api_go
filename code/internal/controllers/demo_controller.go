package controllers

import (
	"strings"

	"fc_api_go/internal/core"

	"github.com/gin-gonic/gin"
)

var commonMethods = []string{"GET", "POST", "PUT", "DELETE"}

func RegisterDemoController(engine *gin.Engine) {
	for _, method := range commonMethods {
		engine.Handle(method, "/", handleRoot)
		engine.Handle(method, "/hello", handleHello)
	}
}

func RegisterFallbackController(engine *gin.Engine) {
	engine.NoRoute(func(c *gin.Context) {
		core.JSON(c, gin.H{
			"path":      strings.TrimLeft(c.Request.URL.Path, "/"),
			"param":     core.GetParamAll(c),
			"client_ip": core.GetClientIP(c),
			"time":      core.Now(),
		}, core.JSONOptions{
			Code:   404,
			Status: 404,
			Msg:    "接口不存在",
		})
	})
}

func handleRoot(c *gin.Context) {
	core.JSON(c, gin.H{}, core.JSONOptions{Msg: "Welcome, this is Chen SuiLong Development"})
}

func handleHello(c *gin.Context) {
	minAge := 0.0
	maxAge := 150.0
	params := core.GetParamAll(c)
	if name, ok := params["name"].(string); ok {
		params["name"] = strings.TrimSpace(name)
	}

	result := core.Check(params, map[string][]core.Rule{
		"name": {
			core.Required("请输入姓名"),
			core.Length(2, 20, "姓名长度必须在 2-20 个字符之间"),
		},
		"age": {
			core.Optional(),
			core.IntType("年龄必须是整数"),
			core.Range(&minAge, &maxAge, "年龄必须在0-150之间"),
		},
	})
	if !result.OK {
		_ = c.Error(core.NewValidationError(result.Errors))
		c.Abort()
		return
	}

	age := params["age"]
	if age == nil {
		age = 0
	}
	core.JSON(c, gin.H{
		"hello": "world",
		"name":  params["name"],
		"age":   age,
	}, core.JSONOptions{})
}
