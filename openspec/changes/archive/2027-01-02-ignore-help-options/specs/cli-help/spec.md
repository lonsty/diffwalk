# Spec Delta

## ADDED Requirements

### Requirement: ignore 帮助结构化分区
`diffwalk ignore --help`（含 `diffwalk help ignore`）SHALL 使用标题行、`USAGE`、`COMMANDS`、`OPTIONS` 与 `NOTES` 的结构化布局；各子命令 `diffwalk ignore <sub> --help`（含 `diffwalk help ignore <sub>`）SHALL 只输出该子命令自己的 `USAGE`、`OPTIONS` 与 `NOTES`，MUST NOT 包含其它子命令的段落；`OPTIONS` 以对齐定义行列出该命令实际接受的 flag；输出 MUST 按打印时的 `COLUMNS` 换行且不超宽；ignore 行为与退出码 MUST 不变。

#### Scenario: ignore 组帮助分区
- **WHEN** 用户运行 `diffwalk ignore --help`
- **THEN** 输出含标题行 `diffwalk ignore — inspect low-attention ignore rules`、`USAGE`、`COMMANDS`、`OPTIONS`、`NOTES`，`COMMANDS` 列出 check/rules/path/init 及摘要

#### Scenario: 子命令帮助只讲自己
- **WHEN** 用户运行 `diffwalk ignore check --help` 与 `diffwalk help ignore rules`
- **THEN** check 帮助的 `USAGE` 只有 `diffwalk ignore check ...`、`OPTIONS` 列出 `--stdin`/`--null`/`--quiet` 等自身选项且不含 `ignore rules` 的 synopsis；rules 帮助含 `--source`/`--count` 且不含 `ignore check` 段落；两者都含 `NOTES` 与 `-h/--help` 说明

#### Scenario: 换行与配色不变
- **WHEN** 在 `COLUMNS=60`、`80` 或 `120` 下运行 `diffwalk ignore --help` 或子命令帮助
- **THEN** 所有行显示宽度不超过该宽度，标题/分区标题/定义键列沿用既有配色，去除 ANSI 后与纯文本一致

#### Scenario: ignore 行为不变
- **WHEN** 用户运行 `diffwalk ignore check PATH`、`diffwalk ignore rules --json` 或 `diffwalk ignore init`
- **THEN** 输出与退出码不变
