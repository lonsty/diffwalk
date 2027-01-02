# Spec Delta

## ADDED Requirements

### Requirement: config 帮助结构化分区
`diffwalk config --help`（含 `diffwalk help config`）SHALL 使用标题行、`USAGE`、`COMMANDS`、`OPTIONS` 与 `NOTES` 的结构化布局；各子命令 `diffwalk config <sub> --help`（含 `diffwalk help config <sub>`）SHALL 只输出该子命令自己的 `USAGE`、`OPTIONS` 与 `NOTES`，MUST NOT 包含其它子命令的用法段落；`OPTIONS` 以对齐定义行列出该命令实际接受的 flag（path/show：`--json`、`--jsonl`；init：无选项；set/unset：`--dry-run`、`--json`、`--jsonl`），组帮助并列出 6 个设置键的取值；输出 MUST 按打印时的 `COLUMNS` 换行且不超宽；config 行为与退出码 MUST 不变。

#### Scenario: config 组帮助分区
- **WHEN** 用户运行 `diffwalk config --help`
- **THEN** 输出含标题行 `diffwalk config — show, init, set or unset settings`、`USAGE`、`COMMANDS`、`OPTIONS`、`NOTES`，`COMMANDS` 列出 path/show/init/set/unset 及摘要，`OPTIONS` 的所有定义行描述从同一列开始且续行对齐到该列

#### Scenario: 子命令帮助只讲自己
- **WHEN** 用户运行 `diffwalk config set --help` 与 `diffwalk help config show`
- **THEN** set 帮助的 `USAGE` 只有 `diffwalk config set ...`、`OPTIONS` 列出 `--dry-run`、`--json`、`--jsonl` 且不含 `diffwalk config unset` 的 synopsis；show 帮助含 `--json`/`--jsonl` 且不含 `--dry-run` 段落；两者都含 `NOTES` 与 `-h/--help` 说明

#### Scenario: 换行与配色不变
- **WHEN** 在 `COLUMNS=60`、`80` 或 `120` 下运行 `diffwalk config --help` 或子命令帮助
- **THEN** 所有行显示宽度不超过该宽度，去除 ANSI 后与纯文本一致

#### Scenario: config 行为不变
- **WHEN** 用户运行 `diffwalk config show --json`、`config set base main --dry-run` 或 `config unset theme`
- **THEN** 输出与退出码不变
