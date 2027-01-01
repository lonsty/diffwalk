# Tasks

- [x] 1. 新增 `cmd/diffwalk/whitespace.go`：`envIgnoreWhitespace` 与 `cliIgnoreWhitespace(pf)`。
- [x] 2. `stats`：注册两个标志、互斥/环境默认、`statsChangedFiles` 传 ignoreWS、`statsResult.IgnoreWhitespace`、usage。
- [x] 3. `mark list`：注册两个标志、`--stale`/`--scope` 拒绝、`changedFilesForSpec` 参数、`markListResult.IgnoreWhitespace`、usage。
- [x] 4. `comment review`：注册两个标志、`changedFilesForSpec` 传参、outdated 完整推导、`--check` 隐藏文件评论仍 pending、`reviewResult`/`reviewHeaderLineJSON.IgnoreWhitespace`、usage。
- [x] 5. completion（bash/zsh/fish）与 README 同步。
- [x] 6. 新增测试 `cmd/diffwalk/ignore_whitespace_view_test.go` 并跑 gates、code review、修发现、同步 spec 归档交付。
