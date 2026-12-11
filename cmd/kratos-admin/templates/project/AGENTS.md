# 项目开发规则

## 数据库迁移版本

- 新增或修改迁移脚本前，必须读取 `backend/internal/const/app.go` 中的 `Version` 定义。迁移脚本所在版本目录必须为 `backend/migration/assets/v<Version>`。
- 新增或修改通用数据库迁移脚本时，默认必须同时维护 MySQL 和 PostgreSQL 两种方言，分别放在 `backend/migration/assets/v<Version>/mysql` 和 `backend/migration/assets/v<Version>/postgres`；文件名、业务语义、表结构、初始化数据、菜单权限及国际化内容必须一致，SQL 按各自数据库方言编写。
- 当 `Version = "0.0.1"` 时，只允许在 `backend/migration/assets/v0.0.1` 下新增或修改迁移脚本，禁止提前创建后续版本目录。
- 只有当项目 `Version` 更新为 `"0.0.2"` 后，才允许创建 `backend/migration/assets/v0.0.2` 并在其中新增或修改迁移脚本。后续版本依此类推，保留已有历史版本的迁移脚本。
