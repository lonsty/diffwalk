# Tasks

## 1. 忽略规则预编译

- [x] 1.1 在 `internal/diff/ignore.go` 为 `ignoreRule.segs` 增加预编译段（literal/前后缀通配/`**`/通用 glob），`matchSegs` 用预编译快速匹配；`**` 与非法模式保持原语义。验证：`go test ./internal/diff -run 'Test.*Ignore'` 通过。
- [x] 1.2 新增回归测试：对大量生成/边界模式（`*.sum`、`*_test.go`、`*`、`a*b`、`?`、`[ab]`、转义、`**`）对比 `IgnoreRules.Match` 与参考 `path.Match` 实现结果一致。验证：新测试通过。

## 2. 集成校验

- [x] 2.1 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过。
- [x] 2.2 运行 `openspec validate ignore-match-precompile --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
