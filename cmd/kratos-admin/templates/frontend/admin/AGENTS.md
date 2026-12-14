# 管理端开发规则

## 参考实现

- 从 `@liujitcn/kratos-admin-system` 的 `dist/package/src` 读取同类实现。标准列表参考 `views/base/post/index.vue`，请求参考 `api/system/admin/v1/base_post.ts`。
- 树表、日志、仪表盘分别参考 `views/base` 下的 `dept/index.vue`、`api-log/index.vue`、`dashboard/index.vue`。

## 页面与请求

- Vue 页面按 `<template>`、`<script setup lang="ts">`、按需的局部 SCSS 排列。Element Plus 运行时 API 和图标沿用宿主自动导入配置，类型显式导入。业务 API 和 RPC 用本模块包名 `@<module>/admin-module` 引用。
- 通过 `src/module.ts` 的 `defineAdminModule` 收集页面。`src/views/<资源>/index.vue` 对应菜单组件路径 `<module>/<资源>/index`。
- 标准增删改查页沿用岗位页的 `table-box`、`ProTable`、`FormDialog` 和 `ProForm` 字段配置。搜索、工具栏、行操作用 `columns`、`headerActions`、`actions`，图片、状态、时间用 `cellType`。配置无法表达的内容再用插槽。
- 请求层用 `@liujitcn/kratos-admin-core/request`，按 `XxxServiceImpl implements XxxService`、`defXxxService` 组织。页面用 `requestXxxTable` 和 `buildPageRequest` 分页，按需复用 `useAuthButtons`、`useTenantScope`。
- 编辑时加载选项并回填，关闭时重置表单和校验，提交成功刷新表格。单删和批删共用处理方法，确认框展示可辨识的业务字段。沿用官方页的按钮顺序、间距、表单布局和主题变量，兼顾亮色、暗黑、灰色和色弱模式。

## 验证

- 从项目根目录运行 `make -C frontend check-admin`，验证静态规则、类型和测试。
