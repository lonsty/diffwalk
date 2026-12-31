# Design

- `internal/ui/comment_export.go`：
  - 新增 `exportCommentsFor(ids map[string]map[string]bool, includeResolved bool) map[string]map[string]Comment`（或变体），从 `m.comments` 中按可见 id 集合挑选；`exportTextWith(sel)` 用 `comment.FormatWithOptions(..., comment.FormatOptions{IncludeResolved: includeResolved})`。无可见集时保持原 `exportText()` 行为。
  - `commentsVisibleExport() (comments map[string]map[string]Comment, ok bool)`：若 `!m.commentFilterActive() && m.commentsPage.stateFilter == commentsFilterAll` 返回 `nil,false`（走原路径）；否则收集 `commentsVisible()` 的 `(path, id)`。
  - `exportComments()` 与 `openClaudePicker()`：当在评论概览页且过滤生效时使用过滤后集合（允许 resolved/outdated 进入导出并在需要时 `IncludeResolved`）；`exportText()` 仍返回原全量文本供 diff/树页使用；新增 `exportTextFiltered()` 或让 `exportText()` 依据当前页判断（在评论页且有过滤时过滤）。
  - 概览页 `y` 无可见评论：提示 `no visible comments to export`；`Y` 无可见评论：`no visible comments to send`。
  - 导出提示：过滤生效时 `exported N comments (filtered)`（单复数正确），否则沿用原提示。
- `internal/ui/claude_sessions.go`：`openClaudePicker` 在评论概览页且过滤生效时按可见评论判断是否进入 picker（不要求 open 计数 >0），发送使用同一过滤文本（`updateClaudePicker` 发送路径里调用 m.exportText() 的地方改为取当前页合适的文本：在发送命令闭包前计算并存入 `s.text`？检查现有结构，`claudePickerSend` 用 `m.exportText()`；改为使用 `m.exportTextForCurrentPage()`）。
- 测试：`internal/ui/comments_export_filter_test.go`：带 `/` 查询仅导出匹配评论；状态过滤 open/resolved/unresolved 时导出集合正确（resolved 需 `IncludeResolved` 渲染）；无过滤时导出字节与之前一致；`Y` 在过滤下进入 picker 且发送文本为过滤集合；无可见评论时提示；CLI 不受影响。
