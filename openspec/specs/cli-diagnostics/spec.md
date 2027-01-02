# cli-diagnostics Specification

## Purpose

diffwalk 命令行非交互诊断（--debug-diff、doctor 等）的只读输出契约，包括范围/存储/评论摘要、环境体检与 JSON 字段定义。

## Requirements

### Requirement: --debug-diff 输出范围、存储与评论诊断摘要
`diffwalk --debug-diff` SHALL 在原有 refs、git 参数与文件列表之后追加只读诊断段，固定按 `scope`、`store`、`comments` 及每文件计数行输出：`scope     : <key> (<mr|range>)`（无法确定时 `(unavailable)`）、`store     : <db path>`（不可用时 `unavailable: <reason>`，命令退出码 MUST 仍为 0）、`comments  : N (open X, resolved Y)`（存在 outdated 评论时追加 `, outdated Z`；无评论时 `comments  : 0`）。有评论时 MUST 按路径升序为每个有评论的文件输出一行 `  <path>  total N · open X · resolved Y · outdated Z`。

#### Scenario: 有评论的仓库
- **WHEN** 当前范围存在一条 open 评论，运行 `diffwalk --debug-diff`
- **THEN** 输出含 `scope     : <key> (mr|range)`、`store     : ` 与 `comments  : 1 (open 1, resolved 0)`，并有该评论文件的计数行 `total 1 · open 1 · resolved 0 · outdated 0`

#### Scenario: 无评论与存储不可用
- **WHEN** 当前范围无评论，或评论存储无法打开
- **THEN** 无评论时输出 `comments  : 0`；存储不可用时输出 `store     : unavailable: <reason>`、不打印 comments 行且命令退出码为 0

### Requirement: --debug-diff 范围解析与错误处理与 CLI 一致
`--debug-diff` 未给 `--compare` 时 MUST 与 TUI/comment CLI 一样采用 `DIFFWALK_COMPARE`；范围 key MUST 与 comment CLI 使用相同的 ref 解析（分支名保持分支，tag 与 commit 归为 pinned commit，head 缺省为 working tree），使摘要查询的 scope 与 CLI/TUI 写入一致。评论读取失败 MUST 输出 `comments  : unavailable: <err>` 而非 `0`；所有诊断 MUST 只读。

#### Scenario: DIFFWALK_COMPARE 与 tag 范围
- **WHEN** 设置 `DIFFWALK_COMPARE=three-dot` 运行 `--debug-diff`，或用 tag 作为 base 运行 `--debug-diff v1`
- **THEN** compare 行显示 `three-dot` 且 scope 为 `3dot:` 前缀；tag base 的 scope 为 `<sha>..WT (range)` 而非分支 MR key

#### Scenario: 只读诊断
- **WHEN** 运行 `diffwalk --debug-diff`
- **THEN** 数据库中的评论、范围与审阅标记行均不发生变化

### Requirement: --debug-diff 支持 --json 结构化输出
`diffwalk --debug-diff --json` SHALL 在 stdout 输出单个两空格缩进的 JSON 对象而非文本行；字段定义见「--debug-diff JSON 字段契约」。不带 `--json` 时文本输出 MUST 逐字节保持不变；`--json` MUST 可与位置参数 base/head 及 `--compare` 共存；参数/compare 错误仍写 stderr 并以 1 退出。命令行 usage 与 README MUST 提及 `--json`。

#### Scenario: 仓库内 JSON 输出字段完整
- **WHEN** 在含一个修改文件、一个重命名文件和一个低关注文件的仓库运行 `diffwalk --debug-diff --json`
- **THEN** 输出可解析为 JSON，`files` 包含对应条目（重命名带 `oldPath`，锁文件 `lowAttention=true`），`scope.kind` 为 `mr`，`comments.files` 为 `[]`，退出码 0

#### Scenario: 仓库外 JSON 输出
- **WHEN** 在非 git 目录运行 `diffwalk --debug-diff --json`
- **THEN** `repoRoot` 为 `null`，`repos` 列出扫描到的仓库 `rel` 与 `branch`，退出码 0

### Requirement: --debug-diff JSON 字段契约
JSON 对象 MUST 包含这些键：`repoRoot`（仓库外 `null`）、`compare`、`mergeBase`、`base`/`head`（`{label, rev}`）、`gitDiff`、`ignore`（`{path, error}`）、`files`（元素 `{path, oldPath, status, added, deleted, lowAttention}`，`status` 为单字符，零状态按 `M`）、`scope`（`{key, kind}`，不可用时为空串）、`store`（`{path, available, error}`）、`comments`（`{total, open, resolved, outdated, files}`，`files` 元素 `{path, total, open, resolved, outdated}`）。

#### Scenario: 无评论时的 comments 字段
- **WHEN** 当前 scope 没有评论运行 `--debug-diff --json`
- **THEN** `comments` 存在且 `total`/`open`/`resolved`/`outdated` 均为 0，`files` 为 `[]`

#### Scenario: 评论计数与分文件统计
- **WHEN** 当前 scope 有 2 条评论（1 open、1 resolved）运行 `--debug-diff --json`
- **THEN** `comments.total=2`、`open=1`、`resolved=1`、`outdated=0`，`comments.files` 按路径给出各文件分项计数

#### Scenario: store 不可用与评论读取失败
- **WHEN** store 无法打开，或 store 可打开但读取评论失败
- **THEN** 前者输出 `store.available=false` 与非空 `error`、不包含 `comments` 字段且退出码 0；后者 `comments` 只含 `error` 字段且退出码 0

### Requirement: diffwalk doctor 环境体检文本输出

`diffwalk doctor [--json]` SHALL 以只读方式按固定顺序（version、git、delta、repo、ignore、store、bookmarks、claude、env、config、history）检查运行环境。文本模式每项一行 `<name>  <status>  <detail>`，status 取值 `ok`/`warn`/`fail`；存在 `fail` 项时退出码 1，否则 0；未知标志、位置参数退出码 2，`help`/`-h`/`--help` 打印用法退出 0。`doctor` MUST NOT 创建数据库或目录、不运行写入类 git 命令；`store` 检查存在数据库文件时 MUST 实际打开并执行 SQLite quick_check（损坏/不可读/目录占位记为 `fail`）；`ignore` 无法解析配置路径（HOME 与 XDG_CONFIG_HOME 均未设）时记为 `warn`；仓库 HEAD 为 unborn 分支时 detail 标注 `<branch> (unborn)`。

#### Scenario: 仓库内健康环境
- **WHEN** 在 git 仓库内运行 `diffwalk doctor`
- **THEN** 输出含 `git`、`repo`、`ignore`、`store`、`claude`、`env` 检查行，`git` 与 `repo` 为 `ok`，退出码 0

#### Scenario: 非仓库与缺少可选工具
- **WHEN** 在非 git 目录运行 `diffwalk doctor`（PATH 中无 delta）
- **THEN** `repo` 为 `warn` 且说明会打开仓库选择器，`delta` 为 `warn`，退出码 0

#### Scenario: 必需工具缺失失败
- **WHEN** PATH 中没有 `git` 运行 `diffwalk doctor`
- **THEN** `git` 为 `fail`，退出码 1

### Requirement: diffwalk doctor JSON 输出

`diffwalk doctor --json` MUST 输出两空格缩进对象 `{"checks":[{"name":...,"status":...,"detail":...}],"ok":bool}`，`checks` 顺序与文本输出相同，`ok` 当且仅当没有 `fail` 项；退出码与文本模式相同；`--json` 时 stdout 只输出该 JSON。

#### Scenario: JSON 字段与顺序
- **WHEN** 用户运行 `diffwalk doctor --json`
- **THEN** 输出可解析为 JSON，`checks` 依次含 version/git/delta/repo/ignore/store/bookmarks/claude/env/config/history，每项含 name/status/detail，`ok` 与退出码一致

#### Scenario: 只读不建库
- **WHEN** DIFFWALK_HOME 指向空目录运行 `diffwalk doctor` 与 `--json`
- **THEN** `store` 检查为 `ok` 且说明数据库尚未创建，DIFFWALK_HOME 仍为空

### Requirement: diffwalk doctor 支持 --jsonl

`diffwalk doctor --jsonl` SHALL 按固定检查顺序每行输出一个 `{name,status,detail}` 对象（不含外层 `ok` 字段），退出码规则不变（无 fail 为 0，有 fail 为 1，用法错误为 2）；`--jsonl` 与 `--json` 同时使用 MUST 以退出码 2 失败并说明互斥；`doctor` 仍 MUST NOT 创建数据库或目录。

#### Scenario: doctor jsonl 逐行
- **WHEN** 用户运行 `diffwalk doctor --jsonl`
- **THEN** 输出行数等于检查项数并依次为 version/git/delta/repo/ignore/store/bookmarks/claude/env/config/history，每行可解析且含 name/status/detail，退出码与文本模式一致

#### Scenario: doctor jsonl 互斥
- **WHEN** 用户运行 `diffwalk doctor --json --jsonl`
- **THEN** 以退出码 2 失败并说明互斥

### Requirement: doctor 报告 store 表完整性与书签规模
`diffwalk doctor` SHALL 在 `store` 检查中报告必需表的完整性（缺失 `bookmarks`/`marks` 等表时为 `warn` 并在 detail 列出缺失表 `missing: <comma list>`，全部存在时 `ok` 且带 `tables: N/N`），并在 `store` 之后新增 `bookmarks` 检查项：在仓库内且库存在且含 `bookmarks` 表时输出 `<rows> bookmarks in <scopes> scope(s)`（单复数按数量，如 `3 bookmarks in 1 scope`；0 行输出 `no bookmarks`），库不存在输出 `not created yet`，仓库外输出 `no repository`；旧库缺 `bookmarks` 表时 `bookmarks` 为 `warn` 并说明 `missing bookmarks table`；`doctor` MUST 只读、不创建数据库或表。

#### Scenario: 缺书签表的旧库被 warn
- **WHEN** `$DIFFWALK_HOME/diffwalk.db` 是没有 `bookmarks` 表的旧 schema，运行 `diffwalk doctor --json`
- **THEN** `store` 检查 status 为 `warn`、detail 含 `missing: bookmarks`，`bookmarks` 检查为 `warn` 且 detail 含 `missing bookmarks table`

#### Scenario: 有书签的仓库报告规模
- **WHEN** 当前仓库两个 scope 共有 3 个书签，运行 `diffwalk doctor --json`
- **THEN** `bookmarks` 检查 status 为 `ok`，detail 含 `3 bookmarks in 2 scopes`；只有 1 个 scope 时为 `1 scope`

### Requirement: doctor 增加 config 与 history 检查
`diffwalk doctor` SHALL 在 env 之后追加两个只读检查项：`config` 报告全局配置文件路径、
是否存在、能否解析，并以 `key=value (file|env)` 列出覆盖默认值的设定（环境变量优先，非法环境变量值
按默认处理不列出，`NO_COLOR` 报 `theme=mono (env)`；无覆盖为 `; defaults`），
损坏的配置为 warn 并附解析错误（仍列出 env 覆盖）；`history` 报告
`$DIFFWALK_HOME/history.json` 是否存在、输入类型数与条目数（只计入 UI 认识的历史
类型与非空条目），损坏的 JSON 为 fail，
不支持的版本为 warn 并说明不会被覆盖，缺失文件为 ok（`absent`）。`--json`/`--jsonl`
自动包含新检查项；doctor 仍不得创建目录或文件。

#### Scenario: 默认配置与缺失历史
- **WHEN** 未配置 config 文件且无 history.json 时运行 `diffwalk doctor --jsonl`
- **THEN** 输出含 `config` 与 `history` 两项，状态均为 `ok` 且 detail 含 `absent`

#### Scenario: 配置覆盖与历史统计
- **WHEN** 配置文件写有 `layout = unified` 且设置了 `DIFFWALK_THEME=dark`，history.json 有 2 个输入类型共 3 条
- **THEN** `config` 项的 detail 含 `layout=unified (file)` 与 `theme=dark (env)`，`history` 项含 `2 inputs, 3 entries`

#### Scenario: 损坏文件
- **WHEN** history.json 含无效 JSON 或 `version: 2`
- **THEN** 分别为 `fail` / `warn`，doctor 退出码对 fail 为 1、warn 为 0


### Requirement: stats 汇总包含书签分布
`diffwalk stats` SHALL 在当前 scope 有书签时把书签分布纳入输出：`--json` 对象新增 `bookmarks: {total, files}`（files 为有书签的变更文件数），`--by-dir`/`--by-status`/`--by-file` 的每个 JSON 行与 `--jsonl` 行新增 `bookmarks` 计数；text 输出在 bookmarks.total>0 时追加 `bookmarks: N (M files)` 汇总行与表格 `bookmarks` 列；`--sort bookmarks` 按书签数降序排序（ties 按现有规则），无分组时拒绝 exit 2；stats MUST 只读打开数据库且不创建数据库，无书签或数据库不存在时各计数为 0 且旧文本输出逐字节不变。

#### Scenario: 按文件与分组统计书签
- **WHEN** 当前 scope 在 `a.txt` 有 2 个书签、`b.txt` 有 1 个书签，运行 `diffwalk stats --by-file --json` 与 `diffwalk stats --by-dir --json`
- **THEN** 汇总 `bookmarks` 为 `{total:3, files:2}`，fileRows 中 a.txt `bookmarks: 2`、b.txt `bookmarks: 1`，dirs 行 `bookmarks` 为分组内合计

#### Scenario: 无书签保持旧输出
- **WHEN** DIFFWALK_HOME 指向空目录，运行 `diffwalk stats` 与 `diffwalk stats --by-file`
- **THEN** 文本输出与旧版本一致（无 bookmarks 行/列），`--json` 的 bookmarks 各项为 0，且未创建数据库
