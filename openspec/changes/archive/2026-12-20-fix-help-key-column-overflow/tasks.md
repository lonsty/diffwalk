# Tasks

## 1. 实现

- [x] 1.1 在 `internal/ui/keymap.go` 增加 `helpKeyWidth()`（max(15, 最宽 Keys)），`helpRow` 与 `KeymapUsageText` 使用它；更新 `help_search_test.go` 的列断言并新增 `shift+↓ shift+↑` 行描述不粘连测试
- [x] 1.2 运行 `gofmt -l .`、`go vet ./...`、`go test ./...` 确认无回归

## Workflow follow-up

- 按 `solo-project-workflow` 执行 `/code-review`、修复发现并重跑 CI。
- 归档 `fix-help-key-column-overflow` 后 squash 合并到 master 并清理 worktree。
