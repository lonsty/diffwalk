# Proposal

## Why

评论领域逻辑（`Comment` 模型、行锚点、三类型计数与格式化、outdated 判定、导出 Markdown 格式）散落在 `internal/ui/comment.go` 里，与 bubbletea 渲染和 `model` 耦合。任何计数或导出规则的调整都要在 UI 包内搜索，且无法在不依赖终端 UI 的情况下单独测试和维护；这是把 `ui` 重组成按 feature 聚合单元的第一步，必须先把纯领域逻辑下沉为无 UI 依赖的包。

## What Changes

- 新增 `internal/comment` 领域包（不依赖 bubbletea/lipgloss）：`Comment` 模型、`AnchorKey`、评论 ID 校验与编号、`NormalizeQuote`、行标签（`LocationShort`/`OutdatedLocationLabel`）、三类型计数 `Counts`/`Count`/`FormatCounts`、`ComputeOutdated`/`NewlyOutdated`、导出 Markdown `Format`。
- `internal/ui` 只保留类型别名（`Comment = comment.Comment`、`commentCounts = comment.Counts`）与调用适配，删除重复实现；`internal/ui` 之外没有行为变化。
- 测试：领域逻辑的纯测试搬到 `internal/comment`（`comment_test.go`、`outdated_test.go`、`export_test.go`），原有 UI 测试继续覆盖界面表现。
- 新增架构约束：`internal/comment` 不得导入终端 UI 依赖（bubbletea/lipgloss/ansi），由 `internal/comment` 的测试或 `go list` 校验保证。

## Capabilities

### New Capabilities

- `comment-domain`: 评论领域模型的纯逻辑契约：行锚点、评论 ID 规则、三类型计数与格式化、outdated 推导、导出 Markdown 格式，要求这些逻辑不依赖终端界面。

### Modified Capabilities

- `review-comments`: 补充评论领域逻辑与界面解耦的约束，不改任何用户可见行为。

## Impact

- 新增 `internal/comment`（模型、计数、outdated、导出、及其单测）。
- `internal/ui/comment.go`、`store.go`、`diff.go`、`model.go`、`pagespec.go` 中的相关实现改为调用领域包。
- 不改 CLI、键位、界面文案、持久化格式与用户可见行为。
