# cli-completion Specification

## Purpose

记录 diffwalk 的 shell 补全脚本（bash/zsh/fish）输出契约：脚本覆盖的子命令、选项与固定取值，以及用法、错误与只读约束。

## Requirements

### Requirement: diffwalk completion 输出 shell 补全脚本

`diffwalk completion <bash|zsh|fish>` SHALL 在标准输出打印对应 shell 的补全脚本并退出 0，且 MUST 只读，不访问仓库或数据库。bash 脚本 MUST 定义补全函数并以 `complete -F` 注册 diffwalk；zsh 脚本 MUST 以 `#compdef diffwalk` 开头；fish 脚本 MUST 含 `complete -c diffwalk` 行。

#### Scenario: bash 补全
- **WHEN** 用户运行 `diffwalk completion bash`
- **THEN** 退出码 0，stdout 含 `complete -F` 与 `diffwalk`

#### Scenario: zsh 与 fish 补全
- **WHEN** 用户运行 `diffwalk completion zsh` 或 `diffwalk completion fish`
- **THEN** 退出码分别为 0；zsh 输出以 `#compdef diffwalk` 开头，fish 输出含 `complete -c diffwalk` 行

#### Scenario: 只读
- **WHEN** 在非 git 目录且 DIFFWALK_HOME 为空运行 `diffwalk completion bash`
- **THEN** 退出码 0，不创建任何目录或数据库

### Requirement: 补全脚本覆盖子命令与常用选项

三种 shell 的补全脚本 MUST 列出顶层子命令 `comment`、`ignore`、`mark`、`completion` 及前三者的全部子命令（comment 的 16 个、ignore 的 5 个、mark 的 5 个）以及各子命令的选项（`--json`/`--status`/`--base`/`--head`/`--compare`/`--scope`/`--dry-run`/`--stale`/`--markdown`/`--check` 等）。子命令层级 MUST 只补全子命令名，不把顶层选项当作子命令名推荐；zsh 的 `compadd` MUST 以 `--` 保护连字符开头的选项词，并在脚本末尾注册 `compdef _diffwalk diffwalk`；fish 脚本 MUST 不禁用文件补全。

#### Scenario: 覆盖子命令与选项
- **WHEN** 用户运行 `diffwalk completion bash`、`zsh` 或 `fish`
- **THEN** 输出均含 `comment`/`ignore`/`mark` 及其子命令名与 `--json`/`--status`/`--stale`/`--markdown`/`--check` 等选项

#### Scenario: 子命令层级不推荐顶层选项
- **WHEN** 用户查看 script 中 `comment` 子命令层的候选词
- **THEN** 候选只含 list/export/.../delete/help 等子命令名，不含 `--json` 或 `--version`

#### Scenario: 用法与错误
- **WHEN** 用户运行 `diffwalk completion`、`diffwalk completion powershell`、`diffwalk completion help`
- **THEN** 前两者退出码 2 且 stderr 含 `usage:`；help 退出码 0 且 stdout 含 `usage:`

### Requirement: 补全脚本给出值型选项的固定取值

三种 shell 的补全脚本 MUST 为值型选项给出固定取值提示：顶层与子命令层的 `--compare` 给出 `two-dot`/`three-dot`，`--status` 给出 `open`/`resolved`/`outdated`；`--sort` 在 list 给出 `path|line|created|updated|status|replies`、在 summary 给出 `path|total|open|resolved|outdated|updated`、在 scopes 给出 `updated|comments|bookmarks|key`、在 mark list 给出 `path|size|added|deleted|status|low|reviewed|unreviewed`、在 comment review 给出 `path|size|added|deleted|status|low|reviewed|unreviewed|comments|open|outdated|unresolved|bookmarks`，summary、scopes、mark list 与 comment review 另提供 `--reverse` 标志；`comment summary` 另提供 `--by-dir` 与值型 `--depth` 标志。bash 的平铺候选 MUST 包含这些取值词；zsh/fish MUST 能单独补全这些取值。

#### Scenario: 顶层 --compare 取值
- **WHEN** 用户运行 `diffwalk completion bash|zsh|fish`
- **THEN** 输出含 `two-dot` 与 `three-dot`，且顶层 `--compare` 位置有取值候选

#### Scenario: --status 取值
- **WHEN** 用户运行 `diffwalk completion bash`
- **THEN** 输出含 `open`、`resolved`、`outdated` 取值词

### Requirement: 补全脚本同步新增排序取值

三种 shell 的补全脚本 MUST 同步新增排序取值：`comment list` 的 `--sort` 取值含 `replies`；`mark list` 的 `--sort` 取值含 `low`/`reviewed`/`unreviewed`；`comment review` 的 `--sort` 取值含 `low`/`reviewed`/`unreviewed`/`comments`/`bookmarks`。bash 平铺候选 MUST 包含这些取值词，zsh/fish MUST 能补全这些取值。

#### Scenario: 新排序值出现在补全中
- **WHEN** 用户运行 `diffwalk completion bash|zsh|fish`
- **THEN** 输出含 `replies`、`low`、`reviewed`、`unreviewed`、`comments` 取值提示

### Requirement: 补全脚本包含 summary --by-dir 与 --depth

三种 shell 的补全脚本 MUST 为 `comment summary` 提供 `--by-dir` 与 `--depth` 标志；`--depth` 作为值型选项在 zsh/fish 可单独补全（bash 平铺候选包含该标志）。

#### Scenario: summary 补全含新标志
- **WHEN** 用户运行 `diffwalk completion bash|zsh|fish`
- **THEN** 输出含 `--by-dir` 与 `--depth`

### Requirement: 补全脚本包含 comment delete --stdin

三种 shell 的补全脚本 MUST 为 `comment delete` 提供 `--stdin` 标志。

#### Scenario: delete 补全含 --stdin
- **WHEN** 用户运行 `diffwalk completion bash|zsh|fish`
- **THEN** 输出含 `--stdin` 且位于 comment delete 的选项列表中

### Requirement: 补全脚本包含 comment resolve/reopen --stdin

三种 shell 的补全脚本 MUST 为 `comment resolve` 与 `comment reopen` 提供 `--stdin` 标志。

#### Scenario: resolve/reopen 补全含 --stdin
- **WHEN** 用户运行 `diffwalk completion bash|zsh|fish`
- **THEN** 输出中 `--stdin` 出现在 comment resolve 与 comment reopen 的选项列表里

### Requirement: 补全脚本 --status 取值包含 unresolved

三种 shell 的补全脚本 MUST 在所有 `--status` 取值提示中包含 `unresolved`（comment list/export/summary/review/delete；`send` 只提示 `open`）。

#### Scenario: unresolved 出现在补全中
- **WHEN** 用户运行 `diffwalk completion bash|zsh|fish`
- **THEN** 输出含 `unresolved` 作为 `--status` 的候选值词

### Requirement: 补全脚本包含 mark list 与 comment review 的 --limit/--offset

三种 shell 的补全脚本 MUST 为 `mark list` 与 `comment review` 提供 `--limit` 与 `--offset` 值型标志。

#### Scenario: limit/offset 出现在补全中
- **WHEN** 用户运行 `diffwalk completion bash|zsh|fish`
- **THEN** 输出含 `--limit` 与 `--offset`，且 zsh/fish 在对应子命令的选项列表中出现

### Requirement: 补全脚本包含 summary/scopes/stats 的 --limit/--offset

三种 shell 的补全脚本 MUST 为 `comment summary`、`comment scopes` 与 `stats` 提供 `--limit` 与 `--offset` 选项。

#### Scenario: 补全含 limit/offset

- **WHEN** 用户运行 `diffwalk completion bash|zsh|fish`
- **THEN** 三种 shell 的对应选项列表中都出现 `--limit` 与 `--offset`

### Requirement: 补全脚本包含 comment summary --by-author

三种 shell 的补全脚本 MUST 为 `comment summary` 提供 `--by-author`。

#### Scenario: 补全含 by-author

- **WHEN** 用户运行 `diffwalk completion bash|zsh|fish`
- **THEN** 对应 summary 选项列表中出现 `--by-author`

### Requirement: 补全脚本包含 stats --jsonl 与 --sort 新取值

三种 shell 的补全脚本 MUST 为 `stats` 提供 `--jsonl` 选项，且 `--sort` 的取值提示与校验列表 MUST 包含 `avg` 与 `attention`。

#### Scenario: 补全含 --jsonl 与新排序键

- **WHEN** 用户运行 `diffwalk completion bash|zsh|fish`
- **THEN** stats 选项列表出现 `--jsonl`，`--sort` 取值提示包含 `avg` 与 `attention`

### Requirement: 补全脚本保留 resolve/reopen --stdin 的 --dry-run

三种 shell 的补全脚本 MUST 继续为 `comment resolve`/`comment reopen` 提供 `--dry-run`（`--stdin` 也可使用）。

#### Scenario: 补全含 dry-run

- **WHEN** 用户运行 `diffwalk completion bash|zsh|fish`
- **THEN** `comment:resolve` 与 `comment:reopen` 的选项列表中出现 `--dry-run`

### Requirement: 补全脚本保留 delete --stdin/--seq 的 --dry-run

三种 shell 的补全脚本 MUST 继续为 `comment delete` 提供 `--dry-run`（`--stdin` 与 `--seq` 也可使用）。

#### Scenario: 补全含 dry-run

- **WHEN** 用户运行 `diffwalk completion bash|zsh|fish`
- **THEN** `comment:delete` 的选项列表中出现 `--dry-run`

### Requirement: 补全脚本包含 reply/edit --dry-run

三种 shell 的补全脚本 MUST 为 `comment reply` 与 `comment edit` 提供 `--dry-run`。

#### Scenario: 补全含 dry-run

- **WHEN** 用户运行 `diffwalk completion bash|zsh|fish`
- **THEN** `comment:reply` 与 `comment:edit` 的选项列表中出现 `--dry-run`

### Requirement: 补全脚本包含 comment export --jsonl

三种 shell 的补全脚本 MUST 为 `comment export` 提供 `--jsonl`。

#### Scenario: 补全含 jsonl

- **WHEN** 用户运行 `diffwalk completion bash|zsh|fish`
- **THEN** `comment:export` 的选项列表中出现 `--jsonl`

### Requirement: 补全脚本包含 stats --by-status

三种 shell 的补全脚本 MUST 为 `stats` 提供 `--by-status`。

#### Scenario: 补全含 by-status

- **WHEN** 用户运行 `diffwalk completion bash|zsh|fish`
- **THEN** stats 选项列表中出现 `--by-status`

### Requirement: 补全脚本包含 scopes/show --jsonl

三种 shell 的补全脚本 MUST 为 `comment scopes` 与 `comment show` 提供 `--jsonl`。

#### Scenario: 补全含 jsonl

- **WHEN** 用户运行 `diffwalk completion bash|zsh|fish`
- **THEN** `comment:scopes` 与 `comment:show` 的选项列表中出现 `--jsonl`

### Requirement: 补全脚本包含 comment add --dry-run

三种 shell 的补全脚本 MUST 为 `comment add` 提供 `--dry-run`。

#### Scenario: 补全含 dry-run

- **WHEN** 用户运行 `diffwalk completion bash|zsh|fish`
- **THEN** `comment:add` 的选项列表中出现 `--dry-run`

### Requirement: 补全脚本包含 comment move --dry-run

三种 shell 的补全脚本 MUST 为 `comment move` 提供 `--dry-run`。

#### Scenario: 补全含 dry-run

- **WHEN** 用户运行 `diffwalk completion bash|zsh|fish`
- **THEN** `comment:move` 的选项列表中出现 `--dry-run`

### Requirement: 补全脚本包含 list --sort 新键

三种 shell 的补全脚本 MUST 在 `comment list` 的 `--sort` 提示中包含 `unresolved`、`open`、`outdated`。

#### Scenario: 补全含排序键

- **WHEN** 用户运行 `diffwalk completion bash|zsh|fish`
- **THEN** `comment:list` 的 `--sort` 提示包含 `unresolved`、`open` 与 `outdated`

### Requirement: 补全脚本包含 review 与 summary 新排序键

三种 shell 的补全脚本 MUST 在 `comment review` 的 `--sort` 提示中包含 `open`、`outdated`、`unresolved`、`bookmarks`，并在 `comment summary` 的 `--sort` 提示中包含 `unresolved`。

#### Scenario: 补全含 triage 排序键

- **WHEN** 用户运行 `diffwalk completion bash|zsh|fish`
- **THEN** `comment:review` 的 `--sort` 提示含 `open`、`outdated` 与 `unresolved`，`comment:summary` 的 `--sort` 提示含 `unresolved`

### Requirement: 补全脚本包含 sessions/rules/path/doctor 的 --jsonl

三种 shell 的补全脚本 MUST 为 `comment sessions`、`ignore rules`、`ignore path` 与 `doctor` 提供 `--jsonl` 选项。

#### Scenario: 补全含诊断 jsonl
- **WHEN** 用户运行 `diffwalk completion bash|zsh|fish`
- **THEN** 上述四个命令的选项列表中出现 `--jsonl`

### Requirement: 补全脚本包含 author 排序键

三种 shell 的补全脚本 MUST 在 `comment list` 与 `comment summary` 的 `--sort` 提示中包含 `author`。

#### Scenario: 补全含 author
- **WHEN** 用户运行 `diffwalk completion bash|zsh|fish`
- **THEN** `comment:list` 与 `comment:summary` 的 `--sort` 提示含 `author`

### Requirement: 补全脚本包含 ignore rules 的 --source 与 --count
三种 shell 的补全脚本 MUST 为 `ignore rules` 提供 `--count` 与 `--source` 选项，并在 `--source` 的取值提示中包含 `default`、`global`、`repo`。

#### Scenario: 补全含忽略规则过滤与计数
- **WHEN** 用户运行 `diffwalk completion bash|zsh|fish`
- **THEN** `ignore:rules` 的选项列表中出现 `--count` 与 `--source`，且 `--source` 的取值提示含 `default`、`global`、`repo`

### Requirement: 二级子命令 -h/--help 输出所属组 usage
`comment`、`ignore`、`mark` 的每个子命令及 `config` 的 `path/show/init/set/unset` 与
`stats` SHALL 接受 `-h`/`--help`（`--` 之前任意位置，优先于其他 flag/缺失值/未知 flag），
在 stdout 打印所属组 usage 并以退出码 0 结束，不发现仓库、不读写数据库或配置文件。

#### Scenario: 子命令 help flag
- **WHEN** 在非 git 目录运行 `diffwalk comment list --help`、`diffwalk mark list -h`
  与 `diffwalk ignore rules --help`
- **THEN** 均退出 0，stdout 含对应组 usage，stderr 为空

#### Scenario: help 优先于其他 flag 与值
- **WHEN** 运行 `diffwalk comment list --path --help` 或 `diffwalk comment list --bogus --help`
- **THEN** 退出 0 并输出 `diffwalk comment` usage

#### Scenario: -- 之后不识别 help、未知 flag 仍失败
- **WHEN** 运行 `diffwalk comment list -- --help` 或 `diffwalk comment list --bogus`
- **THEN** 均以退出码 2 失败

### Requirement: 补全脚本包含 stats 的 --path
三种 shell 的补全脚本 MUST 为 `stats` 提供 `--path` 选项。

#### Scenario: 补全含 stats --path
- **WHEN** 用户运行 `diffwalk completion bash|zsh|fish`
- **THEN** `stats` 的选项列表中出现 `--path`

### Requirement: 补全脚本包含 stats 的 --by-file 与 status 排序值
三种 shell 的补全脚本 MUST 为 `stats` 提供 `--by-file` 选项，并在 `--sort` 取值提示中包含 `status`。

#### Scenario: 补全含 stats --by-file
- **WHEN** 用户运行 `diffwalk completion bash|zsh|fish`
- **THEN** `stats` 的选项列表中出现 `--by-file`，`--sort` 提示含 `status`

### Requirement: 补全脚本包含 mark list 的 --path
三种 shell 的补全脚本 MUST 为 `mark list` 提供 `--path` 选项。

#### Scenario: 补全含 mark list --path
- **WHEN** 用户运行 `diffwalk completion bash|zsh|fish`
- **THEN** `mark:list` 的选项列表中出现 `--path`

### Requirement: usage 文本按输出宽度换行
所有 CLI `--help`/usage 输出（顶层 `diffwalk --help`、`diffwalk help keys` 与 `comment`/`ignore`/`mark`/`completion`/`doctor`/`stats`/`config` 各命令组的 usage，含错误信息中附带的 usage）SHALL 按输出宽度换行：宽度取 `COLUMNS` 环境变量（正整数），缺省 100，夹在 60–120 列。超宽的命令行摘要 MUST 在顶层 `[...]` 选项组之间断行并续以 4 个空格缩进，MUST NOT 拆开选项组（单个选项组超宽时硬断）；超宽的说明行 MUST 按词断行，定义行（`--flag`、`-h, --help` 及 `DIFFWALK_*`/`NO_COLOR`/路径键）的续行 MUST 对齐说明起始列。任何输出行的显示宽度 MUST NOT 超过该宽度。`diffwalk help keys` 的键位块 MUST 使用同一宽度计算且续行对齐说明起始列，不截断任何说明文本。

#### Scenario: help keys 键位说明换行
- **WHEN** 在 `COLUMNS=80` 下运行 `diffwalk help keys`
- **THEN** 输出中无显示宽度超过 80 的行，长键位说明按词折行且续行对齐说明起始列，完整说明文本保留

#### Scenario: 子命令 usage 摘要按选项组换行
- **WHEN** 在 `COLUMNS=80` 下运行 `diffwalk stats --help`
- **THEN** `diffwalk stats ...` 摘要行在 `[...]` 选项组之间断行，续行以 4 个空格缩进，`[--path PATTERN]...` 等选项组不被拆开

#### Scenario: COLUMNS 夹紧与缺省
- **WHEN** `COLUMNS` 未设置、为 40 或为 200 时生成 usage
- **THEN** 宽度分别取缺省 100、夹紧下限 60、夹紧上限 120

### Requirement: 补全脚本按值型选项补全合法取值
三种 shell 的补全脚本 SHALL 在光标前一个词为值型选项时只补全该选项的合法取值或保持空白：有固定取值的选项（顶层与子命令的 `--compare`、`--status`、`--sort`、`--source` 等）MUST 只给出该选项自己的取值词，不得混入子命令标志词或其他选项的取值；无固定取值的值型选项（如 `--path`、`--base`、`--head`、`--limit`、`--offset`、`--depth`、`--author`、`--text`、`--since`、`--until`、`--scope`、`--out`、`--match`、`--to`、`--as`、`--message`、`--seq`、`--new`、`--old`）MUST NOT 再补全标志词；其余位置补全该子命令的标志词。筛选条件与生成脚本 MUST 由同一份声明表派生，不按子命令硬编码特判。生成脚本 MUST 通过 `bash -n` 与 `zsh -n` 语法检查。

#### Scenario: --sort 后只给排序取值
- **WHEN** 用户在 bash、zsh 或 fish 中停留在 `diffwalk comment list --sort ` 后的光标位置
- **THEN** 候选仅为 `path line created updated status replies author unresolved open outdated`，不含标志词

#### Scenario: --status 后只给状态取值
- **WHEN** 用户停留在 `diffwalk comment list --status `、`diffwalk comment export --status ` 或 `diffwalk comment send --status ` 后的光标位置
- **THEN** 前两者候选为 `open resolved outdated unresolved`，`send` 只给 `open`

#### Scenario: 自由值选项后不补标志词
- **WHEN** 用户停留在 `diffwalk comment list --path ` 或 `diffwalk mark list --path ` 后的光标位置
- **THEN** 不补全任何标志词，交由文件补全或留空

#### Scenario: 语法有效
- **WHEN** 生成 bash 与 zsh 补全脚本并运行 `bash -n` 与 `zsh -n`
- **THEN** 语法检查通过（退出码 0）
