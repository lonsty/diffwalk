# Spec Delta

## ADDED Requirements

### Requirement: diffwalk comment review 复核面板文本输出

`diffwalk comment review [--json] [--status open|resolved|outdated]... [--path PATH]... [--author NAME]... [--text SUBSTR]... [--since TIME] [--until TIME] [--base REF] [--head REF] [--compare MODE]` SHALL 从工作树推导当前范围（与 list/summary/mark 相同的 compare 模式、base 自动检测与忽略规则），一次输出该范围的评论与审阅标记联合视图。范围头四行为 `scope   : <key> (<mr|range>)`、`base    : <label>`、`head    : <label>`、`compare : <two-dot|three-dot>`，其后是评论汇总行与审阅汇总行，再按路径升序输出每个变更文件一行。

#### Scenario: 文本复核面板
- **WHEN** 当前范围有 a.txt（已标记已读）和 b.txt（未读），a.txt 有 1 条 open 评论，用户运行 `diffwalk comment review`
- **THEN** 输出含范围头四行、`comments: 1 (open 1, resolved 0, outdated 0)`、`marks   : 2 files · 1 reviewed · 1 unreviewed · 0 low`，文件行 `reviewed    M  a.txt  comments: 1 open, 0 resolved, 0 outdated` 与 `unreviewed  M  b.txt  comments: 0 open, 0 resolved, 0 outdated`，退出码 0

#### Scenario: 无变更文件
- **WHEN** 当前范围没有变更文件，用户运行 `diffwalk comment review`
- **THEN** 范围头与汇总行（marks 计数全 0）之后文件区输出 `no files`，退出码 0

### Requirement: diffwalk comment review 过滤与文件行语义

`diffwalk comment review` 的过滤参数 MUST 只作用于评论计数，文件行 MUST 始终列出全部变更文件且 reviewed 状态不受过滤影响。comment 汇总 MUST 只统计当前变更文件上的评论（已不在变更列表的文件上的评论不计入），使 `comments.total` 始终等于文件行计数之和。文件行格式 MUST 为 `<reviewed|unreviewed>  <status>  <path>  comments: O open, R resolved, X outdated`（低关注文件行尾附 `  low`）；审阅汇总行 MUST 为 `marks   : <files> files · <reviewed> reviewed · <unreviewed> unreviewed · <low> low`；评论汇总行 MUST 为 `comments: <total> (open O, resolved R, outdated X)`。

#### Scenario: 过滤只影响评论计数
- **WHEN** 当前范围 a.txt 有 1 条 resolved 评论，用户运行 `diffwalk comment review --status open`
- **THEN** 文件行中 a.txt 的 comments 计数为 `0 open, 0 resolved, 0 outdated`，但 a.txt 仍在文件列表中，reviewed 状态不变

#### Scenario: 文件离开变更列表后不计入
- **WHEN** a.txt 上有评论，随后 a.txt 被还原使 a.txt 不在当前变更列表中，用户运行 `diffwalk comment review --json`
- **THEN** `comments.total` 为 0 且等于各文件行 comments 计数之和，files 中不含 a.txt

#### Scenario: 路径过滤
- **WHEN** 当前范围有 a.txt 和 b.txt 且各有一条 open 评论，用户运行 `diffwalk comment review --path a.txt`
- **THEN** 评论汇总 total 为 1，b.txt 文件行仍在但 comments 计数全 0，a.txt 的 open 计数为 1

### Requirement: diffwalk comment review 的 JSON 输出

`diffwalk comment review --json` MUST 输出一个对象：`scope`/`base`/`head`/`compare`、`comments`（`total`/`open`/`resolved`/`outdated`）、`marks`（`files`/`reviewed`/`unreviewed`/`lowAttention`）、`files` 数组（每项 `path`/`status`/`reviewed`/`lowAttention`/`comments{open,resolved,outdated}`，按路径升序）；范围无变更文件时 `files` 为 `[]` 且 `marks.files` 为 0；审阅状态 MUST 使用与 TUI/mark 相同的双端 fingerprint 校验，文件内容变化后旧标记不再算已读；`comments.total` MUST 等于过滤后各文件计数之和。

#### Scenario: JSON 字段与计数
- **WHEN** 用户运行 `diffwalk comment review --json`
- **THEN** 输出可解析为 JSON，含 scope/base/head/compare、comments、marks、files，files 每项含 path/status/reviewed/lowAttention 与 comments 三个计数

#### Scenario: 指纹失效后状态变化
- **WHEN** a.txt 被标记已读后内容又被修改，用户运行 `diffwalk comment review --json`
- **THEN** a.txt 的 `reviewed` 为 false，`marks.reviewed` 减少

### Requirement: diffwalk comment review 的错误与只读边界

`diffwalk comment review` MUST 使用与 list/summary 相同的过滤值校验（未知 `--status`、空 `--status`/`--path` 值、空 `--author`/`--text` 值、无效 `--since`/`--until` 值退出码 2），意外位置参数退出码 2，`--scope` 以退出码 2 拒绝；数据库不存在时 MUST 成功输出空评论计数（评论全为 0）而非创建数据库或报错；数据库存在时只读打开，不修改任何评论、范围或标记行。

#### Scenario: 数据库不存在时不建库
- **WHEN** DIFFWALK_HOME 指向空目录，用户运行 `diffwalk comment review` 与 `--json`
- **THEN** 两者均退出 0 且输出中评论计数为 0；DIFFWALK_HOME 仍为空（未创建目录或 diffwalk.db）

#### Scenario: 用法错误
- **WHEN** 用户运行 `diffwalk comment review --scope x`、`diffwalk comment review --status bogus` 或 `diffwalk comment review extra`
- **THEN** 均以退出码 2 失败并写 stderr
