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
- **THEN** 分别输出顶层帮助、`diffwalk comment` 组 usage、`diffwalk mark` 组 usage 与含标题行、`sections:` 索引、`KEYS` 标题及全部 Usage 键位条目的键位块，全部退出 0

#### Scenario: 未知主题
- **WHEN** 用户运行 `diffwalk help nosuch`
- **THEN** stderr 含 `unknown` 与 `diffwalk help`，stdout 为空，退出码 2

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
- **THEN** 标题行加粗，`KEYS`、`  <section>:` 标题与键列加粗青色，缩进注释行 dim，各行显示宽度与纯文本一致

### Requirement: 未知子命令与 flag 的拼写建议
未知子命令、未知 flag、未知 help topic 的 stderr 报错 SHALL 在存在足够接近的候选时追加 `did you mean` 建议（编辑距离阈值：按候选长度：候选 <=4 字符时距离 <=1、否则 <=2，最多 2 个），无近似候选时不追加；建议 MUST 不改变退出码（2）与 usage 输出。

#### Scenario: 未知子命令提示最近似候选
- **WHEN** 用户运行 `diffwalk comment lis` 或 `diffwalk mark addd`
- **THEN** stderr 含 `unknown subcommand "lis"` 与建议 `list`（`did you mean "list"?`），退出码 2

#### Scenario: 未知 flag 提示最近似 flag
- **WHEN** 用户运行 `diffwalk comment list --jason`
- **THEN** stderr 含 `unknown flag --jason` 与建议 `--json`，退出码 2

#### Scenario: 无近似候选不提示
- **WHEN** 用户运行 `diffwalk comment zzzzzzz`
- **THEN** stderr 含 `unknown subcommand` 且不含 `did you mean`

### Requirement: 顶层未知选项错误与建议
顶层 `diffwalk` 调用遇到未知的 `-`/`--` 选项时 SHALL 报 diffwalk 自身的错误（`diffwalk: unknown option: <flag>`），MUST 附带 did-you-mean 建议（候选为顶层选项 `-h`、`--help`、`-v`、`--version`、`--compare`、`--debug-diff`、`--json`，至多两个），MUST 以退出码 2 结束并提示 `Run "diffwalk --help" for usage.`，MUST NOT 把该参数当作 base ref 传给 git 或显示 git 的错误/usage；`--` 之后的参数 MUST 作为位置参数（base/head ref）处理；`--json` 仅在 `--debug-diff` 下有效，否则按未知选项报错。`--debug-diff` 分支的未知选项 MUST 报同样的错误。

#### Scenario: 未知短选项
- **WHEN** 用户运行 `diffwalk -V`
- **THEN** 标准错误输出 `diffwalk: unknown option: -V (did you mean -v or --version?)` 与 `Run "diffwalk --help" for usage.`，退出码 2，输出不含 `git diff` 的 usage 文本

#### Scenario: 未知长选项建议
- **WHEN** 用户运行 `diffwalk --versoin` 或 `diffwalk --debg-diff`
- **THEN** 分别提示 `--version` / `--debug-diff` 的建议，退出码 2

#### Scenario: 双横线终止选项
- **WHEN** 用户运行 `diffwalk -- -weird-ref`
- **THEN** `-weird-ref` 作为 base ref 位置参数处理，不报未知选项

### Requirement: 首个位置参数非法引用的报错
顶层 `diffwalk` 调用（含 `--debug-diff`）的首个位置参数如果既不是可解析的 git 引用、也不是已知子命令，SHALL 报 `diffwalk: unknown subcommand or ref: "<arg>"`，能匹配到近似子命令时 MUST 附带 ` (did you mean "..."?)`（候选为 `comment`、`mark`、`bookmark`、`ignore`、`stats`、`config`、`doctor`、`completion`、`help`、`version`，至多两个），MUST 以退出码 2 结束并提示 `Run "diffwalk --help" for usage.`；MUST NOT 显示 git 的 `ambiguous argument`/`unknown revision` 报错、git usage 或 `listChanged: error: ambiguous argument`。合法引用、`--` 后的短横线引用与无提交仓库行为见各 Scenario。

#### Scenario: 拼错的子命令
- **WHEN** 用户运行 `diffwalk commet`
- **THEN** 标准错误输出 `diffwalk: unknown subcommand or ref: "commet" (did you mean "comment"?)` 与 `Run "diffwalk --help" for usage.`，退出码 2，输出不含 git 报错或 git usage

#### Scenario: debug-diff 的非法 base
- **WHEN** 用户运行 `diffwalk --debug-diff nosuchref`
- **THEN** 标准错误输出 `diffwalk: unknown subcommand or ref: "nosuchref"` 与帮助提示，退出码 2，不输出 `listChanged: error: ambiguous argument`

#### Scenario: 无近似子命令的非法引用
- **WHEN** 用户运行 `diffwalk zzzzzz`
- **THEN** 只输出 `diffwalk: unknown subcommand or ref: "zzzzzz"` 与帮助提示，不含 `did you mean`，退出码 2

#### Scenario: 存在的分支引用
- **WHEN** 仓库存在名为 `comment` 的分支，用户运行 `diffwalk comment`
- **THEN** 该分支作为 base ref 正常比较，不报错

#### Scenario: 范围与修订表达式
- **WHEN** 首个位置参数是 git 可解析的范围或修订表达式（如 `master..feature`、`HEAD~1`、`HEAD:`）
- **THEN** 视为合法 base ref，不报 `unknown subcommand or ref`

#### Scenario: 双横线后的短横线开头引用
- **WHEN** 仓库存在名为 `-foo` 的分支，用户运行 `diffwalk -- -foo` 或 `diffwalk master -- -foo`
- **THEN** 该引用解析为其 commit hash 后作为 base/head ref 正常比较，不显示 git 的 `invalid option` 报错

#### Scenario: 无提交仓库
- **WHEN** 仓库尚无任何提交，用户运行 `diffwalk HEAD` 或 `diffwalk commet`
- **THEN** 输出 `diffwalk: this repository has no commits yet`，退出码 1

### Requirement: head 位置参数非法引用的报错
顶层 `diffwalk` 调用（含 `--debug-diff`）的第二个位置参数（head ref）如果不是可解析的单个 commit 引用，SHALL 报 `diffwalk: unknown ref: "<arg>"`，能匹配到近似子命令时 MUST 附带 ` (did you mean "..."?)`，MUST 以退出码 2 结束并提示 `Run "diffwalk --help" for usage.`；MUST NOT 显示 git 的 `ambiguous argument`/`unknown revision` 报错、git usage 或 `listChanged: error: ambiguous argument`。合法 head、空 head、范围 head、短横线 head 与无提交仓库行为见各 Scenario。

#### Scenario: 拼错的 head 引用
- **WHEN** 用户运行 `diffwalk master commet`
- **THEN** 标准错误输出 `diffwalk: unknown ref: "commet" (did you mean "comment"?)` 与 `Run "diffwalk --help" for usage.`，退出码 2，不含 git 报错或 git usage

#### Scenario: debug-diff 的非法 head
- **WHEN** 用户运行 `diffwalk --debug-diff master commet`
- **THEN** 标准错误输出 `diffwalk: unknown ref: "commet"`（带建议）与帮助提示，退出码 2，不输出 `listChanged: error: ambiguous argument`

#### Scenario: 合法 head 引用
- **WHEN** 用户运行 `diffwalk master feature/x` 或 `diffwalk --debug-diff master feature/x`
- **THEN** 正常比较，不报 `unknown ref`；`diffwalk master ""` 的空 head 视为工作树，`diffwalk master feature/x extra` 的额外参数不校验

#### Scenario: head 为范围
- **WHEN** 用户运行 `diffwalk master master..feature/x`
- **THEN** 以 `unknown ref: "master..feature/x"` 报错、退出码 2，不泄露 git 的 usage

#### Scenario: 无提交仓库的 debug-diff
- **WHEN** 仓库尚无提交，用户运行 `diffwalk --debug-diff HEAD`
- **THEN** 输出 `diffwalk: this repository has no commits yet`，退出码 1

#### Scenario: head 无近似候选
- **WHEN** 用户运行 `diffwalk master zzzzzz`
- **THEN** 只输出 `diffwalk: unknown ref: "zzzzzz"` 与帮助提示，不含 `did you mean`，退出码 2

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

### Requirement: doctor 帮助结构化分区
`diffwalk doctor --help`（含 `diffwalk help doctor`）SHALL 使用结构化布局：标题行 `diffwalk doctor — check the runtime environment (read-only)`、`USAGE`、`OPTIONS`、`CHECKS` 与 `NOTES` 分区。`OPTIONS` SHALL 以对齐定义行列出 `--json` 与 `--jsonl`；`CHECKS` SHALL 按固定顺序列出 version、git、delta、repo、ignore、store、bookmarks、claude、env、config、history 全部 11 项及各自一行说明；`NOTES` SHALL 保留输出格式、退出码（0/1/2）、只读保证与 `--json` 形状说明。输出 MUST 按打印时的 `COLUMNS` 换行且不超宽，`diffwalk help doctor` MUST 与 `diffwalk doctor --help` 一致，doctor 检查行为与退出码 MUST 不变。

#### Scenario: doctor --help 分区
- **WHEN** 用户运行 `diffwalk doctor --help` 或 `diffwalk help doctor`
- **THEN** 输出含标题行、`USAGE`、`OPTIONS`、`CHECKS`、`NOTES`；`OPTIONS` 列出 `--json` 与 `--jsonl`，`CHECKS` 按序列出 11 个检查项，`NOTES` 不再混排选项与检查项列表

#### Scenario: 换行与一致输出
- **WHEN** 在 `COLUMNS=60`、`80` 或 `120` 下运行 `diffwalk doctor --help`
- **THEN** 所有行显示宽度不超过该宽度，分区标题与定义键列沿用既有配色，去除 ANSI 后与纯文本一致

#### Scenario: doctor 行为不变
- **WHEN** 用户运行 `diffwalk doctor`、`diffwalk doctor --json` 或 `diffwalk doctor --jsonl`
- **THEN** 输出与退出码不变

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

### Requirement: bookmark 帮助结构化分区
`diffwalk bookmark --help`（含 `diffwalk help bookmark`）SHALL 使用标题行、`USAGE`、`COMMANDS`、`OPTIONS` 与 `NOTES` 的结构化布局；各子命令 `diffwalk bookmark <sub> --help`（含 `diffwalk help bookmark <sub>`）SHALL 只输出该子命令自己的 `USAGE`、`OPTIONS` 与 `NOTES`，MUST NOT 包含其它子命令的用法段落；`OPTIONS` 以对齐定义行列出该命令实际接受的 flag；输出 MUST 按打印时的 `COLUMNS` 换行且不超宽；bookmark 行为与退出码 MUST 不变。

#### Scenario: bookmark 组帮助分区
- **WHEN** 用户运行 `diffwalk bookmark --help`
- **THEN** 输出含标题行 `diffwalk bookmark — manage line bookmarks`、`USAGE`、`COMMANDS`、`OPTIONS`、`NOTES`，`COMMANDS` 列出 list/add/remove/clear/checks/prune 及摘要，`OPTIONS` 的所有定义行描述从同一列开始且续行对齐到该列

#### Scenario: 子命令帮助只讲自己
- **WHEN** 用户运行 `diffwalk bookmark clear --help` 与 `diffwalk help bookmark checks`
- **THEN** clear 帮助的 `USAGE` 只有 `diffwalk bookmark clear ...`、`OPTIONS` 列出 `--dry-run`、`--json`、`--base`、`--head`、`--compare` 且不含 `--stdin` 或 `diffwalk bookmark add`；checks 帮助含 `--path`、`--sort`、`--scope` 且不含 `--dry-run`；add/remove 帮助含 `--path`、`--new`、`--old`、`--stdin`；prune 帮助含 `--dry-run` 且不含 `--all`；都含 `NOTES` 与 `-h/--help` 说明

#### Scenario: 换行配色与行为不变
- **WHEN** 在 `COLUMNS=60`、`80` 或 `120` 下运行 `diffwalk bookmark --help` 或子命令帮助
- **THEN** 所有行显示宽度不超过该宽度，去除 ANSI 后与纯文本一致；bookmark 各子命令输出与退出码不变
