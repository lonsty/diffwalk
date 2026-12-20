# Tasks

## 1. 实现

- [x] 1.1 在 `internal/ui/repo_picker.go` 增加过滤后的可见仓库计数并更新 `repoPickerPage.Title`（过滤时 `matched/total repos`），在 `filteredRepoNodes` 重算目录 `RepoCnt`；更新/新增 `repo_picker_test.go` 断言过滤后标题与目录计数
- [x] 1.2 运行 `gofmt -l .`、`go vet ./...`、`go test ./...` 并修复回归

## Workflow follow-up

- 按 `solo-project-workflow` 执行 `/code-review`、修复发现并重跑 CI。
- 归档 `repo-picker-filtered-count` 后 squash 合并到 master 并清理 worktree。
