# __PROJECT_NAME__ 数据库迁移

本目录初始只有说明文件，没有业务迁移。不要复制运行时已经提供的表结构或初始化数据。

按 [backend/AGENTS.md](../../../../AGENTS.md) 的规则，将新增 SQL 按执行依赖顺序追加到对应的已有 `*.up.sql` 末尾。没有对应脚本时先向用户确认，不得自行创建迁移文件或版本目录。

初始化数据使用 `default_data.up.sql` 和 `i18n.<locale>.up.sql`，只写单条幂等 `INSERT`，每条 SQL 一行；已有数据库的兼容性 `UPDATE` 统一写入 `default_data_update.up.sql`。默认数据按表名词典序分组，国际化数据按 `target_key` 的表名前缀分块，并保留中文注释。
