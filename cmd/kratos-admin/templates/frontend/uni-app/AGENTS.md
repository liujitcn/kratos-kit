# uni-app 开发规则

- 列表与详情参考 `@liujitcn/kratos-uni-app-system` 包内 `src/views/pagesMember/message/index.uvue` 和 `detail.uvue`。请求、认证和导航复用 `@liujitcn/kratos-uni-app-core` 的公开导出。
- uni-app x 使用 Vue 3、`.uvue` 和兼容 x App 的样式。在业务模块 `src/index.mjs` 的 `defineKratosAppModule` 登记 `pages`、`views`，由宿主 `prepare:x` 生成页面。检查 H5、微信小程序和 x App 的平台差异。
- 宿主模块清单为 `apps/uni-app/module-manifest.ts`。从项目根目录运行 `make -C frontend check-uni-app`。涉及页面装配时验证目标平台构建。
