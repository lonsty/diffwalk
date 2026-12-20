# Design

## Context

`highlightLine` 在 `internal/ui/diff.go` 中以 `m.theme.Search`/`SearchCurrent` 拼装 `\033[48;5;...m` 与 `\033[49m`。其他颜色路径（`fg`、`bgc`、`applyBg`）都通过 `sgrBgOpenSeq`/`sgrFgOpen` 对空颜色返回空串，只有搜索高亮绕过。

## Goals / Non-Goals

- 目标：空背景色时不产生任何 SGR；有颜色时行为不变。
- 非目标：不改变搜索高亮配色；不改动 `withHover`/`applyBg`。

## Decisions

- 在 `highlightLine` 中先用 `sgrBgOpenSeq(color)` 取打开序列；为空则直接返回原始行（保留 delta 行着色原样），不再进入插入逻辑。关闭仍用 `\033[49m`（只在打开过时输出）。

## Risks / Trade-offs

- 单色模式下搜索不再有视觉高亮，但光标仍跳到匹配行、尾部显示 `i/n`，符合 NO_COLOR 规范。
