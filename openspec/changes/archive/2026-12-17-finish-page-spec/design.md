# Design

## Context

`pageSpec` 现有字段 `Title/Right/Quick/Hint/Tail/QuickOff/Keys/Hover/Mouse` 已覆盖 header/footer/键鼠/悬停，但框架仍按页面类型分支：

- `layout.go:32` `View()` `switch m.cur` 选 `viewDiff/viewPicker/viewRepoPicker/viewClaudePicker/viewTree`；`help` 在 `View()` 顶部特判。
- `layout.go:48` `statusBarText()` `switch m.cur` 硬编码每页的 error/loading 文案（如 `git failed:`、`ignore config:`、`scanning repositories…`、`loading commits…`、`sending…`、`rendering…`），之后统一显示 `m.notice`。
- `mouse.go:12,97,105` 三处 `m.cur == pageRepo` 特判：仓库选择页无 ref chips（`hoverChipAt` 返回 0，`handleMouse` 不量 chips 也不处理点击）。
- `pagespec.go` `helpPageSpec.Right` 与 `claudePageSpec.Right` 重复判断 `m.cur == pageRepo || m.repo == nil`。
- `pagespec.go:121` tree 的 `Keys` 内自调 `tryQuickKey`，而 `page-spec` 规格要求框架在页面前分派快捷动作（`quickpick.go:577` `tryQuickKey` 注释也说“只在 tree 页响应”）。
- `pagespec.go` tree 与 diff 的 `Keys` 各自重复 `if k == "esc" && m.fromPicker { backToRepoPicker() }`。

约束：所有现有 UI 文案、优先级、按键行为、鼠标命中、页面框架高度不变；页面声明仍为值函数（`func(m model) ...`），无新依赖。

## Goals / Non-Goals

**Goals:**
- 框架层（`layout.go`、`mouse.go`、`model.go`）不再按 `m.cur` 或 `pageRepo` 写页面特判；页面差异全部通过 `pageSpec` 字段表达。
- 快捷动作键位统一在框架分派；各页声明的视图渲染、状态栏反馈、右侧块能力在各自声明内。
- 行为与文案零变化，所有现有测试通过，新增合成 `pageSpec` 测试证明扩展不需改框架。

**Non-Goals:**
- 不改 `pageSpec` 的函数签名语义（仍按 `m model` 取值）；不引入全局注册表/接口动态注册。
- 不动 diff 渲染热点、仓库扫描并发等其它优化项。
- 不改变 `View()` 顶层 `quit`/`width==0`/showHelp 行为（help 叠加层仍由 `pageSpec()` 优先返回 help 声明）。

## Decisions

### D1：`pageSpec` 增加 `Status func(m model) (text, color string)` 与 `View func(m model) string`

- `Status` 返回页面的错误与加载反馈（空串表示无）；框架 `statusBarText` 先取 `spec.Status(m)`，非空则按返回色显示，否则看 `m.notice`（Accent），再否则空（hint）。`errColor` 由各页声明使用 `m.theme.Deleted`，临时提示仍由框架统一用 `Accent`。
- `View` 返回该页主体（不含 `scaffold` 之外？——现有 view* 都调用 `scaffold` 并返回完整页面，所以 `View` 直接返回完整页面字符串，`View()` 在 `quit`/`width==0` 后调用 `m.pageSpec().View(m)`）。`help` 声明 `View: viewHelp`，因此 `View()` 去掉 `if m.showHelp` 特判。
- `view*` 方法签名保留（`(m model) string`），声明里直接引用。

备选：把状态栏并入 `Hint`——否，`Hint` 是空闲提示且与 `Status` 的优先级（错误 > 加载 > notice > hint）不同；合并会混淆。

### D2：右侧块能力 `Chips bool` 与共享 `Right`

- 单仓库页面（tree/diff/picker/claude/help）有 ref chips，仓库选择页没有（`Right` 返回扫描目录概要）。增加字段 `Chips bool`（真 = 标题栏右侧显示并可点击 ref chips）。
- `mouse.go` 中 `hoverChipAt`、`handleMouse` 改为检查 `m.pageSpec().Chips` 并保留 `m.repo == nil` 保护（无仓库模型测试没有 chips）；去掉 `m.cur == pageRepo` / `m.cur != pageRepo`。
- help 覆盖层复用底层页面的 `Right`/`Chips`：引入 `func (m model) underlyingPageSpec()`（忽略 `showHelp` 按 `m.cur` 取基础声明）；`pageSpec()` 在 `showHelp` 时返回的 help 声明通过它取底层 `Right` 和 `Chips`，不再自己判断 `m.cur == pageRepo`。`claudePageSpec.Right` 同样使用共享的 `rightBlock` 辅助或自身的声明。
- 仓库选择页的 `Right` 仍返回扫描目录概要，`Chips: false`。

备选：把“点击 chips 打开 picker”作为 `Mouse` 声明的一部分——但 chips 悬停和点击是跨页共享行为，保留框架处理 + `Chips` 能力更简洁。

### D3：快捷动作键位由框架在页面 `Keys` 前分派

- `dispatchPageKey`（`model.go`）先调用 `m.tryQuickKey(k)`（或把逻辑放入 `dispatchPageKey`），命中则返回；未命中再调用 `spec.Keys`。
- tree `Keys` 中删除 `tryQuickKey` 调用；`tryQuickKey` 内部已经检查 `pageSpec().QuickOff`/`Quick` 与 `m.repo`，因此只在声明了动作组的页面响应；diff/picker 等其他页面的 `Quick` 为空，数字键照旧进入其 `Keys`（如 picker 搜索）。
- 注意：`tryQuickKey` 目前只识别 `1`-`9` 且不处理 `0`；在 diff 搜索输入中数字需进入 `Keys`——`tryQuickKey` 对无动作页面返回 false，不影响 diff。对 tree 的 `quickN` 输入态（`headerEditing`）由 `handleHeaderKey` 先消费数字，不会到 `dispatchPageKey`。
- 更新 `quickpick.go` 注释（去掉“仅 tree”）与 `page-spec` spec 一致。

### D4：共享“返回仓库选择”逻辑

- 新增 `func (m *model) escapeToRepoPicker() (bool, tea.Model, tea.Cmd)` 或在 `pagespec.go` 一个共享 helper `m.backFromRepoAware()`：若 `m.fromPicker` 则 `backToRepoPicker()` 并返回 handled；tree/diff 的 `esc` 分支复用。diff 的 `searchMode`/`searchQuery` 清除仍留在 diff 自己的 `Keys` 前置逻辑。

## Risks / Trade-offs

- [改动 `View()` 分派后 help 页行为变化] → `pageSpec()` 已优先返回 help 声明；`View()` 仍保留 `quit`/`width==0` 前置。测试 `TestHelp...`、状态栏 help 测试需保持通过。
- [`mouse.go` 去掉 `pageRepo` 判断后，测试构造的 `repo=nil` model 在 pageTree 下仍可能误触发 chips] → `hoverChipAt`/`handleMouse` 保留 `m.repo == nil` 保护；`repoPickerPageSpec.Chips=false`。
- [把 `tryQuickKey` 移入框架后，tree 的 `Keys` 不再先处理它，可能有测试直接调用 tree `Keys`] → 检查测试，若有直接调用 `treePageSpec().Keys` 的断言则改为走 `handleKey`/`Update`（用户可见路径）。
- [状态栏文案迁移时漏掉某个页面/条件导致文案丢失] → 各页 `Status` 逐条对照现有 `statusBarText` 分支，新增/更新 `status_test.go` 覆盖每一页的错误与加载状态。

## Migration Plan

无数据/接口迁移；纯内部结构重构，外部行为与文案不变。回滚即还原代码。
