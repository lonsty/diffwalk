# Tasks

- [x] 1. keymap 新增 `comments-reload`（r / ctxComments）并更新 `comments-filter` 文案；pagespec `commentsPage.Status` 支持 `reloading…`，Hint 加 `r reload`。
- [x] 2. comments_page.go：`commentsReload`、reloadMsg 后保留概览选中/过滤/排序（`syncCommentsViewportKeepSelection`）。
- [x] 3. 过滤匹配扩展到回复正文与回复作者（`commentRowMatchesTerms`/helper）。
- [x] 4. README 概览段与 keymap 块同步（`UPDATE_README=1`）。
- [x] 5. 新增 `internal/ui/comments_overview_reload_test.go` 并跑 gates、code review、修发现、同步 spec 归档交付。
