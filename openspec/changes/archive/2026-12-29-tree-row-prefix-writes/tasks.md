# Tasks

## 1. 行渲染直写

- [x] 1.1 `internal/ui/tree.go`：状态字母空格常量、目录行 `addBoldColored`/`addColored` 直写、`appendStatusTokens` 构造宽度已知的固定 token、`renderRow` 名称宽度走 `widthOfSimple` 与 `diffBar` 直写 builder。
- [x] 1.2 `internal/ui/style.go`：新增 `addBoldColored`（如需要）与 `diffBar` 直写 helper。
- [x] 1.3 保留 `diffBar`/`fileStatusZone` 等旧函数供测试/其它调用者。

## 2. 回归测试与校验

- [x] 2.1 参考对照测试（`refRenderRowZoneWidth`）覆盖新路径逐字节一致；benchmark 对比。
- [x] 2.2 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.3 运行 `openspec validate tree-row-prefix-writes --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
