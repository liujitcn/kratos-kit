# __PROJECT_NAME__ 后端

这是 `kratos-admin` 生成的后端模板，Go module 为 `__MODULE_PATH__`。后端服务入口、业务代码、Proto 和生成文件属于同一 module。

## 结构

```text
api/proto
internal/{biz,data,service,server,task,module}
configs
migration/assets/v0.0.1/mysql
scripts
Makefile
```

每个业务模块都可以拥有自己的 Proto、模型、Service、Server、Task、国际化、OpenAPI 和迁移资源。`internal/module` 负责汇总各层 ProviderSet。

## 配置和启动

```bash
make init
make run-only
```

配置文件位于 `configs`。运行前准备数据库和缓存。默认本地密钥保存在 `data/root.key`，`make run-only` 会创建所需目录。生产环境请通过环境变量或 Secret Manager 注入敏感凭据。

`internal/cmd/server/main.go` 注册 MySQL 和 PostgreSQL 驱动，默认使用 MySQL。需要服务注册时，在 `configs/registry.yaml` 中将 `registry.type` 设为 `consul` 并配置连接地址。启动失败时，入口会记录错误和堆栈。默认 Zap 日志文件为 `logs/info.log`。

## 开发命令

```bash
make gen
make test
make build
```

标准单表 CRUD 使用管理端代码生成器维护模型、数据层依赖、接口、页面和服务注册，并执行 Go、OpenAPI、脱敏、TypeScript 和 Wire 生成命令。手写扩展仍通过 `internal/data.Models()` 注册模型。Biz 组织和数据库迁移遵循本目录的 [AGENTS.md](AGENTS.md)，初始目录 `migration/assets/v0.0.1/mysql` 只保留说明文件。
