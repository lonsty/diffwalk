# Tasks

## 1. 单遍扫描

- [x] 1.1 重写 `internal/ui/style.go` 的 `widthOf` 为单遍字节驱动循环：保留 ASCII 8 字节块快路径；文本状态高字节用 `utf8.DecodeRuneInString` 解码后按原分类计数；ESC/CSI 状态按字节推进。
- [x] 1.2 移除 `widthOfASCII`（被单遍 `widthOf` 吸收），同步更新引用它的测试，保持 `widthOf` 签名与调用方不变。

## 2. 回归测试与校验

- [x] 2.1 新增测试对照旧 rune 参考实现覆盖 ASCII、SGR、0x7f、控制字节、CSI、ESC 后多字节 rune、非法 UTF-8、PUA、组合字符、emoji、块边界长度。
- [x] 2.2 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过；记录 `BenchmarkTreeView` 与 `BenchmarkWidthOfASCII` 前后对比。
- [x] 2.3 运行 `openspec validate width-single-pass-scan --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
