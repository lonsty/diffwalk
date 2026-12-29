# Tasks

## 1. 元数据单遍解析

- [x] 1.1 修改 `internal/ui/comment_meta.go` 的 `parseDiffMeta`：side-by-side 探测保留；unified 解析合并格式探测与产出（不再对每行解析两次），无 unified 行时回退 raw。验证：`go test ./internal/ui -run 'Test.*Meta|Test.*Parse'` 通过。
- [x] 1.2 新增回归测试：unified/side-by-side/raw 三种输入的 `parseDiffMeta` 结果与旧算法参考实现逐字段一致（含 continuation/groupEnd/commentable/quote）。验证：新测试通过。

## 2. 集成校验

- [x] 2.1 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.2 运行 `openspec validate parse-meta-single-pass --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
