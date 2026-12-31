# Tasks

- [ ] 1. 新增 `queryTerms`/`matchesQueryTerms`/`queryMatchSpans`（`internal/ui/filter_highlight.go`）并加单测 `filter_terms_test.go`。
- [ ] 2. 评论总览 `commentRowMatches` 改多词 AND；树 `rebuild` 路径过滤改多词 AND；高亮调用换 `queryMatchSpans`。
- [ ] 3. 新增 `comments_multiterm_test.go`，`tree_filter_test.go` 增加多词回归；更新 README 与 spec delta。
- [ ] 4. 运行 gates、code review、修复发现，同步 spec（`terminal-ui`）并归档交付。
