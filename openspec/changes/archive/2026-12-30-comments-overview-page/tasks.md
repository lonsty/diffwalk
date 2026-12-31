# Tasks

## 1. 实现

- [x] 1.1 `internal/ui/comments_page.go`：`commentsState`、`commentRows`/`commentsVisible`、打开/关闭、移动/半页/首尾、过滤、`Enter` 跳转、`x`/`d`、鼠标、渲染 `renderCommentRow`/`viewComments`、页面声明 `commentsPage`。
- [x] 1.2 `internal/ui/keymap.go`：新增 `secComments`/`rmComments`/`ctxComments` 与全部键位条目；`tree-comments` 打开键（`ctxTree`）。
- [x] 1.3 `internal/ui/model.go`/`pagespec.go`/`back.go`/`textinput.go`/`modal.go`（如需）/`diff.go` 接入 `pageComments`、视口同步、`diffLoadedMsg` 落地定位、确认删除分支。
- [x] 1.4 README 键位块（生成）与说明段落更新。

## 2. 测试与校验

- [x] 2.1 `internal/ui/comments_page_test.go`：列出/空态/过滤高亮/无匹配/导航/鼠标/跳转（含文件缺失）/x/d/y/Y/返回。
- [x] 2.2 更新 `keymap_dispatch_test.go`、`hint_builder_test.go`、`keymap_single_source_test.go`、`pagespec_test.go`、`render_hot_path_test.go` 等对 page 列表的枚举。
- [x] 2.3 CI 等价检查 + `openspec validate comments-overview-page --strict`。

## Workflow follow-up

- worktree → `/code-review` medium → 修正 → spec 同步/归档 → squash push → 清理。
