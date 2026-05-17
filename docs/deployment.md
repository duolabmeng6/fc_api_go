# 部署说明

## 阿里云 FC

部署配置位于 `code/deploy/fc/`：

- `s.yaml`：Serverless Devs 部署模板。
- `bootstrap`：FC 自定义运行时启动脚本。
- `.env.serverless.example`：部署变量示例。

构建 FC 产物：

```bash
cd code
make build-fc
```

产物目录：

```text
code/dist/fc/
├── bootstrap
├── server
├── .env.prod 或 .env.dev
└── README.deploy.txt
```

部署：

```bash
make doctor
make deploy-dev
make deploy-prod
```

函数名格式为：

```text
fc-api-go-${DEPLOY_ENV}
```

默认 region 为 `cn-hongkong`，默认 runtime 为 `custom.debian11`。当前默认保持 `FC_GOARCH=amd64`。

常用参数：

```bash
DEPLOY_REGION=cn-beijing FC_RUNTIME=custom.debian12 FUNCTION_PREFIX=my-api make deploy-prod
S_ACCESS=my-access make deploy-prod
SERVERLESS_ENV_FILE=deploy/fc/.env.serverless.local make deploy-dev
```

删除：

```bash
make remove-dev
make remove-prod
```

`remove` 会由 Serverless Devs 二次确认。

## 自定义域名

建议在阿里云控制台人工维护自定义域名，避免自动部署覆盖同域名下其他服务的路由表。

示例：

```text
fc-dev.rongyiapi.com  -> cn-hongkong / fc-api-go-dev  / /*
fc-pred.rongyiapi.com -> cn-hongkong / fc-api-go-prod / /*
```

如果一个域名下挂多个服务，在同一个自定义域名中维护完整路由表，例如 `/user/*`、`/order/*`、`/*`。阿里云路由匹配规则是精确匹配优先，通配符按最长前缀优先。

## Docker

构建 Docker 部署目录：

```bash
cd code
make build-docker DEPLOY_ENV=prod
```

把 `code/deploy/docker/` 放到服务器后执行：

```bash
cd deploy/docker
docker compose up -d
```

默认映射 `9000:9000`。修改宿主机端口：

```bash
HOST_PORT=8080 docker compose up -d
```

容器日志和上传文件会落在：

```text
deploy/docker/logs/
deploy/docker/storage/
```
