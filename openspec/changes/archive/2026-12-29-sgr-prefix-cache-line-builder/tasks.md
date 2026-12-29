# Tasks

## 1. 缓存前景 SGR 前缀

- [x] 1.1 在 `internal/ui/style.go` 增加只读前景/背景前缀缓存，init 期从 `themes` 与 `monoTheme` 的所有颜色字段预填充；`sgrFgOpen` 与 `sgrBgOpenSeq` 先查缓存，未命中按原逻辑计算。验证：`go test ./internal/ui -run 'TestTheme|TestVW'` 通过。
- [x] 1.2 为 `lineBuilder` 增加 `addColored(c, s)`，直接写缓存前缀 + 原文 + `"\033[39m"`，宽度按 `widthOf(s)` 累加；无前缀时等价 `add(s)`。

## 2. 替换热点调用点

- [x] 2.1 将 `renderRow`（`internal/ui/tree.go`）、`renderRepoRow`（`internal/ui/repo_picker.go`）、`renderClaudeRow`（`internal/ui/claude_sessions.go`）中参数为未样式化文本的 `b.add(fg(...))` 改为 `b.addColored(...)`；输出保持字节等价。

## 3. 回归测试与校验

- [x] 3.1 新增 `internal/ui/sgr_prefix_cache_test.go`：对照旧路径 `add(fg(c, s))` 验证 dark/light/mono 主题色、256 色、`#rrggbb`、空串、非法色的输出与 `Width()` 完全一致；覆盖 PUA 图标、CJK、组合字符、emoji。
- [x] 3.2 运行项目 CI 等价检查：`test -z "$(gofmt -l .)"`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 全部通过；记录 `BenchmarkTreeView` 前后对比。
- [x] 3.3 运行 `openspec validate sgr-prefix-cache-line-builder --strict` 通过。

## Workflow follow-up

- 按个人仓库流程在独立 worktree 中实现、跑 `/code-review`、更新归档并 squash 到 master。
