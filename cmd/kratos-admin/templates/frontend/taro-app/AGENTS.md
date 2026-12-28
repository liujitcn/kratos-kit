# Taro 开发规则

- 列表与详情参考 `@liujitcn/kratos-taro-app-system` 包内 `src/views/pagesMember/message/index.tsx` 和 `detail.tsx`。请求与导航复用 `@liujitcn/kratos-taro-app-core`，主题和图标沿用 `@liujitcn/kratos-taro-app-ui`。
- Taro 使用 React、TSX 和 Sass。在 `src/pages.ts` 声明页面，在 `src/index.ts` 的 `defineKratosTaroModule` 注册视图。`src/build.ts` 只放构建描述，由 runner 生成页面。检查 H5 和微信小程序。
- 微信打包复用 Taro 原生分包和 core 的 `KratosWeixinPackagePlugin`。分包专用依赖从页面导入，不在主包入口统一引入；不要手改 runner 临时装配的页面和图片。修改后运行 `make -C frontend build-taro-app-mp-weixin`。
- 宿主模块清单为 `apps/taro-app/src/module-manifest.ts`。从项目根目录运行 `make -C frontend check-taro-app`。涉及页面装配时验证目标平台构建。
