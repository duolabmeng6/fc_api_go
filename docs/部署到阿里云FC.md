# 部署到阿里云 FC

项目按阿里云函数计算 FC 自定义运行时设计，部署配置集中在 `code/deploy/fc/`。

## 前置条件

在 `code/` 目录执行：

```bash
make doctor
```

`doctor` 会检查：

- Go 是否可用。
- Serverless Devs CLI `s` 是否可用。
- `deploy/fc/s.yaml` 是否存在。
- `deploy/fc/bootstrap` 是否可执行。
- 部署变量文件是否存在。
- `dist/fc/` 构建产物是否存在。

## 部署配置文件

```text
code/deploy/fc/
├── s.yaml
├── bootstrap
├── .env.serverless.example
├── .env.serverless.dev
└── .env.serverless.prod
```

真实 `.env.serverless*` 已被 `.gitignore` 忽略，只提交 example。

## 构建部署包

```bash
cd code
make build-fc
```

产物：

```text
dist/fc/
├── bootstrap
├── server
├── .env.prod 或 .env.dev
└── README.deploy.txt
```

FC 上传的是 `dist/fc/` 内部内容。部署后代码目录直接包含：

```text
/code/bootstrap
/code/server
```

`s.yaml` 已显式设置启动命令：

```yaml
customRuntimeConfig:
  command:
    - /code/bootstrap
  port: 9000
```

## 部署命令

开发环境：

```bash
make deploy-dev
```

生产环境：

```bash
make deploy-prod
```

部署前建议：

```bash
make test
make doctor DEPLOY_ENV=prod
make build-fc DEPLOY_ENV=prod
```

## 函数命名

函数名格式：

```text
${FUNCTION_PREFIX}-${DEPLOY_ENV}
```

默认：

```text
fc-api-go-dev
fc-api-go-prod
```

## 常用部署变量

| 变量 | 默认值 | 说明 |
| --- | --- | --- |
| `DEPLOY_REGION` | `cn-hongkong` | 部署地域 |
| `FUNCTION_PREFIX` | `fc-api-go` | 函数名前缀 |
| `FC_RUNTIME` | `custom.debian11` | 自定义运行时 |
| `S_ACCESS` | `default` | Serverless Devs access |
| `FC_GOARCH` | `amd64` | 构建架构 |

示例：

```bash
DEPLOY_REGION=cn-beijing FC_RUNTIME=custom.debian12 FUNCTION_PREFIX=my-api make deploy-prod
S_ACCESS=my-access make deploy-prod
SERVERLESS_ENV_FILE=deploy/fc/.env.serverless.local make deploy-dev
```

当前默认 region 是香港。按历史兼容考虑，默认 runtime 使用 `custom.debian11`。如果目标 region 支持 `custom.debian12`，可以通过 `FC_RUNTIME=custom.debian12` 覆盖。

## 生命周期接口

FC 相关生命周期接口：

| 接口 | 方法 | 说明 |
| --- | --- | --- |
| `/initialize` | `POST` | 实例初始化 |
| `/pre-stop` | `GET` | 实例销毁前回调 |

代码位置：

```text
code/internal/controllers/system_controller.go
```

## 运行时环境

`s.yaml` 会注入：

```yaml
environmentVariables:
  ENV: ${vars.deployEnv}
  PORT: "9000"
```

应用启动时会加载：

```text
.env.dev
.env.prod
```

取决于 `DEPLOY_ENV`。

## 自定义域名

建议在阿里云控制台人工维护自定义域名，避免自动部署覆盖同域名下其他服务的路由表。

示例：

```text
fc-dev.rongyiapi.com  -> cn-hongkong / fc-api-go-dev  / /*
fc-pred.rongyiapi.com -> cn-hongkong / fc-api-go-prod / /*
```

如果一个域名下挂多个服务，在同一个自定义域名里维护完整路由表：

```text
/user/*
/order/*
/*
```

阿里云路由匹配规则通常是精确匹配优先，通配符按最长前缀优先。

## 删除函数

```bash
make remove-dev
make remove-prod
```

`remove` 会由 Serverless Devs 二次确认，避免误删。

## 部署排障

| 现象 | 常见原因 | 处理 |
| --- | --- | --- |
| `make doctor` 提示缺少 `s` | 没安装 Serverless Devs | 安装并配置 `s` |
| FC 启动失败 | `bootstrap` 不可执行或路径不对 | 检查 `dist/fc/bootstrap` 权限 |
| 接口超时 | 函数 timeout 太低或业务阻塞 | 调整 `s.yaml` 的 `timeout` |
| 访问 404 | 自定义域名路由没指到函数 | 检查域名路由表 |
| 环境变量不生效 | `DEPLOY_ENV` 和 `.env.*` 不一致 | 检查构建命令和产物 |

## 推荐上线流程

```bash
cd code
make test
make doctor DEPLOY_ENV=prod
make build-fc DEPLOY_ENV=prod
make deploy-prod
```

部署后用真实域名或 FC 测试地址验证：

```bash
curl 'https://你的域名/hello?name=张三&age=25'
curl -X POST 'https://你的域名/get_env'
```
