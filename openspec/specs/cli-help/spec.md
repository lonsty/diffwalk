# cli-help Specification

## Purpose

diffwalk 顶层层级帮助与 `diffwalk help` 子命令的输出契约：分区式顶层 `--help`、命令组/键位查询与退出码。

## Requirements
### Requirement: 顶层 --help 分区精简布局
`diffwalk --help` / `diffwalk -h` SHALL 输出分区式顶层帮助：标题一行、`USAGE`、`COMMANDS`（每个子命令一行摘要）、`OPTIONS`（`--compare`、`--debug-diff`、`-h/--help`、`-v/--version`）、`ENVIRONMENT`、`FILES`、`EXAMPLES`，并以一行提示指向 `diffwalk <command> --help` 与 TUI `?`；顶层 `--help` MUST NOT 倾倒完整键位表（键位由 `diffwalk help keys` 与 TUI `?` 提供）。输出 MUST 按 `COLUMNS`（缺省 100，夹 60–120）换行，任何行显示宽度 MUST NOT 超过该宽度。

#### Scenario: 顶层帮助分区完整
- **WHEN** 用户运行 `diffwalk --help`
- **THEN** 输出包含 `USAGE`、`COMMANDS`、`OPTIONS`、`ENVIRONMENT`、`FILES`、`EXAMPLES` 分区标题，`COMMANDS` 列出 comment/mark/bookmark/ignore/stats/config/doctor/completion/help 且各带一行摘要，`ENVIRONMENT` 列出全部 `DIFFWALK_*` 与 `NO_COLOR`，不含键位全表

#### Scenario: 顶层帮助按宽度换行
- **WHEN** 在 `COLUMNS=80` 下运行 `diffwalk --help`
- **THEN** 无显示宽度超过 80 的行，定义行续行对齐说明起始列

### Requirement: diffwalk help 子命令与 help keys
`diffwalk help` SHALL 提供帮助查询子命令：`diffwalk help` 输出顶层帮助；`diffwalk help <command> [sub]` 输出对应命令组帮助（与该组 `--help` 相同）；`diffwalk help keys` 输出完整键位表（与键位单一来源表一致、按输出宽度换行、与 TUI `?` 帮助页同源）；`diffwalk help -h/--help` 打印 help 用法并退出 0；未知主题 MUST 在 stderr 报错并以退出码 2 结束；所有 help 输出 MUST 只读，不访问仓库、数据库或配置。

#### Scenario: help 分派到命令组
- **WHEN** 用户运行 `diffwalk help`、`diffwalk help comment`、`diffwalk help mark list`、`diffwalk help keys`
- **THEN** 分别输出顶层帮助、`diffwalk comment` 组 usage、`diffwalk mark` 组 usage 与含 `keys:` 及全部 Usage 键位条目的键位块，全部退出 0

#### Scenario: 未知主题
- **WHEN** 用户运行 `diffwalk help nosuch`
- **THEN** stderr 含 `unknown` 与 `diffwalk help`，stdout 为空，退出码 2
