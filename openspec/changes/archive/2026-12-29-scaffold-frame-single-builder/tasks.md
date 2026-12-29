# Tasks

## 1. 单 Builder 帧装配

- [x] 1.1 在 `internal/ui/layout.go` 将 `scaffoldLines` 结尾的 `+` 拼接与 `strings.Join` 改为预分配 `strings.Builder` 逐段写入（页眉、规则、逐行 body、规则、页脚）。
- [x] 1.2 保持 `scaffold(body string)` 委托兼容，输出逐字节一致。

## 2. 回归测试与校验

- [x] 2.1 新增 `internal/ui/scaffold_frame_builder_test.go`：对照参考拼接实现对多组 lines（窄宽、嵌入换行、bodyH=1）断言输出一致。
- [x] 2.2 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过；记录 `BenchmarkTreeView` 前后对比。
- [x] 2.3 运行 `openspec validate scaffold-frame-single-builder --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
