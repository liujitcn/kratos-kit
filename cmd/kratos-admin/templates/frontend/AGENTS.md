# 前端通用规则

## 按改动选择规则

- 管理后台读 [管理端规则](admin/AGENTS.md)。应用端按实际入口读取 [uni-app 规则](uni-app/AGENTS.md) 或 [Taro 规则](taro-app/AGENTS.md)。共享接口改动检查所有使用端。
- 页面、组件、样式和交互改动必读 [UI 设计规范](../docs/design-language.md)，优先复用对应端 core 公开的组件和主题能力。
- 各端是独立的 pnpm workspace。从对应宿主定位已安装的 kratos-admin 包，也可查阅同版本官方源码的 `frontend/<端>/packages/modules/system/src`。新项目只有占位首页时，按各端规则找同类页面和请求实现。

## 模块与页面

- `frontend/<端>/apps` 负责启动和模块装配。业务代码放 `packages/modules/<module>/src`，页面放 `views`，私有组件放页面旁的 `components`，多处复用再提升到模块级。新增模块核对宿主 `module-manifest.ts`、依赖和 `frontend/Makefile` 的 `BUSINESS_MODULES`。
- 请求统一封装在 `src/api`，按 Proto 完整路径和同名文件组织，直接使用 `src/rpc` 生成类型并保留 `snake_case` 字段。跨包只用公开导出。复用对应端 core 的请求、鉴权、错误提示、导航和主题能力。
- 界面文案用 `t()`，同步模块 `src/locales` 下各语言的 key 和占位符。新增或修改的 TypeScript 类型和方法补中文注释。格式遵循各端已有配置和同类源码。
- uni-app 和 Taro 使用稳定的 `viewKey` 导航，按需登记图标。页面顶部导航用 `KratosNavBar`，表单的保存、提交和确认用 `KratosSubmitButton`，空状态用 `KratosEmpty`。页面局部状态留在页面内。

## 生成与验证

- Buf 配置统一在 `backend/api`。从项目根目录运行 `make -C frontend ts` 生成三端 RPC 和管理端自动导入声明。语言注册和宿主生成页也只用项目命令更新。
- 按端执行对应检查，跨端改动可用 `make -C frontend check`。页面改动对照参考页实际核对布局、主题、权限和交互。
