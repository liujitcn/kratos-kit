# 后端开发规则

## 参考实现

- 在 `backend` 下运行 `go list -m -f '{{.Path}} {{.Dir}}' github.com/liujitcn/kratos-admin/backend github.com/liujitcn/kratos-admin/backend/api` 定位依赖源码。
- 标准业务参考岗位管理。在 API 模块查看 `proto/system/admin/v1/base_post.proto`，在 Backend 模块查看 `internal/service/system/admin/v1/base_post.go` 和 `internal/biz/system/admin/base_post.go`。新文件按下方命名规则编写。

## 后端与契约

- 标准单表 CRUD 优先用管理端代码生成器。手写扩展沿用同一结构。新增业务表时核对开发库、`backend/Makefile` 的 `GORM_TABLE`、`internal/data.Models()` 和数据层依赖注册。
- 后端目录相对 `backend`，`<端>` 为 `admin` 或 `app`。以 `api/proto/<module>/<端>/v1` 为契约源，包名与目录一致。表字段按表结构顺序映射，新建映射连续编号。补齐中文消息注释、字段尾注释、OpenAPI 描述和参数校验。
- `internal/service/<module>/<端>/v1` 中每个 Proto 服务对应一个 `XxxService`。新增文件用 `<name>_service.go`，由 `NewXxxService` 构造，嵌入 `UnimplementedXxxServiceServer`。Service 负责适配、调用 Case、记录错误及 `errorsx.WrapInternal` 兜底。
- 核对各层 `ProviderSet`、`internal/server/<module>/<端>/v1/register.go` 的 `Services` 及 `internal/module` 装配。新增或修改的方法、导出标识符用中文注释。Go 变量就近声明，同一方法复用 `err`，仅左侧全部为新变量时使用 `:=`。

### Biz 根目录与 Case 拆分

- `internal/biz/<module>/<端>` 根目录的业务代码只允许两类 Case。一类是与 Proto `XxxService` 一一对应的主 `XxxCase`，另一类是与单张表及其生成的 Repository 一一对应的基础数据 Case。`init.go` 只负责依赖注册。
- Case 嵌入 `*biz.BaseCase`，负责事务、租户、权限、状态和业务错误分类。通过 data 层生成的 Repository、`Query(ctx)` 和类型化 `QueryOption` 查询，禁止拼接运行时 SQL。DTO 放同模块 `dto` 目录。
- **一个 Case 只允许一个实现文件。** 修改前在当前 Go 包定位 `type XxxCase struct` 所在文件。构造函数、业务逻辑、专用辅助函数及所有以 `XxxCase` 或 `*XxxCase` 为接收者的公开、私有方法都写在该文件。
- 扩展已有 Case 时，禁止在同包另建文件或向历史拆分文件追加方法。修改散落在其他文件中的方法时，将该方法移回定义文件。交付前按接收者逐一核对本次新增或修改的方法。
- 例如 `OrderCase` 定义在 `order.go` 时，计价方法也写在 `order.go`，不得另建 `order_pricing.go`。独立计价逻辑可放在 `pricing/calculate.go`。
- 确需拆分时，按业务职责创建或复用子目录，将独立逻辑提取为 Go 子包中的函数或独立类型，由原 Case 调用。原 Case 的方法仍留在定义文件，禁止在根目录平铺辅助文件。
- 项目允许保留测试时，同一 Case 的测试只放在对应的 `<name>_test.go`，禁止按功能另建测试文件或在测试文件中给原 Case 增加方法。

## 数据库迁移脚本

- 修改前核对 `backend/internal/const/app.go` 中的 `Version` 和 `backend/migration/assets` 下的实际目录。优先使用已有的初始化脚本（初始目录为 `v0.0.1`），保留历史版本，不得根据应用版本自动创建迁移目录。
- 按业务用途和数据源选择原始脚本。新增 SQL 按执行依赖顺序追加到文件末尾，先写被依赖的数据，再写引用它的数据。不得重排已有语句，不得新增迁移文件。没有对应脚本时先向用户确认。
- 默认数据、配置更新和国际化译文分别使用已有的 `default_data.up.sql`、`default_data_update.up.sql` 和 `i18n.<locale>.up.sql`。各语言的翻译目标和追加顺序必须一致。
- `default_data.up.sql` 和 `i18n.<locale>.up.sql` 只维护新环境初始化数据：使用幂等的单条 `INSERT`，每条 SQL 占一行；除 MySQL 会话级 `SET` 外，不得写 `UPDATE`、`DELETE` 或 `TRUNCATE`。已有环境的兼容性修改只能写入 `default_data_update.up.sql`；该脚本只能更新 kratos-admin 提供的初始化数据，不得更新当前项目自身业务数据或脚本自身。更新语句按表名词典序分块，每个表组保留一行中文注释，且一条 SQL 占一行。
- `default_data.up.sql` 按表名词典序分组，同一表内固定 ID 升序排列，每个表组保留一行中文注释；`i18n.<locale>.up.sql` 按 `target_key` 的表名前缀分块，相同 `target_key` 连续并按 `target_id` 升序，每个分块保留一行中文注释。MySQL/PostgreSQL 对应脚本保持数据和顺序一致。
- 通用迁移在 `mysql` 和 `postgres` 下均有对应脚本时，按各自方言同步追加，保持表结构、初始化数据、菜单权限、国际化内容和执行顺序一致。缺少对应脚本时不得自行补建。

## 生成与验证

- 从项目根目录按需运行 `make -C backend gen`，用项目命令生成 Go 协议、GORM、Wire 和 OpenAPI。完成后运行 `make -C backend test`。接口变更同时检查前端 RPC、权限和多语言文档。
