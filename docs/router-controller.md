# 路由与控制器

项目使用 Gin。控制器位于 `code/internal/controllers/`，路由注册统一在 `code/internal/app/app.go` 调用。

## 新增控制器

创建文件，例如 `code/internal/controllers/user_controller.go`：

```go
package controllers

import (
	"strings"

	"fc_api_go/internal/core"

	"github.com/gin-gonic/gin"
)

func RegisterUserController(engine *gin.Engine) {
	engine.GET("/user/profile", handleUserProfile)
	engine.POST("/user/create", handleUserCreate)
}

func handleUserProfile(c *gin.Context) {
	core.JSON(c, gin.H{
		"user": "demo",
	}, core.JSONOptions{})
}

func handleUserCreate(c *gin.Context) {
	params := core.GetParamAll(c)
	if name, ok := params["name"].(string); ok {
		params["name"] = strings.TrimSpace(name)
	}

	result := core.Check(params, map[string][]core.Rule{
		"name": {
			core.Required("请输入姓名"),
			core.Length(2, 20, "姓名长度必须在 2-20 个字符之间"),
		},
	})
	if !result.OK {
		_ = c.Error(core.NewValidationError(result.Errors))
		c.Abort()
		return
	}

	core.JSON(c, gin.H{
		"name": params["name"],
	}, core.JSONOptions{})
}
```

然后在 `code/internal/app/app.go` 注册：

```go
controllers.RegisterUserController(engine)
```

注册顺序建议：

1. 系统接口。
2. 业务控制器。
3. 文件上传等工具接口。
4. `RegisterFallbackController` 放最后，作为 404 兜底。

## 路由写法

单方法：

```go
engine.GET("/path", handler)
engine.POST("/path", handler)
engine.PUT("/path", handler)
engine.DELETE("/path", handler)
```

多方法复用：

```go
for _, method := range []string{"GET", "POST", "PUT", "DELETE"} {
	engine.Handle(method, "/hello", handleHello)
}
```

## 参数读取

推荐使用 `core.GetParamAll(c)`，它会合并以下来源：

- JSON body
- path params
- query string
- form body
- cookies
- headers
- multipart files

同名字段按先读到的来源优先保留。

读取单个参数：

```go
name := core.GetParam(c, "name", "")
```

读取上传文件：

```go
file, ok := core.GetFile(c, "file")
files := core.GetFiles(c, "files")
```

## 统一响应

成功响应：

```go
core.JSON(c, gin.H{
	"hello": "world",
}, core.JSONOptions{})
```

自定义业务码、HTTP 状态码和消息：

```go
core.JSON(c, gin.H{}, core.JSONOptions{
	Code:   404,
	Status: 404,
	Msg:    "接口不存在",
})
```

响应结构：

```json
{
  "code": 200,
  "data": {},
  "msg": "success",
  "request_id": "...",
  "duration_ms": 1.23
}
```

FC 环境下会附带 `fc_request_id`。

## 参数校验

```go
minAge := 0.0
maxAge := 150.0

result := core.Check(params, map[string][]core.Rule{
	"name": {
		core.Required("请输入姓名"),
		core.Length(2, 20, "姓名长度必须在 2-20 个字符之间"),
	},
	"age": {
		core.Optional(),
		core.IntType("年龄必须是整数"),
		core.Range(&minAge, &maxAge, "年龄必须在 0-150 之间"),
	},
})
if !result.OK {
	_ = c.Error(core.NewValidationError(result.Errors))
	c.Abort()
	return
}
```

常用规则：

- `core.Required(message)`
- `core.Optional()`
- `core.Length(min, max, message)`
- `core.IntType(message)`
- `core.StrType(message)`
- `core.Range(min, max, message)`
- `core.InList(values, message)`
- `core.File(options)`
- `core.Files(options)`

## 错误处理

控制器中不要直接拼错误 JSON，统一交给中间件输出：

```go
_ = c.Error(core.NewValidationMessage("name", "请输入姓名"))
c.Abort()
return
```

服务错误：

```go
_ = c.Error(core.NewServiceError("保存失败"))
c.Abort()
return
```

未处理 panic 会被中间件捕获并记录到错误日志。

## 文件上传

当前上传接口在 `file_controller.go`，支持字段：

- `file`：单文件。
- `files`：多文件。

保存逻辑由 `services.NewFileService(uploadConfig).SaveUploads(files)` 处理。上传路径会限制在 `storage/` 目录内，避免绝对路径和 `../` 逃逸。
