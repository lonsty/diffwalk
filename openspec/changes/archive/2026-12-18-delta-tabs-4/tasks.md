# Tasks

## 1. 实现与测试

- [x] 1.1 `internal/ui/diff.go`：`deltaArgs` 固定参数加入 `--tabs 4`；验证 `go test ./internal/ui -run TestDeltaArgs` 通过。
- [x] 1.2 `internal/ui/hover_test.go`：在 delta 参数测试中断言 `deltaArgs` 包含 `--tabs 4`（所有宽度/主题分支一致）；验证 `go test ./internal/ui -run TestDelta` 通过。
- [x] 1.3 文档：`README.md` 的 diff 渲染说明补充 tab 缩进按 4 空格展开；验证 `go test ./...` 通过。

## 2. 集成验证

- [x] 2.1 运行 `gofmt -l .`（无输出）、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...` 全部通过；并用 preview 渲染含 tab 缩进的 diff 确认缩进为 4 空格。
