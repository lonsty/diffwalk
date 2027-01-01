# Spec Delta

## ADDED Requirements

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
