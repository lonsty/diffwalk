# Tasks

## 1. 清理重复 stripANSI 测宽

- [x] 1.1 将 `internal/ui/comment_card.go` 与 `internal/ui/layout.go` 中的 `vw(stripANSI(x))` 替换为直接 `vw(x)` 并简化 `layout.go` 分支；结果宽度与渲染输出不变。验证：`go test ./internal/ui` 相关通过。
- [x] 1.2 新增回归测试：带 SGR 文本的 `vw(stripANSI)` 与 `vw` 等价（覆盖 ASCII/中文/盒字符）；`commentBoxTop`/`dashedBoxTop` 宽度与之前一致；layout 页眉宽度判定一致。验证：新测试通过。

## 2. 集成校验

- [x] 2.1 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.2 运行 `openspec validate render-width-no-stripansi --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
