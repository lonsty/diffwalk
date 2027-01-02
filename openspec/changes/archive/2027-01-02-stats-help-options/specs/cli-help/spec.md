# Spec Delta

## ADDED Requirements

### Requirement: stats 帮助结构化分区
`diffwalk stats --help`（含 `diffwalk help stats`）SHALL 使用标题行、`USAGE`、`OPTIONS` 与 `NOTES` 的结构化布局，`OPTIONS` 以对齐定义行列出 stats 的全部选项，`NOTES` 只保留行为说明（只读、二进制/未跟踪文件计 0 行、无变更输出 `no files`）。输出 MUST 按 `COLUMNS` 换行且不超宽，`diffwalk help stats` MUST 与 `diffwalk stats --help` 一致，stats 运行行为与 flag 解析 MUST 不变。

#### Scenario: stats --help 分区
- **WHEN** 用户运行 `diffwalk stats --help` 或 `diffwalk help stats`
- **THEN** 输出含标题行、`USAGE`、`OPTIONS`、`NOTES`；`OPTIONS` 下逐行列出 `--json`、`--jsonl`、`--by-dir`、`--by-status`、`--by-file`、`--depth N`、`--path PATTERN`、`--sort KEY`、`--reverse`、`--limit N`、`--offset N`、`--base REF`、`--head REF`、`--compare MODE`、`--ignore-whitespace`、`--no-ignore-whitespace`，`NOTES` 中不再出现旧的缩进选项行

#### Scenario: 换行与配色不变
- **WHEN** 在 `COLUMNS=80` 或彩色终端运行 `diffwalk stats --help`
- **THEN** 所有行显示宽度不超过宽度限制，标题/分区标题/定义键列沿用既有加粗青色样式，去除 ANSI 后与纯文本一致

#### Scenario: stats 行为不变
- **WHEN** 用户运行 `diffwalk stats`、`diffwalk stats --by-dir --sort files --json` 等既有用法
- **THEN** 输出与退出码不变
