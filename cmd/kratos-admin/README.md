# kratos-admin

`kratos-admin` 可以创建项目，也可以向已有项目追加本地业务模块。它从内置模板创建一个包含后端、三端前端目录、配置、迁移、脚本和 Makefile 的新项目，并在生成阶段初始化前端和验证后端。

## 安装

```bash
go install github.com/liujitcn/kratos-kit/cmd/kratos-admin@latest
```

## 使用

```bash
kratos-admin create shop-admin
kratos-admin create github.com/example/shop-admin --module github.com/example/shop-admin/backend
kratos-admin create shop-admin --modules system,order
```

参数：

| 参数 | 说明 |
| --- | --- |
| `create <project>` | 必填。项目名或包含路径的项目标识；目标目录已存在时拒绝覆盖。 |
| `--module` | 覆盖生成后端的 Go module 路径，默认使用项目路径加 `/backend`。 |
| `--modules` | 本地业务模块清单，逗号分隔；可重复指定，默认是 `system`。 |
| `--frontend-module` | `--modules` 的兼容名称。 |

业务模块名必须以小写字母开头，只能包含小写字母、数字和连字符，不能重复，也不能使用 `core`。

管理端默认加载 RAG 知识库（`@liujitcn/kratos-admin-rag`）和 BI 分析（`@liujitcn/kratos-admin-bi`），后端服务由 Admin Backend 提供。`--modules` 中的 `rag`、`bi` 不会生成同名本地模块，也不会传给 uni-app 和 Taro。只指定这两个名称中的一个或两个时，本地业务模块仍为 `system`。

## 为已有项目追加模块

在 `create` 生成的项目根目录执行。已有 `system` 时，下面的命令会依次追加 `order`、`product` 和 `order-item`。

```bash
cd shop-admin
kratos-admin add module order
kratos-admin add module product,order-item
make -C frontend init CI=false
```

命令从 `backend/go.mod` 读取 Go module，从 `frontend/Makefile` 的 `BUSINESS_MODULES` 读取模块顺序。三端使用各自宿主 `package.json` 中 `@liujitcn/kratos-*-core` 声明的版本（如 `^0.1.29` 对应 `0.1.29`）调用配套 CLI。需要 Go、Node.js、pnpm 和 Git，首次使用时可能需要联网下载对应工具。

- 后端新增 Proto 目录、三端 Buf 配置、Biz、Service 和 Server 骨架，更新 ProviderSet 和协议模块清单，并重新生成内部 Wire 注入器。
- 前端新增管理端、uni-app、Taro 的本地包，更新宿主依赖、模块清单、构建配置和 Makefile。命令不安装依赖，追加完成后用上面的 `make` 命令同步工作区和锁文件。
- 不允许重复模块、`core`、`rag`、`bi`、`kratos-admin` 或转换后为 Go 关键字的包名。目标已存在或注册文件无法自动合并时停止，Wire 执行失败时还原注册文件，撤销新增模块并清理本次创建且仍为空的父目录。已修改的 README 保留原文。
- 合并后端 `init.go` 时，如果宿主已直接导入原有模块，命令会沿用该导入方式，保留自定义注册内容供合并检查。

## 生成结构

```text
shop-admin
├── .github/workflows/{ci,release}.yml
├── backend
│   ├── AGENTS.md
│   ├── Dockerfile
│   ├── .dockerignore
│   ├── api/proto/<module>/{admin,app,config}/v1
│   ├── internal/{biz,data,service,server,task,module}
│   ├── configs
│   ├── migration/assets/v0.0.1/mysql
│   ├── scripts
│   └── Makefile
├── docs/design-language.md
├── frontend
│   ├── AGENTS.md
│   ├── admin/AGENTS.md
│   ├── uni-app/AGENTS.md
│   └── taro-app/AGENTS.md
├── scripts
├── AGENTS.md
├── Makefile
└── README.md
```

模板会为每个业务模块展开 Proto、Biz、Service、Server、Task 和前端模块目录。空目录仅在本地创建，不保留占位文件。后端保持一个 Go module，服务入口、生成代码和业务代码共享同一 module。

各业务模块的管理端和应用端均包含 `Services` 注册骨架，由项目模块统一接入 HTTP、gRPC 和 MCP。管理端代码生成器可直接追加单表服务，内部 Wire 从 Core 宿主接收共享的 BaseCase 和数据库客户端。

## 生成阶段

`create` 按五个阶段执行：

1. 创建目录并渲染内置模板；
2. 使用三个前端 CLI 初始化 `frontend/admin`、`frontend/uni-app` 和 `frontend/taro-app`，适配业务模块包名与 uni-app 类型配置；
3. 执行 `make -C frontend init CI=false`，安装三个前端 workspace 的依赖并生成锁文件；
4. 查询 kratos-admin 远端最新稳定 Backend tag，写入该版本，执行 `go mod tidy`（由 Backend 依赖解析匹配的 API 版本）和代码生成；
5. 离线生成并校验 OpenAPI 多语言文档，生成 Wire 后再次执行 `go mod tidy`，再格式化并测试后端。

生成环境需要 Go、Node.js、pnpm、make、Python 3（含 PyYAML）和 Perl。业务模块的三个前端 npm 包分别使用 `@<module>/admin-module`、`@<module>/uni-app-module`、`@<module>/taro-app-module`。生成项目提供 `make tag` 统一发布根项目及 Backend tag，前端业务包为私有包，仅支持本地构建和打包，后端静态资源位于 `backend/web`，运行期根密钥位于 `backend/data/root.key`。

每次创建项目都会查询 kratos-admin 远端最新稳定 Backend tag 和三个前端 CLI 的 npm latest 版本，单次版本查询有 20 秒超时。只有已确认的最新版本才可复用本地依赖缓存；无法确认远端最新版本时直接失败。任一阶段失败都会删除本次新建的未完成目录。命令会实时转发子命令输出，并每 10 秒打印一次仍在执行的状态。

## Docker 与 GitHub Actions

`create` 自带 Docker 和 GitHub Actions 模板，创建项目无需安装 Docker。生成后运行 `make docker-build` 构建三端 H5 和 Linux AMD64、ARM64 镜像，也可以用 `DOCKER_PLATFORM=linux/amd64` 构建单架构。推送目标由 `DOCKER_PUSH_IMAGE` 和 `HARBOR_PUSH_IMAGE` 指定。

`main` 分支的推送和 PR 运行 CI。根标签 `vX.Y.Z` 复用 CI 并校验后端版本，配置仓库变量 `SWR_IMAGE` 和密钥 `SWR_USERNAME`、`SWR_PASSWORD` 后才会发布镜像。手动运行只验证构建。详见生成项目的 [Docker 用法](templates/project/README.md#docker-镜像) 和 [GitHub Actions 配置](templates/project/README.md#github-actions)。

`add module` 保留已有项目的 Docker 配置和工作流。

## 微信小程序构建

`create` 使用两端 npm CLI 生成宿主，补齐微信压缩选项、uni-app 按需加载和 Taro 主包优化。uni-app 从宿主目录解析 core 和 system，避免 pnpm 隔离安装时别名指向错误。会员分包、默认图片优化由配套版本的 core 和前端 CLI 提供，不在 Go 模板中重复注入插件或安装 `sharp`。只升级 Go CLI 不会给旧版 core 增加这些能力。

在生成项目根目录执行 `make build-mp-weixin` 单独构建两个微信生产包；`make build` 仍只构建后端和 H5。已有项目的 `add module` 沿用原来的前端版本，不用于升级底座。

## 项目开发规则

`create` 生成六份分层的 `AGENTS.md`。[根目录](templates/project/AGENTS.md) 说明规则入口和跨端协作，[后端](templates/backend/AGENTS.md) 维护契约、Biz、生成与迁移规范，[前端](templates/frontend/AGENTS.md) 维护三端通用约定。前端工作区初始化完成后再写入前端通用规则和[管理端](templates/frontend/admin/AGENTS.md)、[uni-app](templates/frontend/uni-app/AGENTS.md)、[Taro](templates/frontend/taro-app/AGENTS.md) 的专属规则，避免提前创建目标目录。

`create` 同时生成 [UI 设计规范](templates/project/docs/design-language.md)，在生成项目中位于 `docs/design-language.md`。根目录和前端的 `AGENTS.md` 都将它列为 UI 改动的必读文档。

初始迁移目录只包含说明文件。新增 SQL 按依赖顺序追加到已有脚本末尾，不随应用版本自动创建迁移目录或文件。已有 MySQL 和 PostgreSQL 对应脚本时同步维护。初始化脚本只使用单条幂等 `INSERT`；兼容已有数据库的 `UPDATE` 单独写入 `default_data_update.up.sql`。默认数据按表名词典序分组，国际化脚本按 `target_key` 表名前缀分块，规则随生成项目的 `AGENTS.md` 一起下发。

规则随 CLI 编译嵌入。修改模板后，在本目录执行 `GOWORK=off go install .`，后续 `create` 才会使用本地新版规则。已有项目可按目录合并规则，保留项目自己的约定。

## 生成后的常用命令

```bash
make -C backend init
make -C backend gen
make -C backend test
make -C frontend init
make -C frontend check
make tag DRY_RUN=1
make tag VERSION=0.0.1
```

生成器不会覆盖已有目标目录，也不会把调用方的 Go workspace 传给后端命令；后端子命令使用 `GOWORK=off`。

## 验证生成器

```bash
GOWORK=off go test ./...
```

需要验证真实生成结果时，应在临时目录执行 `create`，检查后端 `go test ./...`、三个前端的检查命令以及生成项目的 Makefile 入口。
