# Spec Delta

## ADDED Requirements

### Requirement: 命令组帮助分区结构与子命令级帮助
各命令组 `--help`（`comment`/`mark`/`bookmark`/`ignore`/`stats`/`config`/`doctor`/`completion`）SHALL 以结构化的 `USAGE` + `COMMANDS`（每子命令一行摘要）+ 说明/选项段输出；`diffwalk <group> <sub> --help`（含 `mark`/`bookmark`/`ignore`/`config`/`completion` 子命令）SHALL 只输出该子命令的 `USAGE`（仅该子命令的用法形态）与 `NOTES`（该子命令的说明，来自组帮助，另附一行指向组总览 `diffwalk <group> --help`），不得倾倒整组 usage；`diffwalk help <group>` 与 `diffwalk help <group> <sub>` MUST 分别与 `<group> --help` 和 `<group> <sub> --help` 输出一致；全部输出 MUST 按 `COLUMNS`（缺省 100，夹 60–120）换行且行宽不超限。

#### Scenario: comment 组总览与子命令帮助
- **WHEN** 用户运行 `diffwalk comment --help` 与 `diffwalk comment list --help`
- **THEN** 前者含 `USAGE` 与 `COMMANDS`（列全部 comment 子命令一行摘要），后者以标题行 `diffwalk comment list — ` 开头、含 `USAGE`、`OPTIONS`、`NOTES` 与 `--sort`/`--status`/`--path` 等定义行且不包含 `diffwalk comment delete` 等其他子命令的 synopsis

#### Scenario: help 子话题与组一致
- **WHEN** 用户运行 `diffwalk help comment list` 与 `diffwalk comment list --help`
- **THEN** 两者输出逐字节相同且退出码 0

### Requirement: 帮助输出分区配色
终端上的全部 CLI 帮助输出（顶层 `--help`/`help`、命令组与子命令 `--help`、`help help`、`help keys` 及 usage 错误附带文本）SHALL 使用统一层级配色：标题行加粗；大写分区标题与定义行键列（flag、环境变量/文件键、子命令名）加粗青色；描述与说明正文默认色；USAGE synopsis 仅命令词加粗；`help keys` 的标题与键列加粗青色、缩进注释行 dim。

#### Scenario: 终端帮助带配色且文本不变
- **WHEN** 在支持颜色的终端（字符设备、未设 `NO_COLOR`、termenv 颜色 profile 非 Ascii）运行 `diffwalk comment list --help` 或 `diffwalk --help`
- **THEN** 输出含加粗标题、加粗青色分区标题与定义行键列，去除 SGR 后与 `NO_COLOR=1` 的纯文本输出逐字节相同且各行显示宽度不变

#### Scenario: 非终端与 NO_COLOR 保持纯文本
- **WHEN** 输出重定向到管道/文件/测试缓冲，或设置 `NO_COLOR=1`，或颜色 profile 为 Ascii
- **THEN** 输出不含任何 `\x1b[` SGR 序列，且与 `usageText` 纯文本一致

#### Scenario: help keys 配色
- **WHEN** 在支持颜色的终端运行 `diffwalk help keys`
- **THEN** `keys:`、`  <section>:` 标题与键列加粗青色，缩进注释行 dim，各行显示宽度与纯文本一致
