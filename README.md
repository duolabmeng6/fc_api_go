# FC Go Gin API Scaffold

面向阿里云函数计算 FC 自定义运行时的 Go + Gin API 脚手架。项目入口代码放在 `code/`，默认监听 `0.0.0.0:9000`，内置统一响应、请求日志、参数读取、文件上传和 FC 生命周期接口。

## 快速开始

```bash
cd code
go mod tidy
make dev
```

常用检查：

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

## 目录结构

```text
.
├── README.md
├── docs/
│   └── README.md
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

- [文档目录](docs/README.md)
- [快速命令](docs/commands.md)
- [项目类库](docs/libraries.md)
- [路由与控制器](docs/router-controller.md)
- [配置与环境](docs/configuration.md)
- [部署说明](docs/deployment.md)

## 默认接口

- `GET|POST|PUT|DELETE /`
- `GET|POST|PUT|DELETE /hello`
- `POST /upload`
- `POST /get_env`
- `POST /initialize`
- `GET /pre-stop`

## 说明

运行端口读取顺序为 `FC_CUSTOM_LISTEN_PORT`、`PORT`、`9000`。环境文件按 `ENV`、`APP_ENV`、`dev` 的顺序选择并加载 `code/.env.${env}`。
