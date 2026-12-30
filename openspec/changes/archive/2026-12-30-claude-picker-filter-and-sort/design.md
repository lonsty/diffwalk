# Design

## 过滤状态与可见列表

`claudeState` 增：

```go
filterMode bool   // filter input is active
filter     string // case-insensitive substring query
```

可见列表只在 `m.claudePage.sessions` 上做纯函数过滤：

```go
func (m model) claudeVisibleSessions() []claude.Session
```

- `filter == ""` 直接返回 `sessions`（避免复制）。
- 否则用 `claude.MatchQuery(s, q)`（小写包含 DisplayName / CWD / SessionID）过滤保序。

所有读取会话列表的渲染/操作改走可见列表：
- `viewClaudePicker`（空态判断、渲染、`start`/循环边界）；
- `pagespec.go` Claude `TitleSegs`：`countNoun(len(visible), "session")`，有过滤时追加 `· N of M` 段；`Tail` 使用 visible len；`Status`/`Badge`：过滤输入中或保留过滤时返回 `filter` / `filter <q>`；
- `claudeMove`：`g`/`G`/上下用 visible len；
- `sendToSelected`：取 visible[cursor]；
- `handleClaudeMouse`/`hoverClaudeAt`：visible len；
- `syncAfter` 的 clamp：visible len。

## 统一文本输入

`textinput.go` 的 `textInputKind` 增加 `inputClaudeFilter`：`pageClaude && m.claudePage.filterMode` 时激活；`blurTextInput` 清 `filterMode`；新增 `applyClaudeFilterKey`：
- `esc`：`m.clearClaudeFilter()`——清空过滤、退出输入并恢复过滤前选中的会话（按 PID，找不到则按记录行号）；
- `enter`：`filterMode=false` 保留过滤；
- `backspace`：删最后一个 rune 并 clamp cursor/offset；
- 可打印 rune：追加并 clamp。

`claudeStartFilter`（`claude-filter` `/` 绑定）记录 `filterAnchorCursor`/`filterAnchorPID`（只记录一次，再次按 `/` 编辑同一过滤不覆盖锚点），置 `filterMode=true` 并把 cursor/offset 归零。

`Esc`/`q` 统一走 `backStep`（与 tree/repo 一致）：`filterMode || filter != ""` 时先 `clearClaudeFilter()` 留在当前页，否则 `closeClaudePicker()`（同时清空过滤与锚点）。`claude-cancel` 键位条目只描述 Esc/q 行为，不绑定 `Ctx`/`Bindings`（避免与 backStep 重复）。

## 空白查询与显示

`claudeFilterActive()` 以 `strings.TrimSpace(filter) != ""` 判定过滤是否生效：全空白查询视为无过滤（可见列表为全部、标题不附 `N of M`、徽标在输入态只显示 `filter`）；仍记录为已保留过滤以便 Esc 清空输入。

空态提示按状态切换：输入激活时 `type to filter · ⏎ keep · esc clear`，保留过滤时 `Esc clear filter · r rescan`，无会话时 `r rescan · esc back`（或保留过滤时 `esc clear filter · r rescan`）。

## 键位与文档

`keymap.go` 在 `claude-*` 组新增：
```go
{ID: "claude-filter", HelpSec: secClaude, ReadmeSec: rmClaude, Keys: "/", ReadmeKeys: "`/`", HintKey: "/", Short: "filter", Long: "filter sessions by name or path (type to filter, Enter keeps, Esc clears)", Usage: true, Ctx: ctxClaude, Bindings: []keyBinding{bindKey(model.claudeStartFilter, "/")}},
```
`claudePage.Hint`：过滤输入中 → `filter-type/filter-backspace/filter-keep/filter-clear`；否则 `claude-move/claude-filter/claude-send/claude-rescan/claude-cancel`。
`claude_picker_filter_test.go` 含过滤匹配、锚点恢复、空白查询、`~` 路径匹配、空态提示、键位与 hint 断言；`UPDATE_README=1 go test ./internal/ui -run TestReadmeKeymapUpToDate` 更新 README。
