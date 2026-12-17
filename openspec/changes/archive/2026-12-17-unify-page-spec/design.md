# Design

## Context

动机见 proposal.md。现状与约束：

- 页面集合：`pageTree`、`pageDiff`、`pagePicker`、`pageRepo`、`pageClaude`（`internal/ui/model.go`），另有 `showHelp` 覆盖层（`help.go`）。每个页面的 `view*` 各自拼 `pageTitle(...)` + 右侧块传给 `scaffold(title, right, body, hint, tail)`：
  - `tree.go:175` `pageTitle("tree", stats, compareLabel)` + `headerChips()`，hint `↑↓ move ⏎ open space reviewed ¹²³ quick a low-attention c compare s/t ref ? help`，tail `cursor/total · rows x-y`。
  - `diff.go:839` `pageTitle("diff", detail, mode, compareLabel)` + `headerChips()`，hint 依 editor/search 变化，tail 统计/评论/搜索/位置。
  - `picker.go:641` `pageTitle("refs", which+" ref")` + `headerChips()`，hint 固定，tail 空。
  - `claude_sessions.go:212` `pageTitle("claude", stats)` + `titleRight()`，hint 固定，tail `cursor/total · rows x-y`。
  - `repo_picker.go:381` `pageTitle("repos", stats)` + 扫描根，hint 固定，tail `cursor/total · rows x-y`。
  - `help.go:158` `pageTitle("help")` + `titleRight()`，hint 依是否可滚动变化，tail 范围。
- `layout.go`：`scaffold` 固定 header(1 行)+rule+body+rule+footer；`headerRow(title, right)` 实际调用 `renderHeaderWithTitle(title)`，右侧块由 `headerRight()` 从状态推导（`pageRepo` → 扫描根，否则 `headerChips()`）；`refChipZones()` 计算 chip 列区间。`titleRight()` 仅被 help/claude 调用。status bar 在 `scaffold` 内由 `statusBarText()` 生成，优先于 hint。
- `quickpick.go`：`quickPick{key,label,source,target,active,editing}`、`computeQuickPicks(repo,lastN)`、`refreshQuickPicks()`、`headerMode`（idle/quickN，集中 `enterHeaderMode/leaveHeaderMode/resetTransient`）、`computeHeader(title)`（三块布局与窄屏回退；当前硬编码 `m.cur == pageTree && !m.showHelp` 才生成 quick segs）、`headerTitle()`（按 `cur`/`showHelp` switch 硬编码标题）、`quickZones()`、`renderQuickSegs/renderHeader`、`tryQuickKey`（限定 tree）、`handleQuickMouse`（限定 tree）。
- 键路由：`handleKey` 依次处理 ctrl+c、help、header 输入态、pageClaude、`?`、按 `cur` switch 到各 `update*`；树页最后才 `tryQuickKey`。
- 鼠标：`handleMouse` 先 help 滚轮、清 hover、chip 点击，再按 `cur` 分派；`handleQuickMouse` 在 `model.Update` 的 `tea.MouseMsg` 分支先于 `handleMouse` 调用。`hoverChipAt` 在 tree 上跳过 quickZones。
- 现有测试大量依赖屏幕行号（header Y=0、正文从 Y=2 开始）与各页文案/键位；本次重构必须保持可见行为不变。

## Goals / Non-Goals

**Goals:**
- 建立页面声明（`pageSpec`）模型，每页集中声明 title、right block、quick actions、footer hint/tail；框架统一渲染 header/footer/body，移除 `quickpick.go` 与 `layout.go` 中按 `m.cur` 拼标题、右侧块、快捷动作的硬编码。
- 快捷动作通用化：`quickAction` 抽象（固定键、标签、激活、可编辑内联参数、执行），tree 注册现有 3 个 ref 动作；框架只遍历当前页动作组渲染/命中/分派。
- 键与鼠标分派由声明驱动，瞬态输入（`headerMode`）沿用集中重置。
- 保持所有现有可见行为、键位、文案与测试通过。

**Non-Goals:**
- 不改任何可视化样式、布局尺寸、窄屏回退顺序、动作集合（仍只有 tree 的 ref 快捷按钮）。
- 不给其他页面新增快捷动作或更改其键位。
- 不改 status bar、评论、Claude 会话、ref picker 的交互逻辑，不改状态存储与比较逻辑。

## Decisions

### 1. `pageSpec` 结构

新增 `internal/ui/pagespec.go`：

```go
type pageSpec struct {
    Title      func(m model) string   // left block (pageTitle(...))
    Right      func(m model) string   // rightmost block (chips / scan root / ...)
    Quick      func(m model) []quickAction
    Hint       func(m model) string
    Tail       func(m model) string
    QuickOff   bool // read-only display (help)
}
func (m model) pageSpec() pageSpec // 按 m.showHelp / m.cur 返回对应声明
```

- `m.showHelp` 时返回 help 声明（沿用下层页面的 right/quick 只读显示，见现有行为：help 覆盖层右块 `titleRight()`，不显示 quick；保持现状：`quick` 返回空）。
- 各页声明放入各自文件（`viewTree` 旁等）或集中在 `pagespec.go`；按项目习惯放在 `pagespec.go` 便于审阅，页面特有逻辑未迁走。
- `Right`：`pageRepo` → 扫描根；其余 → `headerChips()`。`help`/`claude` 的 `titleRight()` 等价于 `headerRight()`，统一。
- `Title`：从现有 `headerTitle()` 与各 `view*` 的 `pageTitle(...)` 抽取，保证输出完全一致（含 tree 低关注计数后缀）。
- `Hint`/`Tail`：从各 `view*` 现有计算搬入声明（diff 的 editor/search 分支、help 的滚动分支等），`scaffold` 不再由页面传 hint/tail，而是从 `m.pageSpec()` 取。

### 2. 快捷动作抽象

在 `quickpick.go`：

```go
type quickAction struct {
    Key     int                    // fixed digit 1..9
    Label   string                 // rendered label; for editable actions base label
    Active  func(m model) bool
    Run     func(m model, arg string) (tea.Model, tea.Cmd, bool) // handled
    Editable bool                  // supports inline argument input
    Prefix  string                 // e.g. "last "
    Default string                 // default arg shown, e.g. "1"
}
```

- tree 声明实现三个动作：基线（key 1，标签为基线名，Run 设置两端/重载）、`HEAD~1→wt`（key 2）、`last n`（key 3，`Editable: true`，`Prefix: "last "`，`Default: "1"`，Run 解析 n 并应用）。
- 现有 `quickPick` 计算逻辑（可用性、去重、active）保留为 tree 声明内部实现，`computeQuickPicks` 产生的条目转成 `quickAction`；`quickEntry(key)`/`applyQuickPick` 改为查当前页 `spec.Quick(m)`。
- `headerMode` 泛化为记录当前编辑的 action key 与输入串（仍只有一个可编辑动作，但字段改 `headerEditKey int` 代替硬编码 `headerQuickN`）；`enterHeaderMode(key)` / `leaveHeaderMode` / `resetTransient` 不变，新动作只要 `Editable` 即可复用。
- 渲染/命中：`computeHeader(title)` 从 `m.pageSpec()` 取 `Right`/`Quick`/`QuickOff`，不再判断 `cur == pageTree`；`renderQuickSegs` 用 action 列表；`quickZones()` 返回 `[]quickZone{key, lo, hi}`（或保持 `[][2]int` 但以当前 spec 的 actions 顺序对应 key）。鼠标 `quickButtonAt` 查当前 spec 的 actions；`handleQuickMouse`/`tryQuickKey` 去掉 `cur == pageTree` 特判，改由 spec.Quick 是否为空/QuickOff 决定；`tryQuickKey` 从 `handleKey` 在页面分派之后（或之前）统一尝试当前页动作组。

### 3. 框架统一组装与保持现状

- `layout.go` 的 `scaffold(body string)` 改为从 `pageSpec()` 取 title/right/hint/tail 与 body 时自动 `renderHeader`；各 `view*` 只构造 body。过渡期可保留 `scaffold(title, right, body, hint, tail)` 签名以减小 diff，但改为内部忽略参数并使用 spec（避免大量无谓改动）——不推荐保留双轨；直接改签名并更新 6 个调用点 + 1 个测试。
- `headerRow` 只保留 `renderHeader()`；删除 `titleRight()`/`headerRight()`/`headerTitle()` 的 `cur` switch，替换为 spec 取值。
- 鼠标 `hoverChipAt` 的“tree 上跳过 quickZones”改为“当前页有可见 quick 动作时跳过”，由 spec 决定。
- `repoContextLine` 若仍被 `headerRight` 使用则保留为 `pageRepo` 声明的 `Right` 实现的一部分。

### 4. 测试与文档

- 新增 `internal/ui/pagespec_test.go`：每个页面（含 help 覆盖层）的 `Title`/`Right`/`Hint`/`Tail`/`Quick` 快照断言（与重构前输出一致）；只读/空动作组页面 `Quick` 为空；tree 动作组三个 key/标签/active。
- 更新/保留 `quickpick_test.go` 的输入、失焦、点击、窄屏回退测试（API 迁移）；全量回归 `go test -race ./...`、`go vet`、`gofmt`、`go build` 与 `dev_preview`。
- help/`--help`/README 无需改文案（行为不变）；若 spec sync 后措辞需要，按 `page-spec` 说明即可。

## Risks / Trade-offs

- [声明字段与实际 view 逻辑漂移] → 测试以快照方式断言每页 chrome 输出，迁移期先跑旧测试再重构。
- [Action 回调持有 model 副本语义] → `Run` 返回 `(tea.Model, tea.Cmd, bool)` 与其他 `update*` 一致；避免在声明闭包里直接修改 `m`。
- [help 覆盖层行为细节（沿用下层 right、只读）] → help 声明显式复刻当前 `titleRight()`/无 quick 行为，并在测试固定。
- [重构范围大触碰已有测试行号] → 本次不改变任何行/列布局，仅改代码归属；若测试断言失败，视为行为漂移立即修正。
