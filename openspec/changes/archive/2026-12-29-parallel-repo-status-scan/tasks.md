# Tasks

## 1. 并发状态汇总

- [x] 1.1 在 `internal/ui/repo_picker.go` 的 `scanRepos` 中并发调用 `git.StatusSummary`（并发上限 8），按发现顺序写入预分配切片。验证：`go test ./internal/ui -run 'Test.*Repo|Test.*Scan'` 通过。
- [x] 1.2 新增回归测试：多仓库（含读取失败仓库）扫描结果顺序与串行发现顺序一致、失败仓库 Err=true、其余正常；并发下 race 测试通过。验证：新测试通过。

## 2. 集成校验

- [x] 2.1 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.2 运行 `openspec validate parallel-repo-status-scan --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
