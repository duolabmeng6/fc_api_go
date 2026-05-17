# 文档目录

这里放项目教程、开发规范和部署说明。根目录 `README.md` 只保留项目简介和快速入口，详细使用方式统一维护在本目录。

## 快速导航

- [快速命令](commands.md)：本地运行、测试、构建、部署、清理等常用命令。
- [项目类库](libraries.md)：项目已使用的 Go 类库和内部基础模块。
- [路由与控制器](router-controller.md)：如何新增接口、读取参数、统一响应、参数校验。
- [配置与环境](configuration.md)：端口、环境文件、上传配置、日志目录。
- [部署说明](deployment.md)：阿里云 FC 和 Docker 部署流程。

## 推荐阅读顺序

1. 先看 [快速命令](commands.md)，确认本地能跑通。
2. 再看 [路由与控制器](router-controller.md)，了解新增接口的写法。
3. 需要调整上传、端口、环境变量时看 [配置与环境](configuration.md)。
4. 准备上线时看 [部署说明](deployment.md)。

## 代码入口

- 应用装配：`code/internal/app/app.go`
- 控制器：`code/internal/controllers/`
- 基础能力：`code/internal/core/`
- 服务层：`code/internal/services/`
- 启动入口：`code/cmd/server/main.go`
