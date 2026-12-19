# Tasks

## 1. 领域包与单测

- [x] 1.1 新建 `internal/comment/comment.go`：`Comment` 模型、`AnchorKey`、`ValidID`/`IDNum`、`NormalizeQuote`、`Line`、`LocationShort`、`OutdatedLocationLabel`、`Counts`/`Count`/`FormatCounts`
- [x] 1.2 新建 `internal/comment/outdated.go`：`ComputeOutdated`、`NewlyOutdated`（从 `internal/ui/comment.go` 迁移）
- [x] 1.3 新建 `internal/comment/export.go`：`Format`（从 `internal/ui/comment.go` 的 `formatComments` 迁移）
- [x] 1.4 新建 `internal/comment/comment_test.go`、`outdated_test.go`、`export_test.go`：覆盖三类型计数与格式化、outdated 推导、导出格式、ID 规则；并加依赖检查测试断言不依赖 bubbletea/lipgloss/ansi

## 2. ui 侧迁移

- [x] 2.1 `internal/ui/comment.go`、`store.go`、`diff.go`、`model.go`、`pagespec.go`：删除重复实现，改为调用 `internal/comment`（保留 `Comment`/`commentCounts` 别名与 `anchorKey` 委托）
- [x] 2.2 更新 `internal/ui` 中引用被移动函数的测试（`comment_counts_test.go`、`comment_export_test.go`、`outdated_test.go` 等），删除已被领域测试替代的重复断言
- [x] 2.3 验证：`gofmt -l .` 无输出、`go vet ./...`、`go vet -tags preview ./...`、`go test ./...` 全部通过，`go test -tags preview ./...` 通过

## 3. 规格与收尾

- [x] 3.1 同步 delta specs 到主 specs 并归档本 change
- [x] 3.2 squash 合入 master、推送、清理 worktree/分支，并重新构建安装的二进制
