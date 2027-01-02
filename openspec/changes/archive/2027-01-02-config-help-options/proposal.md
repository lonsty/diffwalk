# Proposal

## Why

`diffwalk config --help` 与子命令帮助（`config set --help` 等）仍由旧版长段文字转换而来：`--json`、`--jsonl`、`--dry-run` 等选项埋在 `NOTES` 的长段落中，没有 `OPTIONS` 定义列；`config show --help` 会连 `set/unset` 的 `--dry-run` 段落一起倒出来。同仓库 `stats`、`doctor`、`ignore` 已是结构化 `USAGE` + `OPTIONS` + `NOTES`（clap/gh 风格），`config` 组应保持一致并让每个子命令只讲自己。

## What Changes

- `diffwalk config --help` 改为结构化 `usageDoc`：标题、`USAGE`（5 条子命令 synopsis）、`COMMANDS`（5 行摘要，沿用 `configSubSummaries` 单一来源）、`OPTIONS`（`--json`、`--jsonl`、`--dry-run` 及 6 个设置键 `base`/`compare`/`layout`/`theme`/`icons`/`whitespace` 的取值说明）、`NOTES`（各自职责、互斥、只读/原子写保证、`-h/--help` 说明）。
- 子命令 `config path/show/init/set/unset --help`（含 `diffwalk help config <sub>`）改为独立文档，只含自己的 `USAGE`/`OPTIONS`/`NOTES`（path：`--json`/`--jsonl`；show：`--json`/`--jsonl`；init：无选项；set：`--dry-run`/`--json`/`--jsonl`；unset：`--dry-run`/`--json`/`--jsonl`）。
- 渲染在打印时按当前 `COLUMNS` 换行（`configUsage = configDoc().render()`，`configSubDoc` 返回 `usageDoc`）。
- 测试：更新 `help_sections_test.go` 期望加入 `OPTIONS` 与选项键；新增 `config_help_test.go` 校验组与五个子命令帮助分区/选项/无泄漏、COLUMNS 60/80/120 换行、`help config <sub>` 一致；同步 `cli-help` spec。

## Impact

仅 `diffwalk config` 系列帮助的展示结构；`config` 各子命令运行行为、输出/JSON/JSONL、退出码与 flag 解析不变，其它命令组帮助不变。
