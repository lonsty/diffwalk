# Proposal

## Why

diff 页中原始代码的 tab 缩进被 delta 默认展开为 8 个空格，相比常见的 4 空格缩进观感过宽，导致多层缩进代码在窄终端下更容易折行、可读性下降。

## What Changes

- 调用 delta 时显式传入 `--tabs 4`，把原始 diff 中的 tab 统一展开为 4 个空格，使 diff 页缩进与常见 Go/多数项目 4 空格风格一致；不改变其他 delta 参数，也不改变 diff 解析/评论锚点逻辑。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `diff-viewer`: delta 渲染参数新增固定 `--tabs 4`，保证 tab 缩进展开宽度为 4。

## Impact

- 代码：`internal/ui/diff.go` 的 `deltaArgs` 增加 `--tabs 4`；`internal/ui/hover_test.go` 补充 delta 参数断言；`README.md` 说明 diff 渲染使用 4 空格 tab 展开。
- 兼容性：无持久化变化；行号解析基于 `⋮`/`│` 分隔符，tab 展开只影响代码文本列，不改变评论锚定或行号格式。
- 测试：断言 `deltaArgs` 始终包含 `--tabs 4`。
