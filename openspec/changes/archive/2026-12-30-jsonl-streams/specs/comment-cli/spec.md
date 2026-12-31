# Spec Delta

## ADDED Requirements

### Requirement: comment review --jsonl 流式输出

`diffwalk comment review --jsonl` SHALL 每行输出一个紧凑 JSON 对象：首行 type 为 `header`（含 scope/base/head/compare、`comments{total,open,resolved,outdated}`、`marks{files,reviewed,unreviewed,lowAttention}`）；随后每个变更文件一行 type 为 `file`（含 path/status/added/deleted/reviewed/lowAttention 与 `comments{open,resolved,outdated}`，顺序与 `--json` 一致）。

#### Scenario: check 末行与退出码
- **WHEN** 存在未审阅文件，运行 `diffwalk comment review --jsonl --check`
- **THEN** 末行 type 为 `check`（含 ok/unreviewed/open/outdated）且 ok 为 false，退出码为 1

#### Scenario: 头行与文件行
- **WHEN** 变更含两个文件，运行 `diffwalk comment review --jsonl`
- **THEN** 共 3 行，首行 type 为 header 且 marks.files 为 2，后两行为 type=file 的文件条目，退出 0

#### Scenario: 互斥标志
- **WHEN** 运行 `diffwalk comment review --jsonl --json` 或 `--jsonl --markdown`
- **THEN** stderr 报错，退出码 2
