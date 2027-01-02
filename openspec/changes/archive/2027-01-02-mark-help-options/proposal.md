# Proposal

## Why

`diffwalk mark --help` 与子命令帮助（`mark list --help` 等）仍由旧版长段文字转换而来：所有 flag 埋在 `NOTES` 段落中，没有 `OPTIONS` 定义列；`mark clear --help` 会把 `list`、`add` 等整段说明一起倒出来。同仓库 `stats`、`doctor`、`ignore`、`config` 已是结构化 `USAGE` + `OPTIONS` + `NOTES`（clap/gh 风格），`mark` 组应保持一致并让每个子命令只讲自己。

## What Changes

- `diffwalk mark --help` 改为结构化 `usageDoc`：标题、`USAGE`（list/add/remove/clear/prune 的 synopsis）、`COMMANDS`（5 行摘要，沿用 `markSubSummaries` 单一来源）、`OPTIONS`（`--json`、`--jsonl`、`--dry-run`、`--path`、`--sort`、`--limit`、`--offset` 及 `--base`/`--head`/`--compare` 等公共 flag）、`NOTES`（存储模型、各自职责、互斥、`-h/--help` 说明）。
- 子命令 `mark list/add/remove/clear/prune --help`（含 `diffwalk help mark <sub>`）改为独立文档，只含自己的 `USAGE`/`OPTIONS`/`NOTES`（list：limit/stale/scope 等全部选项；add/remove：`--all`/`--path`/`--stdin`/`--null`/`--dry-run`/`--json`；clear/prune：`--dry-run`/`--json` 及比较选项）。
- 渲染在打印时按当前 `COLUMNS` 换行（`markUsage = markDoc().render()`，`markSubDoc` 返回 `usageDoc`）。
- 测试：更新 `help_sections_test.go` 期望加入 `OPTIONS`；新增 `mark_help_test.go` 校验组与五个子命令帮助分区/选项/无泄漏、COLUMNS 60/80/120 换行、`help mark <sub>` 一致；同步 `cli-help` spec。

## Capabilities

### New Capabilities

### Modified Capabilities

- `cli-help`: 新增 mark 组及各子命令结构化帮助分区要求。

## Impact

仅 `diffwalk mark` 系列帮助的展示结构；`mark` 各子命令运行行为、输出/JSON/JSONL、退出码与 flag 解析不变，其它命令组帮助不变。
