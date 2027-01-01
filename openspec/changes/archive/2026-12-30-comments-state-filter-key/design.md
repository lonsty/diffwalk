# Design

## 决策

- `internal/ui/comments_page.go`：`commentsStateFilterKey` 增加 `f` 分支：
  `if m.commentsPage.stateFilter == commentsFilterAll { = commentsFilterUnresolved } else { = commentsFilterAll }`，
  `syncCommentsViewport()` 后返回；keymap 条目 `comments-unresolved-filter`（Keys "f"，
  Long "toggle showing only unresolved (open + outdated) comments vs all"）。
  dispatch 测试 ctxComments 键集补 `f`。
- `cmd/diffwalk/comment.go`：`cmdExport` bool flag 增加 `exclude-outdated`；
  `--status outdated` + `--exclude-outdated` 互斥 exit 2；在选择过滤阶段：
  `exportSelection` 后对 selected 移除 outdated（`known && outdated[path][id]`；
  known=false 时视为无法排除——按既有模式报错？规则：known=false（显式 --scope）
  且指定 `--exclude-outdated` 时报错 exit 1（与 --status 依赖 outdated 的既有行为一致））。
- 导出路径（text/json/--diff/--jsonl）都走同一 selected，自动一致。
- completion：comment export 加 `--exclude-outdated`。
- README：comments overview 键位表、comment CLI export 说明。
