# Proposal

## Why

`diffwalk stats --help` 仍由旧版长段文字转换而来：选项全部堆在 `NOTES` 段里（`--by-dir`、`--json`、`--sort` 等与说明段落混排），没有独立的 `OPTIONS` 分区和定义列对齐，读者无法像 `diffwalk comment list --help` 那样先扫一遍参数表。同仓库其余 `comment` 组帮助已是 `USAGE` + `OPTIONS`（`usageDef` 对齐两列）+ `NOTES` 的结构（clap/gh 风格），`stats` 是唯一仍把选项塞进 NOTES 的命令组。

## What Changes

- `statsUsage` 改为结构化 `usageDoc`：标题 `diffwalk stats — read-only size summary of the change set`、USAGE、新增 `OPTIONS` 分区（`--by-dir`/`--by-status`/`--by-file`/`--depth N`/`--path PATTERN`/`--sort KEY`/`--reverse`/`--limit N`/`--offset N`/`--json`/`--jsonl`/`--base REF`/`--head REF`/`--compare MODE`/`--ignore-whitespace`/`--no-ignore-whitespace`，用 `usageDef` 对齐，说明保留原文）、`NOTES` 只留行为说明段落（只读、二进制/未跟踪文件、无变更输出 `no files`）。
- 保持所有选项说明文本与现有帮助一致（只做分区与对齐），输出宽度仍遵循 `COLUMNS` 换行规则与配色。
- 更新 `help_sections_test.go` 中 `stats` 期望加入 `OPTIONS`；补测试断言 `stats --help` 含 `OPTIONS` 与各选项定义行、不含旧版 `NOTES` 里的缩进选项段落，且 `--help` 宽度不超限。
- 更新 README 提及 stats 帮助为结构化分区的说明（如有需要）与 `cli-help` spec。

## Impact

只改 `diffwalk stats --help` 的展示结构（新增 OPTIONS 分区、选项行对齐，NOTES 精简为行为说明）；`stats` 运行行为、flag 解析、`--json` 输出与退出码不变。
