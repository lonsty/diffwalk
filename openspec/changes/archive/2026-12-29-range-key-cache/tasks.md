# Tasks

## 1. rangeKey 缓存

- [x] 1.1 在 `internal/ui/model.go` 的 `rangeKey()` 增加输入键控缓存（repo 指针、compare、base/head、headBranch），命中直接返回缓存，未命中计算并回填；`m.repo == nil` 行为保持。验证：`go test ./internal/ui -run 'Test.*Range|Test.*MR'` 通过。
- [x] 1.2 新增回归测试：重复调用 `rangeKey` / 渲染 `View` / 持久化不增加 `rev-parse` 进程数；切换 base/head/compare/headBranch 后缓存失效并返回新键，结果与 `reviewIdentity` 直接计算一致。验证：新测试通过。

## 2. 集成校验

- [x] 2.1 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.2 运行 `openspec validate range-key-cache --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
