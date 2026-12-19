# Tasks

## 1. 三类型计数模型（review-comments）

- [x] 1.1 `internal/ui/comment.go`：新增 `commentCounts{Open,Resolved,Outdated}` 与 `countComments`、`rangeCommentCounts`、按新口径的 `fileCommentCounts(path) commentCounts`；`outdated` 归类为 outdated（含已解决），非 outdated 的 resolved 归为 resolved，其余为 open；删除/替换旧口径函数 `unresolvedCommentCount`、`activeUnresolvedCount`、`outdatedUnresolvedCount`、`fileOutdatedCount`、`skippedCommentCounts` 的旧逻辑并同步调用方（导出/发送/`noActiveNotice`/`claude_sessions.go`）。验证：新增 `TestCommentThreeTypeCountsRangeAndFile` 断言恒等式与各类型数。
- [x] 1.2 `internal/ui/comment.go`：导出/发送跳过统计与无评论提示改用三类型口径（`(M resolved, K outdated skipped)` 不重叠、`no open comments (K outdated) to export/send`）；`formatCommentCounts` 共享格式（全 open 时 `N comments`，否则 `N comments (X open, Y resolved, Z outdated)` 零项省略）。验证：更新 `outdated_test.go`/`editor_test.go`/`comment_export_test.go` 断言。

## 2. 展示位置与口径统一

- [x] 2.1 `internal/ui/tree.go`：`fileStatusZone` 评论分数用非 outdated resolved 作分子、评论总数作分母；`!N` 使用文件 outdated 总数（含已解决 outdated）；验证：更新 `chrome_test.go` 并新增含已解决 outdated 的文件行断言。
- [x] 2.2 `internal/ui/pagespec.go`：diff 页 `Tail` 改为当前文件三类型计数（当前文件无评论不显示）；tree 页 `Title` 追加范围三类型汇总（零项省略）。验证：`pagespec_test.go` 新增 tree 标题范围汇总与 diff 页脚当前文件断言，修改原有 `TestFooterShowsOutdatedCount`。
- [x] 2.3 `internal/ui/comment.go` / `internal/ui/pagespec.go`：`!N`、diff 页 `K outdated`、模式标签 `i/n` 均等于 outdated 总数；更新 `outdated_test.go` 与 `outdated_mode_ux_test.go` 对 `!N`、页脚、模式计数的期望。

## 3. outdated 模式推进与提示语精简

- [x] 3.1 `internal/ui/comment.go`：`x` 不再调用 `finishOutdatedAction`，只 toggle resolved 并留在当前条（清除预挂载、不写 notice、重建显示）；`finishOutdatedAction` 仅由挂载与删除调用，删除传空 notice；`s`/`S`、`Esc`、`x` 不写提示；挂载成功保留 `reattached cX to new N`。验证：更新 `outdated_mode_ux_test.go`/`outdated_test.go`/`reattach_mouse_test.go` 并新增 `TestOutdatedModeResolveStaysOnCurrent`、删除/退出无 notice 断言。
- [x] 3.2 `internal/ui/diff.go`、`internal/ui/tree.go`、`internal/ui/quickpick.go`、`internal/ui/model.go`：移除结果立即可见/预期行为的成功与取消提示（`comment saved`、`comment removed`、`comment deleted`、`comment resolved`、`comment reopened`、`comment cancelled`、`all comments folded/unfolded`、`compare: ...`、`quick pick: ...`）；保留错误/拒绝、外部副作用、`review invalidated`、`N comment(s) outdated`、`reattached`。验证：更新所有断言这些提示的测试为断言界面结果或 notice 为空。

## 4. 未跟踪文件独立状态

- [x] 4.1 `internal/diff/diff.go`：新增 `Untracked Status = '?'`；`internal/git/git.go` `ListChanged` 未跟踪条目设 `Status: diff.Untracked`。验证：更新 `git_test.go` 未跟踪断言，新增 `ListChanged` 区分 `Untracked` 与 `Added`。
- [x] 4.2 `internal/ui/style.go`：`Theme` 新增 `Untracked` 字段并为 dark/light 设置区别于 `Accent`/`Added` 的颜色；`statusColor` 支持 `'?'`；`render.go` `statOf`、`tree.go` `renderRow` 名称色与状态色使用 `Untracked`；`cmd/diffwalk/main.go` `--debug-diff` 输出 `?`。验证：新增 `TestUntrackedStatusDisplay` 断言 tree 字母/颜色与 diff 标题 `? path`、颜色不是 `Accent`/`Added`。

## 5. 文档与集成验证

- [x] 5.1 `internal/ui/help.go`、`cmd/diffwalk/main.go` 帮助、`README.md`：更新状态字母（含 `?` 未跟踪）、评论三类型计数、diff 页脚当前文件计数、tree 标题汇总、outdated 模式 `x` 不跳转与提示语规则。验证：`go test ./internal/ui` 与文档一致。
- [x] 5.2 运行 `gofmt -l .`（无输出）、`go vet ./...`、`go vet -tags preview ./...`、`go test ./...`；用 `go build -tags preview` 在 `diffwalk-demo/scheduler` 验证 tree 标题汇总、diff 页脚当前文件计数、`!N`/`K outdated`/模式计数一致、`x` 留在当前条、未跟踪条目显示 `?` 与独立颜色、状态栏提示精简。验证：全部命令通过且预览符合 specs。
