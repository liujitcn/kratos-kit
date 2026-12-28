# uni-app 开发规则

- 列表与详情参考 `@liujitcn/kratos-uni-app-system` 包内 `src/views/pagesMember/message/index.uvue` 和 `detail.uvue`。请求、认证和导航复用 `@liujitcn/kratos-uni-app-core` 的公开导出。
- uni-app x 使用 Vue 3、`.uvue` 和兼容 x App 的样式。在业务模块 `src/index.mjs` 的 `defineKratosAppModule` 登记 `pages`、`views`，由宿主 `prepare:x` 生成页面。检查 H5、微信小程序和 x App 的平台差异。
- 微信打包复用 `createKratosUniPlugin()`，不要在宿主再复制一套分包或图片处理插件。会员页私有组件放在所属页面目录，共用组件留在主包。修改后运行 `make -C frontend build-uni-app-mp-weixin`，核对分包引用与 `static/tabs` 图标。
- 宿主模块清单为 `apps/uni-app/module-manifest.ts`。从项目根目录运行 `make -C frontend check-uni-app`。涉及页面装配时验证目标平台构建。
