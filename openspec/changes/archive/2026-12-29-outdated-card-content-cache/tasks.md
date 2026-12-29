# Tasks

## 1. 卡片缓存

- [x] 1.1 在 `internal/ui/comment_card.go`/`comment_outdated.go` 增加共享指针 `outdatedCardCache`（New/NewRepoPicker 初始化）与 key 构造；`reattachInfoCardLines`/`preAttachCardLines` 查/存缓存，无缓存时回退。验证：`go test ./internal/ui -run 'Test.*Outdated|Test.*Reattach|Test.*PreAttach'` 通过。
- [x] 1.2 新增回归测试：重复调用与高度/渲染一致；切换 reattachID（位置序号）、resolved、宽度、内容、Icons、theme 后结果更新正确；输出与新算一致。验证：新测试通过。

## 2. 集成校验

- [x] 2.1 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.2 运行 `openspec validate outdated-card-content-cache --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
