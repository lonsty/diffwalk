# Proposal

## Why

header 两个 ref chip 之间用 `→` 分隔，容易被读成合并方向（base 合进 head），而 diffwalk 实际表达的是 git 的两端比较（`git diff base head`）。`..` / `...` 是 git 的范围记号，与比较模式直接对应。

## What Changes

- `b ‹base› → h ‹head›` 改为 `b ‹base› .. h ‹head›`；three-dot 模式改为 `b ‹base› ... h ‹head›`。
- chip 命中区间按分隔符实际宽度计算（两字符与三字符不同）。
- 同步清理残留的 source/target 术语：规格场景名、术语文案（git-change-list、terminal-ui）、demo 与注释中的残留比较端描述；评论作者来源（source=human/claude）、数据库列、marketplace `source`、忽略目录 `target` 等无关用法保持不变。

## Capabilities

### New Capabilities

无。

### Modified Capabilities

- `terminal-ui`: chip 分隔符改为与比较模式对应的 `..` / `...`。

## Impact

- `internal/ui/layout.go`（`chipSeparator`、`refChipZones`、`headerChips`）、测试、README、规格与 demo README。
