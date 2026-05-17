# FC Go Gin API Scaffold

面向阿里云函数计算 FC 自定义运行时的 Go + Gin API 脚手架。项目主体在 `code/`，默认监听 `0.0.0.0:9000`，内置 Gin 路由、统一响应、请求生命周期日志、参数聚合、文件上传、参数校验、FC 生命周期接口、Makefile 构建部署和 Docker 部署目录。

这个仓库的目标不是只跑一个 demo，而是提供一个可以继续扩展业务接口的后端骨架：控制器负责 HTTP，服务层负责业务，`internal/core` 负责跨业务通用能力。

## 快速开始

```bash
cd code
go mod tidy
make dev
```

常用检查和构建：

```bash
cd code
make test
make build
```

访问示例：

```bash
curl 'http://127.0.0.1:9000/hello?name=张三&age=25'
curl -X POST 'http://127.0.0.1:9000/get_env'
curl -X POST 'http://127.0.0.1:9000/upload' -F 'file=@demo.png'
```

## 能力概览

- `Gin` HTTP 服务，入口清晰，便于继续扩展业务控制器。
- 统一 JSON 响应，自动附带 `request_id`、`fc_request_id`、`duration_ms`。
- 请求参数聚合，支持 JSON、query、form、cookie、header、multipart file。
- 请求生命周期中间件，统一记录请求、响应、异常和 FC 上下文。
- 参数校验规则内置，控制器里可以用声明式写法处理必填、长度、数字范围、文件类型。
- 上传文件强制落在 `storage/` 下，规避绝对路径和 `../` 逃逸。
- Makefile 覆盖本地运行、测试、构建、FC 部署、Docker 构建和清理。
- 文档使用中文文件名，按开发任务组织，方便边开发边查。

## 目录结构

```text
.
├── README.md
├── docs/
│   ├── readme.md
│   ├── 接口清单.md
│   ├── 快速开始与命令.md
│   ├── 项目架构.md
│   ├── 路由与控制器.md
│   └── ...
└── code/
    ├── cmd/server/          # 程序入口
    ├── internal/app/        # Gin 应用装配
    ├── internal/controllers/# 路由与控制器
    ├── internal/core/       # 响应、参数、日志、校验等基础库
    ├── internal/services/   # 业务服务
    ├── deploy/              # FC 与 Docker 部署配置
    └── tests/               # 接口测试
```

## 文档

- [文档目录](docs/readme.md)
- [接口清单](docs/接口清单.md)
- [快速开始与命令](docs/快速开始与命令.md)
- [项目架构](docs/项目架构.md)
- [路由与控制器](docs/路由与控制器.md)
- [请求响应与校验](docs/请求响应与校验.md)
- [文件上传](docs/文件上传.md)
- [配置与环境变量](docs/配置与环境变量.md)
- [日志错误与排障](docs/日志错误与排障.md)
- [部署到阿里云FC](docs/部署到阿里云FC.md)
- [容器部署](docs/容器部署.md)
- [测试与质量](docs/测试与质量.md)
- [新增业务模块实战](docs/新增业务模块实战.md)
- [安全与生产建议](docs/安全与生产建议.md)
- [二次开发规范](docs/二次开发规范.md)

## 默认接口

- `GET|POST|PUT|DELETE /`
- `GET|POST|PUT|DELETE /hello`
- `POST /upload`
- `POST /get_env`
- `POST /initialize`
- `GET /pre-stop`

## 说明

运行端口读取顺序为 `FC_CUSTOM_LISTEN_PORT`、`PORT`、`9000`。环境文件按 `ENV`、`APP_ENV`、`dev` 的顺序选择并加载 `code/.env.${env}`。
