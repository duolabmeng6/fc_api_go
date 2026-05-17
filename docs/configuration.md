# 配置与环境

## 环境文件

启动时会按以下顺序确定环境名：

1. `ENV`
2. `APP_ENV`
3. `dev`

然后加载 `code/.env.${env}`。例如：

```bash
cd code
ENV=prod make dev
```

建议提交 `.env.example`，不要提交真实环境配置。

## 端口

监听端口读取顺序：

1. `FC_CUSTOM_LISTEN_PORT`
2. `PORT`
3. `9000`

本地临时指定：

```bash
cd code
PORT=8080 make dev
```

## 上传配置

```dotenv
FILE_UPLOAD_PATTERN=storage/[md5].[ext]
FILE_ALLOWED_EXTENSIONS=jpg,jpeg,png,gif,webp
FILE_MAX_SIZE=10485760
LOG_BODY_MAX_BYTES=65536
```

上传文件名模板支持：

- `[time]`：北京时间时间戳。
- `[md5]`：文件内容 MD5。
- `[ext]`：安全处理后的扩展名。
- `[name]`：安全处理后的原文件名。
- `[index]`：多文件上传序号。

示例：

```dotenv
FILE_UPLOAD_PATTERN=storage/uploads/[time]_[index]_[md5].[ext]
```

无论配置相对路径、绝对路径还是带 `../` 的路径，最终都会收敛到 `${FC_FUNC_CODE_PATH || cwd}/storage` 下。

## 日志

本地日志写入 `code/logs/`。FC 环境下会优先输出到平台日志，便于在阿里云控制台查询。

中间件会记录：

- 请求方法和路径。
- query、body、form、文件摘要。
- 响应状态和响应体摘要。
- `request_id`。
- FC headers 中的 request id、函数名、region 等上下文。
