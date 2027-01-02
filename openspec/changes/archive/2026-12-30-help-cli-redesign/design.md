# Design

## 决策

- 参考成熟应用：`gh --help`（USAGE / COMMANDS / FLAGS / ENVIRONMENT / EXAMPLES + “Use 'gh <command> --help'”）、
  `bat --help` / `ripgrep --help`（大写分区标题、定义行对齐）、`clap`/cobra 风格（子命令一行摘要表）、
  `lazygit`/`k9s`（`?` 提供可搜索键位表，不在 `--help` 倾倒键位）。
- 顶层帮助常量拆为 `usageHead`（标题 + USAGE + COMMANDS + OPTIONS + 自动 base 说明）与
  `usageTail`（ENVIRONMENT + FILES + EXAMPLES + 尾部提示），继续经 `formatUsage` 按 `COLUMNS`
  （缺省 100，夹 60–120）换行；去掉键位块拼接。
- `diffwalk help` 在 main 的分派层实现为新文件 `cmd/diffwalk/help.go` 的 `runHelpCLI`：
  - 无参数 → 顶层帮助（stdout，exit 0）；
  - `help keys` → `ui.KeymapUsageTextAt(usageWidth())`；
  - `help <cmd> [sub]` → 复用各组 `usageText(xxxUsage)`（本轮先保持组级 usage，子命令级重构留给后续轮次）；
  - 未知命令 → stderr `diffwalk help: unknown command ...` + 用法，exit 2。
- `usageDefDescCol` 扩展：除 `--flag` 定义行外，单一大写标识符（`DIFFWALK_HOME`、`NO_COLOR`）后跟 2+ 空格也视为定义行，
  续行对齐列。`-h, --help` 这类短选项行同样支持（逗号分隔 token）。
- 测试中依赖旧 `--help` 含全量键位的断言改为 `diffwalk help keys` 或新的 COMMANDS 断言；`KeymapUsageText`
  保留供 `help keys` 与既有单源测试使用。

## 边界

- 本轮不动子命令组内部 usage 的散文式文本（下一轮）；不动 TUI `?` 布局（后续轮次）；不引入颜色输出（NO_COLOR/管道语义后续轮次再评估）。

## 实现后补充

- 顶层 `--help` 定义行对齐支持三类键列：`--flag [METAVAR]`、`-h, --help` 等标志列表、`DIFFWALK_*`/`NO_COLOR`/`$DIFFWALK_HOME/...` 路径键与 `diffwalk ...` 示例行（首段 2+ 空格分隔即说明列）；`isUsageVarKey` 允许小写后缀但要求至少一个大写字母。
- `diffwalk version` 子命令实现为打印 `diffwalk <version>`（多余参数 exit 2），与 `--version` 一致；`diffwalk help version` 同样输出。
- `help` 解析：`--` 终止符被消费（`help -- keys` 输出键位表）；已知子命令名解析到组 usage，未知子命令/多余参数 exit 2；`help` 组外的未知主题 exit 2 并列出可用主题。
- 补全：顶层候选加入 `help`/`version`，`help` 后的词补全主题（comment/.../keys/version/help）；fish 顶层候选列表更新。
- 既有 spec 中“帮助页与 `--help` 键位”表述统一改为“帮助页与 `diffwalk help keys`”（top-level 帮助不再含键位块）；`--help 环境变量说明完整性` 仍指 `diffwalk --help`。
