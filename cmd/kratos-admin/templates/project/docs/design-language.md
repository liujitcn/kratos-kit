# UI 设计规范

适用于本项目的管理端、uni-app 和 Taro。新增或修改页面、组件、样式和交互时，同时遵循 [前端开发规则](../frontend/AGENTS.md)。组件接口、样式变量和默认外观以项目实际安装的 kratos-admin 依赖版本为准。

本文的组织方式参考 [go-wind-admin 设计语言规范](https://github.com/tx7do/go-wind-admin/blob/main/docs/design-language.md)。组件、主题和交互约定来自 kratos-admin 的现有实现。

## 共用约定

- 先找同端的同类页面，复用已有的页面容器、组件、主题和操作反馈。按页面层级沿用同类页面的字号、内边距和圆角，避免在业务页重写全局样式。
- 颜色随主题和用途变化。页面背景、卡片、文字、边框和主操作使用对应端的主题变量。状态要有文字或可辨识的图标，避免只靠颜色区分。确认亮色和暗色下的正文、禁用状态、错误提示都可读。
- 主次操作要有清晰层级。删除和其他不可逆操作先确认，提示中带可识别的对象名称或编号。按钮、标题、空状态、校验和反馈文案统一通过 `t()`，图标单独承担交互时提供可读标签。
- 分开处理请求中、成功无数据和失败。提交失败保留已输入内容，给出原因或重试入口。服务调用完成后再提示成功，并更新受影响的页面数据。

## 管理端

以岗位管理页为标准列表和表单的参考，从 `@liujitcn/kratos-admin-system` 的 `dist/package/src/views/base/post/index.vue` 查看，也可在同版本上游的 System 模块源码中查找。

| 场景 | 使用方式 |
| --- | --- |
| 搜索、表格与分页 | 使用 `table-box` 和 `ProTable`，用 `columns` 配置查询项和列，使用既有分页请求工具。状态、图片和时间优先用内置 `cellType`。 |
| 新增和编辑 | 使用 `FormDialog` 和 `ProForm` 字段配置统一字段校验、按钮和弹窗布局。编辑时回填，关闭时重置，提交成功后刷新列表。 |
| 工具栏与行操作 | 用 `headerActions` 和 `actions` 配置。从同类页面选择 Element Plus 图标与按钮类型，保留行操作的文案，按 `useAuthButtons` 处理权限。 |
| 颜色与容器 | 复用宿主的 Element Plus 语义变量及页面变量，例如 `--el-color-primary`、`--admin-page-card-bg` 和 `--admin-page-text-primary`。检查亮色、暗黑以及项目启用的灰色、色弱模式。 |

## 移动端（uni-app 和 Taro）

移动端业务页面按本端 core 的公开接口复用组件。uni-app 使用 `@liujitcn/kratos-uni-app-core/components/<组件名>.uvue`。Taro 从 `@liujitcn/kratos-taro-app-core` 命名导入。

| 场景 | 组件和要求 |
| --- | --- |
| 页面顶部与返回 | 使用 `KratosNavBar`，并在页面配置中设置 `navigationStyle: 'custom'`，避免出现两条导航栏。标题使用译文。普通页面用默认的 `page` 模式，tabBar 页面用 `tab` 模式。 |
| 表单保存、提交和确认 | 使用 `KratosSubmitButton`。传入并等待完整的异步任务，让组件在提交期间阻止重复触发。字段校验和错误反馈留在页面处理。如果键盘确认也能提交，通过组件 ref 的 `submit()` 走同一个入口。 |
| 空状态 | 请求成功但没有内容时使用 `KratosEmpty`。加载或请求失败沿用同类页的提示和重试交互。 |
| 主题、布局和导航 | 页面使用本端主题 store 和 `--kratos-color-*` 等变量。按同类页面核对顶部状态栏、底部安全区和 tabBar 遮挡，页面跳转使用已登记的 `viewKey` 和本端导航工具。 |

uni-app 页面可参考以下组件用法。

```vue
<KratosNavBar :title="t('system.profile.title')" />
<KratosSubmitButton :on-submit="onSubmit">{{ t('common.action.save') }}</KratosSubmitButton>
```

Taro 页面使用相同的交互。

```tsx
<>
  <KratosNavBar title={t('system.profile.title')} />
  <KratosSubmitButton onSubmit={onSubmit}>{t('common.action.save')}</KratosSubmitButton>
</>
```

在对应的 `@liujitcn/kratos-uni-app-system` 或 `@liujitcn/kratos-taro-app-system` 中，查看 `src/views/pagesMember/profile/` 的资料编辑、`src/views/pagesMember/password/` 的提交入口，以及 `src/views/pagesMember/message/` 的列表、详情和空状态。

## 验收

- 核对涉及的页面在宽窄视口、亮暗主题及长文案下的布局，确认导航、主操作和反馈清晰可用。
- 按页面能力检查加载、空状态、失败、无权限和提交中。移动端检查返回、重复点击、键盘确认及底部遮挡，按实际发布目标验证 H5、微信小程序或 uni-app x App。
- 从项目根目录运行对应的 `make -C frontend check-admin`、`make -C frontend check-uni-app` 或 `make -C frontend check-taro-app`。跨端可运行 `make -C frontend check`，页面装配和平台构建见各端规则。
