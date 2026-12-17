# Proposal

## Why

`unify-page-spec` 引入了 `pageSpec`，但框架层仍有若干按页面类型硬编码的分支，与已归档的 `page-spec` 规格“框架不按页面类型编写标题/快捷动作分支”的要求不一致：状态栏文案、页面渲染入口、ref chips 的出现条件、返回仓库选择页的逻辑都仍在 `switch m.cur` 或 `m.cur == pageRepo` 中；此外快捷按键分派写在 tree 页声明的 `Keys` 内而不是框架层。结果是给某页添加/修改 header、页脚或快捷键时仍可能同时要改框架文件。

## What Changes

- `pageSpec` 增加状态栏反馈声明（`Status`），各页的 loading/错误文案回到各自声明；框架的 status bar 只负责优先筛选与显示（错误 > 加载 > notice > hint）。
- `pageSpec` 增加页面主体渲染入口（`View`），`View()` 不再按页面类型分派。
- `pageSpec` 声明是否有 ref chips / 扫描目录概要（如 `HasChips` 或统一的 `Right` 能力），移除 mouse 处理里的 `m.cur == pageRepo` 特判；help 覆盖层复用底层页面的右侧块，不再重复判断。
- 快捷动作键位分派统一由框架（`handleKey`/`dispatchPageKey`）在页面 Keys 前完成，tree 的 `Keys` 不再自调 `tryQuickKey`。
- 树页与 diff 页共用的“返回仓库选择”逻辑抽为共享函数，声明里不再重复。
- 新增/调整测试：`statusBarText`、`View`、ref chips 悬停点击、快捷动作分派均通过声明工作；增加合成 `pageSpec` 断言无需修改框架即可呈现状态栏/视图/右侧块。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `page-spec`: 页面声明 MUST 覆盖状态栏反馈、页面视图渲染、右侧块（ref chips 或扫描目录）能力以及统一快捷动作分派；框架 MUST NOT 再按页面类型硬编码这些分支。
- `terminal-ui`: 状态栏反馈优先级（错误、加载、notice、hint）与各页呈现保持现有行为，不因归属各页声明而改变。

## Impact

- `internal/ui/pagespec.go`：`pageSpec` 结构扩展 `Status`、`View`（及右侧块能力字段），各页声明迁移所在页的 loading/错误/视图逻辑；重复的 `Right`/返回逻辑合并。
- `internal/ui/layout.go`：`View()` 与 `statusBarText()` 改为读取 `m.pageSpec()`，保留全局优先级。
- `internal/ui/mouse.go`：ref chips 悬停/点击改由声明判断，去掉 `pageRepo` 特判。
- `internal/ui/model.go`：`handleKey` 先分派当前页面的快捷动作，再调用页面 `Keys`。
- `internal/ui/quickpick.go`：`tryQuickKey` 成为框架分派入口（或合并进 `dispatchPageKey`）。
- 测试：`internal/ui/pagespec_test.go` 扩展；新增状态栏/视图/chips 声明驱动测试。不改 CLI、界面文案、持久化格式与用户可见行为。
