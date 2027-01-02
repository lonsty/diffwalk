# Spec Delta

## ADDED Requirements

### Requirement: mark 帮助结构化分区
`diffwalk mark --help`（含 `diffwalk help mark`）SHALL 使用标题行、`USAGE`、`COMMANDS`、`OPTIONS` 与 `NOTES` 的结构化布局；各子命令 `diffwalk mark <sub> --help`（含 `diffwalk help mark <sub>`）SHALL 只输出该子命令自己的 `USAGE`、`OPTIONS` 与 `NOTES`，MUST NOT 包含其它子命令的用法段落；`OPTIONS` 以对齐定义行列出该命令实际接受的 flag；输出 MUST 按打印时的 `COLUMNS` 换行且不超宽；mark 行为与退出码 MUST 不变。

#### Scenario: mark 组帮助分区
- **WHEN** 用户运行 `diffwalk mark --help`
- **THEN** 输出含标题行 `diffwalk mark — manage reviewed marks`、`USAGE`、`COMMANDS`、`OPTIONS`、`NOTES`，`COMMANDS` 列出 list/add/remove/clear/prune 及摘要，`OPTIONS` 的所有定义行描述从同一列开始且续行对齐到该列

#### Scenario: 子命令帮助只讲自己
- **WHEN** 用户运行 `diffwalk mark clear --help` 与 `diffwalk help mark list`
- **THEN** clear 帮助的 `USAGE` 只有 `diffwalk mark clear ...`、`OPTIONS` 列出 `--dry-run`、`--json`、`--base`、`--head`、`--compare` 且不含 `--all` 或 `diffwalk mark add`；list 帮助含 `--limit`、`--stale`、`--scope`、`--sort` 且不含 `--dry-run`；add/remove 帮助含 `--all`、`--stdin`、`--null`；prune 帮助含 `--dry-run` 且不含 `--all`；都含 `NOTES` 与 `-h/--help` 说明

#### Scenario: 换行配色与行为不变
- **WHEN** 在 `COLUMNS=60`、`80` 或 `120` 下运行 `diffwalk mark --help` 或子命令帮助
- **THEN** 所有行显示宽度不超过该宽度，去除 ANSI 后与纯文本一致；mark 各子命令输出与退出码不变
