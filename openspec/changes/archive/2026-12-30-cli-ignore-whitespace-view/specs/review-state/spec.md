# Spec Delta

## ADDED Requirements

### Requirement: mark list 支持忽略空白视图

`diffwalk mark list`（普通列表模式）SHALL 支持 `--ignore-whitespace` 与 `--no-ignore-whitespace`（互斥，同时给出退出码 2），未显式给标志时按 `DIFFWALK_WHITESPACE` 默认；开启时 MUST 用 `git diff -w` 语义隐藏仅空白改动的文件，文本/`--json`/`--jsonl`、过滤、排序与分页都基于过滤后的文件，`--json` 仅生效时带 `ignoreWhitespace: true`。

#### Scenario: mark list 隐藏仅空白文件
- **WHEN** 当前范围含仅空白改动文件 a.txt（已标记已读）与实质改动文件 b.txt，用户运行 `diffwalk mark list --ignore-whitespace --json`
- **THEN** 文件数组只含 b.txt，`total` 为 1，JSON 含 `ignoreWhitespace: true`

#### Scenario: 环境变量默认与覆盖
- **WHEN** `DIFFWALK_WHITESPACE=true`，用户运行 `diffwalk mark list --no-ignore-whitespace`
- **THEN** 列表包含完整变更集（含 a.txt），JSON 不带 `ignoreWhitespace`

#### Scenario: 与 stale/scope 冲突
- **WHEN** 用户运行 `diffwalk mark list --stale --ignore-whitespace` 或 `diffwalk mark list --scope KEY --no-ignore-whitespace`
- **THEN** 以退出码 2 失败并提示不能组合

#### Scenario: 写命令不受影响
- **WHEN** `DIFFWALK_WHITESPACE=1`，用户运行 `diffwalk mark add --all` 或 `diffwalk mark clear`
- **THEN** 作用于完整变更集；`--ignore-whitespace` 作为未知标志以退出码 2 失败
