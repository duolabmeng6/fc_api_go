# 快速命令

所有 Go 项目命令默认在 `code/` 目录执行。

```bash
cd code
```

## 本地开发

```bash
go mod tidy
make dev
```

等价命令：

```bash
go run ./cmd/server
make run
```

默认监听 `0.0.0.0:9000`，本地访问 `http://127.0.0.1:9000`。

## 测试

```bash
make test
```

等价命令：

```bash
go test ./...
```

## 构建

```bash
make build
./dist/server
```

跨平台构建：

```bash
make build-linux
make build-win
```

## 阿里云 FC

```bash
make doctor
make build-fc
make deploy-dev
make deploy-prod
```

删除函数：

```bash
make remove-dev
make remove-prod
```

常用覆盖参数：

```bash
make doctor DEPLOY_ENV=dev
DEPLOY_REGION=cn-beijing FC_RUNTIME=custom.debian12 FUNCTION_PREFIX=my-api make deploy-prod
S_ACCESS=my-access make deploy-prod
SERVERLESS_ENV_FILE=deploy/fc/.env.serverless.local make deploy-dev
```

## Docker

```bash
make build-docker DEPLOY_ENV=prod
cd deploy/docker
docker compose up -d
```

修改宿主机端口：

```bash
HOST_PORT=8080 docker compose up -d
```

## 清理

```bash
make clean
make clear
```

会清理 `dist/`、`deploy/docker/code/`、`logs/`、`deploy/docker/logs/`，不会清理上传文件 `storage/`。

## 接口调试

```bash
curl 'http://127.0.0.1:9000/'
curl 'http://127.0.0.1:9000/hello?name=张三&age=25'
curl -X POST 'http://127.0.0.1:9000/get_env'
curl -X POST 'http://127.0.0.1:9000/upload' -F 'file=@demo.png'
curl 'http://127.0.0.1:9000/api/not-found?name=张三'
```
