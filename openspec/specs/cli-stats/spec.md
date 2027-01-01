# cli-stats Specification

## Purpose

diffwalk stats 只读变更集统计子命令的文本、目录分解与 JSON 输出契约。

## Requirements

### Requirement: diffwalk stats 文本摘要

`diffwalk stats [--by-dir] [--base REF] [--head REF] [--compare MODE]` SHALL 以只读方式从工作树推导变更范围（与 mark/comment 相同的 compare 模式、base 自动检测与忽略规则），不打开或创建数据库。文本输出按固定顺序给出 `files`（总数与 low-attention 数）、`added`、`deleted`、`attention`（非低关注文件数与增删行）、`low`（低关注文件数与增删行）。无变更文件时输出 `no files` 退出 0；`--scope`、未知标志、位置参数退出码 2；帮助 `-h`/`--help` 退出 0（只有首词或 `--help` 计为帮助，`--base help` 仍按分支名解析）；无 main/master/remote 分支时 base 回退到 `HEAD` 与工作树比较；输出不依赖单文件内容指纹。

#### Scenario: 文本摘要与分类
- **WHEN** 变更含普通文件与测试/锁文件，运行 `diffwalk stats`
- **THEN** 输出含 `files     : N (M low-attention)`、`added`、`deleted`、`attention` 与 `low` 行，二者文件数之和等于总数，退出 0

#### Scenario: 无变更
- **WHEN** base 与 head 相同运行 `diffwalk stats`
- **THEN** 输出 `no files`，退出码 0

### Requirement: diffwalk stats 目录分解

`diffwalk stats --by-dir` SHALL 在摘要后追加按首层目录聚合的表格，列为 `dir`、`files`、`added`、`deleted`、`low`；仓库根文件归入 `.`；目录按名称升序；每行 files/added/deleted 之和等于摘要总数；列宽按终端显示宽度计算，宽字符（CJK）目录名保持对齐；行尾无多余空格。未指定 `--by-dir` 时 MUST NOT 输出目录表格。

#### Scenario: 首层目录聚合
- **WHEN** 变更含 `a/x.txt`、`a/b/y.txt` 与根文件 `z.txt`，运行 `diffwalk stats --by-dir`
- **THEN** 输出表格含 `.` 与 `a` 两行，`a` 行 files 为 2，两行之和等于摘要总数

### Requirement: diffwalk stats JSON 输出

`diffwalk stats --json` MUST 输出两空格缩进对象 `{"base":...,"head":...,"baseRev":...,"headRev":...,"compare":...,"files":{"total":N,"lowAttention":M},"added":N,"deleted":N,"attention":{"files":N,"added":N,"deleted":N},"low":{"files":N,"added":N,"deleted":N}}`；`base`/`head` 为展示标签，`baseRev`/`headRev` 为可解析的 commit rev（工作树 head 为空串）；仅在 `--by-dir` 时包含 `dirs` 数组（每项含 `dir`、`files`、`added`、`deleted`、`lowAttention`，按 dir 升序）；`--json` 时 stdout 只输出该 JSON；无变更时计数为 0 且 `dirs` 为 `[]`（`--by-dir` 时）。

#### Scenario: JSON 字段
- **WHEN** 运行 `diffwalk stats --json --by-dir`
- **THEN** 输出可解析为 JSON，含 base/head/compare/files/added/deleted/attention/low/dirs，attention.files + low.files == files.total

#### Scenario: JSON 无 by-dir
- **WHEN** 运行 `diffwalk stats --json`
- **THEN** 输出不含 `dirs` 字段

### Requirement: diffwalk stats 目录排序

`diffwalk stats --by-dir` SHALL 支持 `--sort path|files|added|deleted`（默认 `path`：目录名升序；`files`/`added`/`deleted` 按对应计数降序，并列按目录名升序）与 `--reverse`（翻转最终顺序）；排序 MUST 同时作用于文本表格与 `--json` 的 `dirs` 数组；未知 `--sort` 值 MUST 以退出码 2 失败；未给 `--by-dir` 时 `--sort`/`--reverse` 合法但不产生可见变化。

#### Scenario: 按改动量排序
- **WHEN** 运行 `diffwalk stats --by-dir --sort added`
- **THEN** 目录表按 added 降序排列，并列目录按名称升序

#### Scenario: reverse 与 JSON 一致
- **WHEN** 运行 `diffwalk stats --by-dir --sort files --reverse --json`
- **THEN** `dirs` 数组顺序为 files 升序、并列目录名降序，与文本表格一致

#### Scenario: 未知排序值
- **WHEN** 运行 `diffwalk stats --sort bogus`
- **THEN** stderr 报错并以退出码 2 失败

### Requirement: stats --by-dir 分组深度与 low 排序

`diffwalk stats --by-dir` SHALL 接受 `--depth N`（正整数，默认 1）按路径前 N 段分组，目录名以 `/` 连接，路径段数不足时归入其实际父目录，根文件归入 `.`；默认深度 1 行为不变。`--depth` 不带 `--by-dir`、非正整数或空值 MUST 以退出码 2 失败。`--sort` 接受值 MUST 增加 `low`（按 `lowAttention` 降序，并列按目录名升序），`--reverse` 翻转最终顺序；深度分组与 `low` 排序同时作用于文本表格与 `--json` 的 `dirs` 数组。

#### Scenario: 深度分组
- **WHEN** 变更集含 `internal/ui/a.go`、`internal/ui/sub/b.go`、`internal/git/c.go` 与根文件 `main.go`，运行 `diffwalk stats --by-dir --depth 2 --json`
- **THEN** `dirs` 含 `internal/ui`、`internal/git` 与 `.` 三行，文件计数之和等于总数

#### Scenario: 非法 depth 与组合
- **WHEN** 运行 `diffwalk stats --depth 2`（无 `--by-dir`）或 `diffwalk stats --by-dir --depth 0` / `--depth abc` / `--depth=`
- **THEN** 以退出码 2 失败并输出错误信息

#### Scenario: low 排序
- **WHEN** 运行 `diffwalk stats --by-dir --sort low` 与 `--reverse`
- **THEN** 文本表格与 JSON `dirs` 按 `lowAttention` 降序（并列按目录名升序）排列，`--reverse` 翻转顺序

### Requirement: stats --by-dir 支持 --limit/--offset 分页

`diffwalk stats --by-dir` SHALL 接受 `--limit N`（正整数）与 `--offset N`（非负整数），在 `--sort`/`--reverse` 后对目录表行分页，同时作用于文本表与 `--json` 的 `dirs` 数组；`files`/`added`/`deleted`/`attention`/`low` 汇总 MUST 保持全量，`--json` 显式给出时 MUST 回显 `limit`/`offset`（含 `--offset 0`）。不带 `--by-dir` 时 `--limit`/`--offset` MUST 以退出码 2 拒绝；非法值退出 2；越界页返回空目录行（文本仅表头）并退出 0。

#### Scenario: 排序后分页与全量汇总

- **WHEN** 仓库有 3 个变更目录，用户运行 `diffwalk stats --by-dir --sort files --limit 2 --offset 1 --json`
- **THEN** `dirs` 为按 files 降序排列后的第 2、3 个目录，`files.total` 仍为全部文件数，且 JSON 回显 `limit` 与 `offset`

#### Scenario: 非法值与参数冲突

- **WHEN** 用户运行 `diffwalk stats --limit 1`（无 `--by-dir`）、`diffwalk stats --by-dir --offset -1` 或 `diffwalk stats --by-dir --limit 0`
- **THEN** 均以退出码 2 失败并在 stderr 说明

### Requirement: stats --by-dir 支持 --jsonl 输出

`diffwalk stats --by-dir --jsonl` SHALL 每行输出一个目录对象（`dir`/`files`/`added`/`deleted`/`lowAttention`），顺序遵循 `--sort`/`--reverse`/`--limit`/`--offset`；无目录时无输出并退出 0。`--jsonl` MUST 仅在 `--by-dir` 下可用（否则退出 2），并与 `--json` 互斥（退出 2）。

#### Scenario: 逐行目录对象

- **WHEN** 仓库有 3 个变更目录，用户运行 `diffwalk stats --by-dir --sort files --limit 1 --jsonl`
- **THEN** 输出恰好 1 行 JSON 对象，含 `dir`/`files`/`added`/`deleted`/`lowAttention`

#### Scenario: 非法组合

- **WHEN** 用户运行 `diffwalk stats --jsonl`（无 `--by-dir`）或 `diffwalk stats --by-dir --json --jsonl`
- **THEN** 均以退出码 2 失败并在 stderr 说明

### Requirement: stats --by-dir --sort 支持 avg 与 attention

`diffwalk stats --by-dir --sort` SHALL 额外接受 `avg`（每文件平均改动量 `(added+deleted)/files` 降序，files 为 0 时为 0，交叉相乘比较避免浮点误差，ties 按目录名升序）与 `attention`（非低关注文件数降序，ties 按目录名升序）；未知 `--sort` 的错误提示 MUST 列出全部取值 `path, files, added, deleted, low, avg, attention`。

#### Scenario: 按平均改动量排序

- **WHEN** 目录 a 有 1 个文件改动 10 行、目录 b 有 2 个文件共改动 10 行，用户运行 `diffwalk stats --by-dir --sort avg`
- **THEN** a 排在 b 之前；`--reverse` 翻转最终顺序

#### Scenario: 按 attention 文件数排序

- **WHEN** 两个目录文件数相同但低关注文件数不同，用户运行 `diffwalk stats --by-dir --sort attention`
- **THEN** 非低关注文件更多的目录排在前面，ties 按目录名升序

#### Scenario: 未知排序键

- **WHEN** 用户运行 `diffwalk stats --by-dir --sort bogus`
- **THEN** 退出码 2 且 stderr 列出 `path, files, added, deleted, low, avg, attention`

### Requirement: stats 支持 --by-status 按文件状态分组

`diffwalk stats` SHALL 接受 `--by-status`：按当前变更集文件的显示状态字母（A/M/D/R/C/T 等）分组，每组给出 files/added/deleted/lowAttention；与 `--by-dir` 互斥（退出 2）。`--sort`/`--reverse`/`--limit/--offset`/`--jsonl` 与 `--by-dir` 规则一致（`--jsonl` 与分页要求二者之一）。文本在总计后输出 `status files added deleted low` 表；`--json` 输出 `byStatus: true` 与 `statuses` 数组；`--jsonl` 每行输出一个状态对象。

#### Scenario: 按状态分组输出

- **WHEN** 变更集含新增、修改、删除文件，用户运行 `diffwalk stats --by-status`
- **THEN** 总计后出现状态表，各状态的 files/added/deleted/low 与文件一致

#### Scenario: 互斥与分页排序

- **WHEN** 用户同时给出 `--by-dir` 与 `--by-status`，或对 `--by-status` 使用 `--sort files`/`--limit`/`--jsonl`
- **THEN** 前两种互斥以退出码 2 失败；排序、分页与 JSONL 按与 `--by-dir` 相同规则生效

### Requirement: stats 支持忽略空白视图

`diffwalk stats` SHALL 支持 `--ignore-whitespace` 与 `--no-ignore-whitespace`（互斥，同时给出以退出码 2 失败）；未显式给标志时 MUST 按 `DIFFWALK_WHITESPACE` 环境变量默认（`ignore`/`1`/`true` 大小写与首尾空白不敏感为开启，其余/未设置关闭）。开启时文件列表 MUST 用 `git diff -w` 语义隐藏仅空白改动的文件，摘要、`--by-dir`/`--by-status` 分组、排序、分页、文本与 `--json`/`--jsonl` 都基于过滤后的文件列表；`--json` 生效为 true 时 MUST 带 `ignoreWhitespace: true`（关闭时省略）。

#### Scenario: 环境变量默认开启
- **WHEN** `DIFFWALK_WHITESPACE=1` 且变更集含仅空白改动文件 a.txt 与实质改动文件 b.txt，用户运行 `diffwalk stats --json`
- **THEN** 只统计 b.txt，`files.total` 为 1，JSON 含 `ignoreWhitespace: true`

#### Scenario: 标志覆盖环境变量
- **WHEN** `DIFFWALK_WHITESPACE=1`，用户运行 `diffwalk stats --no-ignore-whitespace --json`
- **THEN** 统计完整变更集（含 a.txt），JSON 不带 `ignoreWhitespace`

#### Scenario: 互斥标志
- **WHEN** 用户运行 `diffwalk stats --ignore-whitespace --no-ignore-whitespace`
- **THEN** 以退出码 2 失败并提示两个标志不能组合

### Requirement: stats 忽略空白标志的补全

bash、zsh、fish 补全脚本 MUST 在 `stats` 的选项提示中包含 `--ignore-whitespace` 与 `--no-ignore-whitespace`；`comment review` 与 `mark list` 的补全 MUST 同样包含这两个标志。

#### Scenario: 补全含忽略空白标志
- **WHEN** 用户运行 `diffwalk completion bash|zsh|fish`
- **THEN** `stats`、`comment:review` 与 `mark:list` 的选项列表都含 `--ignore-whitespace` 与 `--no-ignore-whitespace`

### Requirement: diffwalk stats --path 路径过滤
`diffwalk stats --path PATTERN`（可重复，值整体为一个 glob，不按逗号切分，支持
`--path=PATTERN`）SHALL 只统计匹配任一 PATTERN 的变更文件，匹配语义与
`mark add --path` 一致（`*`/`?`/`[...]` 单段、`**` 跨段、区分大小写）；摘要、
attention/low 拆分、`--by-dir`/`--by-status` 聚合、排序、分页与 `--json`/`--jsonl`
MUST 都基于过滤后的文件集；非法 glob 或缺失值 MUST 以退出码 2 失败；无匹配文件时
文本输出 `no files` 且退出 0。

#### Scenario: 按 glob 过滤统计
- **WHEN** 变更集含 `a.txt` 与 `pkg/b.txt`，运行 `diffwalk stats --path 'pkg/**'`
- **THEN** 摘要只计入 `pkg/b.txt`（files 为 1），`--by-dir` 只出现 `pkg`

#### Scenario: 多个 pattern 取并集且不切分逗号
- **WHEN** 运行 `diffwalk stats --path 'a.*' --path 'pkg/*'` 或 `--path '[a,b].txt'`
- **THEN** 匹配的文件取并集，含逗号的 glob 作为单个 pattern 校验与匹配

#### Scenario: 非法与缺失值
- **WHEN** 运行 `diffwalk stats --path '['` 或 `diffwalk stats --path`
- **THEN** 退出码 2，stderr 说明非法 pattern 或缺失值

### Requirement: diffwalk stats --by-file 文件明细
`diffwalk stats --by-file` SHALL 追加以文件为行的表（`path`、`status`、`added`、
`deleted`、`low`），与 `--by-dir`/`--by-status` 互斥（exit 2）；行支持 `--sort
path|status|added|deleted|low`（path 升序默认、status 按文件列表顺序 A/D/M/R/?、added/deleted 降序、
low 低关注在前，tie 按 path）、`--reverse`、`--limit/--offset` 分页与 `--jsonl`
每行 `{path,status,added,deleted,lowAttention}`；`--json` 增加 `byFile: true` 与
`fileRows` 数组；`--path` 过滤、空白视图与摘要计数同样生效。

#### Scenario: 按 added 排序的文件明细
- **WHEN** 变更集含 `a.txt`(+2 -1) 与 `sub/b.txt`(+1)，运行 `diffwalk stats --by-file --sort added`
- **THEN** 文本表首行为 `a.txt`，次行为 `sub/b.txt`

#### Scenario: 互斥与 JSONL
- **WHEN** 运行 `diffwalk stats --by-file --by-dir` 或 `diffwalk stats --by-file --jsonl`
- **THEN** 前者退出 2；后者每行输出一个 `{path,status,added,deleted,lowAttention}` 对象
