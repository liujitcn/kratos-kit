# __PROJECT_NAME__

这是由 `kratos-admin` 生成的项目模板。模板包含一个后端 Go module、三个前端目录、共享脚本、配置、迁移和根 Makefile；本地业务模块清单为 `__MODULES__`。

管理端通过官方 npm 包加载 RAG 知识库和 BI 分析，模块注册见 `frontend/admin/apps/admin/src/module-manifest.ts`。对应服务由 Admin Backend 提供，无需创建同名本地模块。

## 目录

```text
.
├── .github/workflows/{ci,release}.yml
├── backend
│   ├── AGENTS.md
│   ├── Dockerfile
│   ├── .dockerignore
│   ├── api/proto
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

前端源码、语言注册和检查构建文件由生成阶段写入；后端业务代码和服务入口属于同一个 Go module。项目只维护自己的业务模块，不修改生成器模板之外的公共运行时。

开发管理端、uni-app 或 Taro 页面前，阅读 [UI 设计规范](docs/design-language.md) 和 [前端规则](frontend/AGENTS.md)。

## 启动与验证

```bash
make -C backend init
make -C frontend init
make -C backend run-only
make -C backend test
make -C frontend check
```

具体配置位于 `backend/configs`。生产环境应替换示例密钥、数据库和缓存连接信息。

## 微信小程序构建

在项目根目录执行 `make build-mp-weixin` 构建两个微信生产包。只构建一端时使用 `make -C frontend build-uni-app-mp-weixin` 或 `make -C frontend build-taro-app-mp-weixin`。`make build` 不包含小程序。

| 端 | 微信开发者工具导入目录 |
| --- | --- |
| uni-app | `frontend/uni-app/apps/uni-app/dist/build/mp-weixin` |
| Taro | `frontend/taro-app/apps/taro-app/dist/build/mp-weixin` |

使用配套的移动端底座处理会员分包和默认图片，业务图片优先通过模块导入，不要在宿主重复注册打包插件。发布前在微信开发者工具「代码依赖分析」中检查主包大小和分包引用。

## Docker 镜像

在项目根目录运行以下命令。默认镜像为 `__IMAGE_NAME__`，标签取自 `backend/internal/const/app.go` 的 `Version`，可用 `IMAGE`、`TAG` 覆盖。

```bash
make docker-buildx-check
make docker-build
make docker-run
make docker-stop
```

`make docker-build` 先构建三个 H5 宿主，再由 Buildx 在镜像内交叉编译后端，默认平台为 `linux/amd64,linux/arm64`。本地双架构构建需使用支持多平台的 Docker 镜像存储和构建器。单架构可执行 `make docker-build DOCKER_PLATFORM=linux/amd64`，平台列表用 `DOCKER_PLATFORMS` 覆盖。已有完整的 `backend/web` 时可用 `make docker-image` 直接打包。修改 Go 依赖注入后先重新生成 Wire。

`make docker-run` 首次将示例配置复制到 `backend/runtime/configs`，以只读方式挂载，默认映射 HTTP 7001 和 gRPC 6001。可提前执行 `make docker-config`，在启动前修改数据库和 Redis 地址。镜像会包含 `backend/configs` 中的普通配置，生产凭据和根密钥请在运行时挂载。数据、日志和备份分别保存在 `backend/data`、`backend/logs`、`backend/backups`。

先用 `docker login` 登录目标仓库，再按需推送本地镜像。把示例域名和组织替换成自己的仓库，路径不带协议和标签。

```bash
make docker-push-hw DOCKER_PUSH_IMAGE=swr.example.com/team/__IMAGE_NAME__
make docker-push-harbor HARBOR_PUSH_IMAGE=harbor.example.com/team/__IMAGE_NAME__
```

`make docker-push` 会推送到上述变量中已配置的所有目标，至少需要一项。推送后保留本地镜像。

## GitHub Actions

- [CI](.github/workflows/ci.yml) 在推送到 `main` 或向 `main` 提交 PR 时执行后端检查和编译、三端检查、国际化校验与 H5 构建。请提交 Wire、OpenAPI 等生成文件和三个前端的 `pnpm-lock.yaml`。
- [镜像发布](.github/workflows/release.yml) 只响应根标签 `vX.Y.Z` 和 `main` 上的手动运行。它复用 CI 的 H5 产物，并核对根标签与后端版本。`backend/vX.Y.Z` 不会重复触发。
- 手动运行或未设置 `SWR_IMAGE` 时只验证双架构构建。若要在推送根标签时发布到华为云 SWR，在仓库 **Settings → Secrets and variables → Actions** 中添加下列配置。

| 类型 | 名称 | 内容 |
| --- | --- | --- |
| Variable | `SWR_IMAGE` | 完整镜像路径，例如 `swr.cn-north-4.myhuaweicloud.com/team/__IMAGE_NAME__`，不含标签 |
| Secret | `SWR_USERNAME` | SWR 登录用户名 |
| Secret | `SWR_PASSWORD` | SWR 登录凭据 |

发布标签 `v0.0.1` 对应镜像标签 `0.0.1`。发布成功后工作流会读取远端镜像清单。

## 版本发布

```bash
make tag DRY_RUN=1
make tag VERSION=0.0.1
make tag
```

`make tag` 更新 `backend/internal/const/app.go` 的 `Version`，检查国际化、执行后端测试，提交并推送默认分支以及 `vX.Y.Z`、`backend/vX.Y.Z` 两个 tag。不指定版本时依据已有 tag 自动递增，已发布的同一提交只补推缺失的 tag。Docker 镜像默认使用该后端版本作为 tag。前端业务包为私有包，仅支持本地构建和打包。

## 扩展业务模块

开发前先读[项目规则](AGENTS.md)，再按改动范围查阅[后端规则](backend/AGENTS.md)、[前端通用规则](frontend/AGENTS.md) 以及相应端的 `AGENTS.md`。首个业务页面可直接参考官方模块中的页面和请求封装。

新增模块时，在下列目录增加同名业务代码和资源：

```text
backend/api/proto/<module>
backend/internal/{biz,data,service,server,task}/<module>
backend/internal/module
backend/internal/i18n/assets
backend/internal/openapi/assets
```

数据库迁移遵循 `backend/AGENTS.md`，按执行依赖顺序将新增 SQL 追加到对应的已有脚本末尾，不为新模块单独创建迁移文件。初始化 SQL 使用单条幂等 `INSERT`；已有数据库的兼容性更新写入 `default_data_update.up.sql`，国际化 SQL 按 `target_key` 表名前缀分块维护。

完成 Proto、代码生成、模型注册、迁移和前端 RPC 后，执行 `make -C backend gen`、`make -C backend test` 和 `make -C frontend check`。
