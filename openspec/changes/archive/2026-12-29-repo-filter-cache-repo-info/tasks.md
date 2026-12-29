# Tasks

## 1. 仓库过滤缓存

- [x] 1.1 在 `internal/ui/repo_picker.go` 的 `repoPickerState` 增加小写匹配字段缓存，在扫描结果安装/扫描根切换处重建，`repoMatches` 经模型访问缓存（缺失现场回填）。验证：`go test ./internal/ui -run 'Test.*Repo'` 通过。
- [x] 1.2 新增回归测试：过滤结果（大小写、非 ASCII、分组保留）与原 `repoMatches` 结果一致；重扫描/新扫描根后新条目参与过滤；缓存缺失模型过滤正确。验证：新测试通过。

## 2. 集成校验

- [x] 2.1 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.2 运行 `openspec validate repo-filter-cache-repo-info --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
