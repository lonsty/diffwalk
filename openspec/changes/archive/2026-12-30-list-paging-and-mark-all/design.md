# Design

## 列表页半页移动

- 新增共享辅助：`func (v viewport) halfRows() int { return max(1, v.listRows()/2) }`（viewport.go）。
- tree：`func (m model) treeHalfPage(k string)`：`delta := m.treeViewport().halfRows()`，k 为向下键（`ctrl+d`/`pgdown`）加 delta，否则减；`m.cursor = clamp(m.cursor+delta, 0, max(0, len(m.rows)-1))`；`m.syncViewport()`。
- repo picker：`repoHalfPage` 用 `repoViewport().halfRows()`，夹紧到 `len(m.rps.rows)-1`，`m.syncRepoViewport()`。
- Claude 会话选择：`claudeHalfPage` 用 `claudeViewport().halfRows()`，夹紧到 `len(m.claudeVisibleSessions())-1`，`m.syncClaudeViewport()`。
- ref picker：`pickerHalfPage(k)`：
  - delta 为 `max(1, m.pickerViewport().listRows()/2)`，方向由键决定。
  - 列 0（分支）：`bcursor = clamp(bcursor±delta, 0, len(visibleBranches)-1)`，清 `wantCommit`，返回 `p.loadCommits(m)`（与 pickerMove 一致）。
  - 列 1（提交）：`ccursor = clamp(ccursor±delta, 0, len(p.commits)-1)`，返回 `m.commitCursorPaged()`（与 pickerMove 一致）。
- keymap（新增条目，Usage true，无 HintKey/Short，不影响页脚）：
  - `tree-half-down` Keys `ctrl+d pgdown`、`tree-half-up` Keys `ctrl+u pgup`，Ctx ctxTree，Bindings 分别 `("ctrl+d","pgdown")`、`("ctrl+u","pgup")`；ReadmeKeys 分别 "`Ctrl+D` / `PgDn`"、"`Ctrl+U` / `PgUp`"。
  - repo/claude/picker 各一对同样形式。
  - Long：`half page down` / `half page up`。

## 全部已审阅（V）

- keymap：`{ID: "tree-review-all", HelpSec: secTree, ReadmeSec: rmTree, Keys: "V", ReadmeKeys: "`V`", Long: "toggle all files reviewed (mark every file, or clear all marks)", Usage: true, Ctx: ctxTree, Bindings: []keyBinding{bindKey(model.treeReviewedAll, "V")}}`。
- `func (m model) treeReviewedAll(k string)`：
  1. `if len(m.files) == 0 { return m, nil }`
  2. `mark := false`；若存在 `!f.Reviewed` 则 `mark = true`。
  3. 遍历 `m.files` 记录 `changed []string` 并设置 `Reviewed = mark`；同时遍历 `m.tree` 将拥有相同路径的 file 节点 `Reviewed = mark`（覆盖 detached 节点）。
  4. `if len(changed) == 0 { return m, nil }`（理论上不会发生，但保证幂等）。
  5. `m.syncReviewed(changed...)`：写入 m.files、Annotate 目录计数、按 changed 刷新指纹并 `persist`。
  6. 若 `m.revFilter != filterAll` 则 `m.rebuild()`；夹紧 cursor 与视口。
  7. `setNotice`：标记时 `"marked " + countNoun(n,"file") + " reviewed"`；取消时 `"cleared " + countNoun(n,"reviewed mark")`（n = len(changed)）。
- 语义：只作用于当前变更集 `m.files`（低关注隐藏文件同样计入，因为标记按变更集持久化）；不影响评论；指纹校验/范围隔离沿用 persist。

## 测试

- `internal/ui/list_paging_test.go`：各列表页半页向下/向上、边界夹紧、视口跟随、不改变标记；ref picker 分支列翻页后提交跟随重载、提交列 `ctrl+d` 触发分页；键位经 `Update` 真实输入路径。
- `internal/ui/tree_review_all_test.go`：V 全部标记（含目录计数与持久化、指纹刷新）、再按 V 清空、已全部审阅时只清空、过滤视图重建与光标夹紧、空树 no-op、状态栏提示文案；重启恢复。
- 更新 `keymap_dispatch_test.go` 的 key 列表加入新键；README 由 `UPDATE_README=1` 生成并补充树段落说明。
