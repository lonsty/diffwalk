# Proposal

## Why

`diffwalk bookmark --help` 与子命令帮助（`bookmark checks --help` 等）仍由旧版长段文字转换而来：flag 埋在 `NOTES` 段落中，没有 `OPTIONS` 定义列；`bookmark prune --help` 会把 `list`、`add` 等整段说明一起倒出来。同仓库 `comment`、`mark`、`ignore`、`config`、`stats`、`doctor` 已是结构化 `USAGE` + `OPTIONS` + `NOTES`（clap/gh 风格），`bookmark` 组应保持一致并让每个子命令只讲自己。

## What Changes

- `diffwalk bookmark --help` 改为结构化 `usageDoc`：标题、`USAGE`（list/add/remove/clear/checks/prune 的 synopsis）、`COMMANDS`（6 行摘要，沿用 `bookmarkSubSummaries` 单一来源）、`OPTIONS`、`NOTES`。
- 子命令 `bookmark list/add/remove/clear/checks/prune --help`（含 `diffwalk help bookmark <sub>`）改为独立文档，只含自己的 `USAGE`/`OPTIONS`/`NOTES`。
- 渲染在打印时按当前 `COLUMNS` 换行（`bookmarkUsage = bookmarkDoc().render()`，`bookmarkSubDoc` 返回 `usageDoc`）。
- 测试：更新 `help_sections_test.go` 期望加入 `OPTIONS`；新增 `bookmark_help_test.go` 校验组与六个子命令帮助分区/选项/无泄漏、COLUMNS 60/80/120 换行、`help bookmark <sub>` 一致；同步 `cli-help` spec。

## Capabilities

### New Capabilities

### Modified Capabilities

- `cli-help`: 新增 bookmark 组及各子命令结构化帮助分区要求。

## Impact

仅 `diffwalk bookmark` 系列帮助的展示结构；`bookmark` 各子命令运行行为、输出/JSON/JSONL、退出码与 flag 解析不变，其它命令组帮助不变。
