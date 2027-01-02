# Proposal

## Why

当前顶层 `diffwalk --help` 有 268 行：9 个命令组的超长 usage 行、130 条键位说明（约 200 行）、
散文式环境变量与配置说明全混在一起，没有清晰的 USAGE / COMMANDS / OPTIONS / ENVIRONMENT / FILES /
EXAMPLES 分区；`diffwalk -h` / `--help` 与 TUI 内 `?` 都倾倒全量键位表，首次使用者难以找到入口。
成熟 CLI（`gh --help`、`git -h`、`bat --help`、`clap` 风格的 cobra/argparse 帮助）的做法是：
顶层帮助保持简短，只列 USAGE、分组 COMMANDS 表、常用 OPTIONS、ENVIRONMENT、FILES 与 EXAMPLES，
并用一行提示指向子命令帮助；完整键位表由独立入口（本仓库新增 `diffwalk help keys`）与 TUI `?` 提供。

## What Changes

- 重新设计顶层 `diffwalk --help` / `-h` 输出为分区布局：标题一行、`USAGE`、`COMMANDS`（每命令一行摘要）、
  `OPTIONS`、`ENVIRONMENT`（键值表）、`FILES`（数据库/历史/配置/忽略规则路径）、`EXAMPLES`，
  末尾指向 `diffwalk <command> --help` 与 TUI `?`；不再倾倒全量键位表。
- 新增 `diffwalk help [COMMAND...|keys]` 子命令：
  - `diffwalk help` 等同顶层 `--help`；
  - `diffwalk help <cmd> [sub]` 打印该命令组帮助（与 `diffwalk <cmd> --help` 相同）；
  - `diffwalk help keys` 打印完整键位表（与旧 `--help` 键位块相同的单一来源输出，按 COLUMNS 换行）；
  - 未知主题退出 2 并在 stderr 给建议；`help -h/--help` 打印 help 用法；全部只读。
- 命令组 `comment ignore mark bookmark config` 的子命令补全与 usage 表加入 `help` 主题说明。
- `usageDefDescCol` 支持大写环境变量键的定义行（`DIFFWALK_HOME    说明`），按列对齐换行。
- README `## Usage` 与帮助说明段更新；新增 spec 能力 `cli-help` 并同步既有 spec 中“顶层 `--help` 含键位块”的表述为 `diffwalk help keys`。
- 测试：顶层帮助分区/宽度/示例、`help` 子命令分派与退出码、`help keys` 完整键位、env 定义行换行。

## 影响

仅改变帮助文案与新增只读 `help` 子命令；TUI `?` 帮助页与 `help keys` 仍共用键位单一来源表，无行为兼容性要求。
