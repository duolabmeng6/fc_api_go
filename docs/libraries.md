# 项目类库

## 外部依赖

主要依赖定义在 `code/go.mod`：

- `github.com/gin-gonic/gin`：HTTP 路由、中间件、请求上下文。
- `github.com/google/uuid`：生成请求 ID。
- `github.com/joho/godotenv`：按环境加载 `.env.${env}`。
- `go.uber.org/zap`：结构化日志。

## 内部基础模块

`code/internal/core/` 提供项目内通用能力：

- `resp.go`：`core.JSON` 统一响应格式。
- `req.go`：`core.GetParamAll`、`core.GetParam`、`core.GetFile`、`core.GetFiles` 等请求参数和文件处理。
- `validator.go`：`core.Check`、`core.Required`、`core.Optional`、`core.Length`、`core.IntType`、`core.Range`、`core.File`、`core.Files`。
- `middleware.go`：请求生命周期中间件，负责 request id、FC header、请求日志、响应日志、异常兜底。
- `logger.go`：日志初始化和分类 logger。
- `errors.go`：统一业务错误和参数校验错误。
- `runtime.go`：运行时路径、时间、FC 环境变量读取。
- `sanitizer.go`：日志和输出内容清理。

## 配置模块

`code/internal/config/` 提供运行时配置：

- `BootstrapRuntime()`：根据 `ENV`、`APP_ENV` 或默认 `dev` 加载环境文件。
- `GetListenPort()`：按 `FC_CUSTOM_LISTEN_PORT`、`PORT`、`9000` 顺序读取端口。
- `GetFileUploadConfig()`：读取文件上传目录模板、允许扩展名和大小限制。
- `GetRequestBodyLimit()`：请求体大小上限，默认为上传大小加 1MB。

## 服务层

`code/internal/services/` 放业务服务。当前已有 `FileService`，负责上传文件保存、日志记录和错误转换。

新增业务建议：

1. 控制器只处理 HTTP 参数、校验和响应。
2. 业务逻辑放到 `internal/services/`。
3. 通用能力沉淀到 `internal/core/`，但不要把业务规则放进 core。
