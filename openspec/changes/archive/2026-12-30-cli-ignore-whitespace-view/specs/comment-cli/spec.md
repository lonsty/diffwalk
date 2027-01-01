# Spec Delta

## ADDED Requirements

### Requirement: comment review 支持忽略空白视图

`diffwalk comment review` SHALL 支持 `--ignore-whitespace` 与 `--no-ignore-whitespace`（互斥，同时给出退出码 2），未显式给标志时按 `DIFFWALK_WHITESPACE` 默认；开启时文件行 MUST 只用 `git diff -w` 可见的文件（计数、排序、分页、文本、JSON/JSONL 与 Markdown 清单都基于可见文件），`--json`/`--jsonl` 头行仅生效时带 `ignoreWhitespace: true`。

#### Scenario: review 隐藏仅空白文件
- **WHEN** 当前范围含仅空白改动文件 a.txt 与实质改动文件 b.txt，用户运行 `diffwalk comment review --ignore-whitespace --json`
- **THEN** `files` 只含 b.txt，`marks.files` 为 1，JSON 含 `ignoreWhitespace: true`

#### Scenario: 隐藏文件评论不因忽略空白变 outdated
- **WHEN** 隐藏的仅空白文件 a.txt 上有一条停在原引用行的 open 评论，用户运行 `diffwalk comment review --ignore-whitespace --json`
- **THEN** 文件行不含 a.txt，活动评论计数不把它算作 outdated

#### Scenario: 互斥标志与环境变量默认
- **WHEN** 用户运行 `diffwalk comment review --ignore-whitespace --no-ignore-whitespace`；或 `DIFFWALK_WHITESPACE=1` 运行 `diffwalk comment review --jsonl`
- **THEN** 前者以退出码 2 失败；后者头行带 `ignoreWhitespace: true` 且文件行只含可见文件

### Requirement: comment review --check 计入隐藏文件未解决评论

开启忽略空白视图时，`diffwalk comment review --check` MUST 仍把隐藏的仅空白文件上未解决的 open/outdated 评论算作 pending 并以退出码 1 失败（resolved 不算），与文件已离开变更列表的评论一致；`--markdown` 报告遵循同一退出码。

#### Scenario: check 仍拦截隐藏文件未解决评论
- **WHEN** 隐藏的仅空白文件 a.txt 上有一条 open 评论，用户运行 `diffwalk comment review --ignore-whitespace --check`
- **THEN** 以退出码 1 失败且 `check` 的 open 计数含该评论
