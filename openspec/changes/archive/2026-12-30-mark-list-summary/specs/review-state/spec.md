# Spec Delta

## ADDED Requirements

### Requirement: mark list --count 与 lowAttention 计数
`diffwalk mark list --count` SHALL 只输出计数：文本为 `<N> files`，`--json` 为
`{total,reviewed,unreviewed,lowAttention}`（均为应用 `--reviewed`/`--unreviewed`/
`--low-attention` 过滤后、分页前的计数）；`--count` 与 `--jsonl`、`--stale`、`--scope`
互斥（exit 2）。常规 `mark list --json` SHALL 额外输出 `lowAttention`（全量变更文件中
的低关注文件数）。

#### Scenario: 过滤后计数
- **WHEN** 变更集有 3 个文件（1 个已审、1 个低关注），运行 `diffwalk mark list --count --json --unreviewed`
- **THEN** 输出 `{"total":2,"reviewed":0,"unreviewed":2,"lowAttention":...}`（按未审过滤后的文件数）

#### Scenario: count 与 jsonl 互斥
- **WHEN** 运行 `diffwalk mark list --count --jsonl`
- **THEN** 退出码 2
