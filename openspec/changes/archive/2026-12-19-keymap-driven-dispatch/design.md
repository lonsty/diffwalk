# Design

## Context

当前代码：

- `tree.go` `updateTree(k)`：一个 `switch k` 覆盖 17 组键（导航、展开折叠、低关注、忽略配置、比较模式、ref picker、reload/fetch、导出/发送、未审阅跳转、过滤）。
- `diff.go` `updateDiff(k)`：约 20 组键（光标/分页/首尾、搜索命中导航、文件导航、搜索、hunk、全文件、比较模式、ref picker、评论编辑器、outdated、刷新、评论导航、折叠、resolve、删除、导出、发送）。
- `picker.go` `updatePicker(k)`：6 组键（切端、切列、移动、首尾、搜索、确认）。
- `repo_picker.go` `updateRepoPicker(k)`：7 组键（移动、首尾、打开、折叠父级、折叠、全展开折叠、重扫）。
- `claude_sessions.go` `updateClaudePicker(k)`：5 组键（移动、首尾、发送、重扫）；其中 `?` 分支在 `handlePageKey` 已被全局拦截，是死代码。
- 模态层（`handleKey` 中的 `modalEditor`/`modalConfirm`/`modalOutdated`/`modalHelp`/`modalTextInput`/`modalHeader`，以及 `updateHelp`、`updateReattachKey`、`updateCommentEditor`、`handleQuickNKey`）不经过页面分发，保持不变。
- `backStep` 在 `handlePageKey` 中先于页面分发处理 `esc`/`q`；`tryQuickKey` 在 `dispatchPageKey` 中先于页面 `Keys` 处理数字；`?` 在 `handlePageKey` 全局打开帮助。这些全局路径保持不变，因此 `tree-esc`/`diff-esc`/`back` 等条目不需要 `Ctx`/`Bindings`。

## Goals / Non-Goals

**Goals:**
- `keymap` 表中每个可分发到页面的键位条目携带 `Ctx` 与 `Bindings`；页面分发只经 `dispatchContext(ctx, k)`。
- 页面文件中原 `switch k` 逻辑原样提取为方法，行为逐键等价。
- 结构性测试防止漂移：上下文内键串唯一、全部 binding 可解析到处理函数、每个页面上下文有绑定。

**Non-Goals:**
- 不改模态层（编辑器、outdated 模式、确认、帮助、文本输入、header 输入）的按键分发。
- 不改用户可见键位/文案/README。
- 不为键位增加运行时自定义配置。

## Decisions

### 1. 数据结构
```go
type keyContext int
const (
	ctxNone keyContext = iota
	ctxTree
	ctxDiff
	ctxPicker
	ctxRepo
	ctxClaude
)

type keyBinding struct {
	Keys []string // canonical tea.KeyMsg.String() values, e.g. "up", "k", "shift+down"
	Run  func(m model, k string) (tea.Model, tea.Cmd)
}
```
`keyEntry` 增加 `Ctx keyContext` 与 `Bindings []keyBinding`。绑定用方法表达式 `model.treeMove`（签名 `func(model, string) (tea.Model, tea.Cmd)`）。同一条目可有多组 binding（如 `tree-move` 的上下两个方向、`claude-move` 的移动与首尾），也可一个 binding 覆盖多键并在方法内区分（`s`/`t`、`n`/`N`、`}`/`{`）。

备选：在表里写 closure —— 表会变得冗长且不便单测；方法表达式更简洁。备选：解析 `Keys` 展示串产生规范键 —— 展示串含 Unicode 符号/空格分组，不可靠；显式 `Keys []string` 更明确。

### 2. 分发索引
```go
type keyHandler struct { entry *keyEntry; run func(model, string) (tea.Model, tea.Cmd) }
var keyDispatch = func() map[keyContext]map[string]*keyHandler { ... }()
func (m model) dispatchContext(ctx keyContext, k string) (tea.Model, tea.Cmd, bool)
```
索引在包初始化时从 `keymap` 构建；`Ctx == ctxNone` 的条目跳过。重复键在测试中报错（构建时保留首个但不 panic，由测试捕获）。

### 3. 页面入口
`pagespec.go` 中五个页面的 `Keys` 改为 `m.dispatchContext(ctxX, k)`；`updateTree`/`updateDiff`/`updatePicker`/`updateRepoPicker`/`updateClaudePicker` 保留为调用 `dispatchContext` 的薄函数（保留函数名以防外部测试/调用），删除内部 `switch`。`updateDiff` 顶部 `if m.reattachID != ""` 保留（outdated 模态虽然应由 `handleKey` 路由，保留防御不影响语义）。

`claude_sessions.go` 中不可达的 `?"` 分支随 switch 删除（帮助由 `handlePageKey` 统一打开）。

### 4. 等价性
逐个 `case` 原样搬进对应方法；对带 `return m, m.someCmd()` 的 case 保留提前返回语义。每个方法的 key 字符串判断与旧 `switch` 完全一致（规范键串即 `tea.KeyMsg.String()` 输出：`up`, `down`, `k`, `j`, `enter`, ` `, `shift+down`, `ctrl+d`, `pgdown`, `home`, `end`, `left`, `right`, `tab`, `shift+tab`, `shift+up`, `ctrl+u`, `pgup` 等）。

## Risks / Trade-offs

- [搬移中遗漏分支导致行为变化] → 既有约 100 个 UI 测试覆盖全部页面键位；另加测试逐一断言每个 `keymap` binding 均有非空 handler 且 `dispatchContext` 返回 handled=true。
- [`keyDispatch` 包级 map 与 `keymap` 共享初始化顺序] → `keyDispatch` 用 func 字面量初始化，Go 保证依赖先初始化；`keymap` 中的方法表达式不产生循环。
- [死代码清理] → `updateClaudePicker` 的 `?` 分支确认不可达（`handlePageKey` 先处理 `?`）。

## Migration Plan

apply 后全量测试/vet；归档并 squash 合入 master。无需 README 更新（键位与文案不变）。
