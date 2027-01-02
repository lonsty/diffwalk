# Spec Delta

## ADDED Requirements

### Requirement: 顶层 ? 帮助入口
`diffwalk ?`、`diffwalk -?` 与 `diffwalk help ?` SHALL 等价于 `diffwalk --help`：向标准输出打印顶层帮助（含 `USAGE`、`COMMANDS`、`OPTIONS`、`ENVIRONMENT`、`FILES`、`EXAMPLES` 与配色）并以退出码 0 结束，MUST NOT 报 `unknown subcommand or ref`、`unknown option` 或 `unknown topic`；`diffwalk help --help` 的说明与未知主题的 `try:` 列表 SHALL 包含 `?`（且列表含 `version`、`help`）；`-?` SHALL 在 `help` 子命令与各命令组中与 `-h` 等价，shell 补全 SHALL 提供 `-?` 与 help 主题 `?`；合法 ref 与既有 `--help`/`-h`/`help` 行为 MUST 不变。

#### Scenario: 问号与负问号打印顶层帮助
- **WHEN** 用户运行 `diffwalk ?` 或 `diffwalk -?`
- **THEN** 标准输出为顶层帮助（首行 `diffwalk — review a change set file by file in the terminal`），标准错误为空，退出码 0

#### Scenario: help ? 主题
- **WHEN** 用户运行 `diffwalk help ?`
- **THEN** 输出与 `diffwalk --help` 相同的顶层帮助，退出码 0，不含 `unknown topic`

#### Scenario: 帮助文档提到 ? 入口
- **WHEN** 用户运行 `diffwalk help --help` 或 `diffwalk help nosuch`
- **THEN** `help --help` 的说明提到 `help ?` / `diffwalk ?`，`help nosuch` 的 `try:` 列表包含 `?`（以及 `version`、`help`）

#### Scenario: 子命令的 -? 别名与补全
- **WHEN** 用户运行 `diffwalk help -?` 或 `diffwalk comment -?`，或生成 shell 补全
- **THEN** `-?` 与 `-h` 输出相同的帮助并退出 0；补全表包含 `-?` 与 help 主题 `?`

#### Scenario: 既有帮助与报错不变
- **WHEN** 用户运行 `diffwalk --help`、`diffwalk -h`、`diffwalk help`、`diffwalk zzzzzz` 或 `diffwalk --versoin`
- **THEN** 输出与既有行为一致；未知子命令与未知选项仍分别以既有文案和退出码 2 报错
