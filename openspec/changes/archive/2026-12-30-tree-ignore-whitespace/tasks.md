# Tasks

- [x] 1. keymap 新增 `tree-ignore-whitespace`（W / ctxTree）。
- [x] 2. `model.go` reloadResult/reloadInput 增加 hiddenWhitespace 计数并在 `applyReloadResult` 赋给 model；`tree.go` 新增 `treeIgnoreWhitespace` 与空态文案。
- [x] 3. `pagespec.go` 树页标题追加 `[ignore-ws]` badge、hint 加 `tree-ignore-whitespace`。
- [x] 4. README（Reviewing 段落 + keymap 块刷新）与 spec 同步；更新 `keymap_dispatch_test.go` ctxTree 列表。
- [x] 5. 新增 `internal/ui/tree_ignore_whitespace_test.go`，跑 gates、code review、修发现、同步 spec 归档交付。
