# Spec Delta

## ADDED Requirements

### Requirement: mark list --path 路径过滤
`diffwalk mark list --path PATTERN`（可重复，glob 语义与 `mark add --path` 相同：
`*`/`?`/`[...]` 单段、`**` 跨段、区分大小写、逗号不拆、多 pattern 并集）SHALL 只列出
匹配的变更文件；`--reviewed`/`--unreviewed`/`--low-attention` 与之取交集，`--sort`/
`--reverse`/`--limit`/`--offset`、`--json`/`--jsonl`、`--count [--json]` 与空白视图均
基于过滤后的文件集，计数为过滤后、分页前；与 `--stale`/`--scope` 互斥（exit 2）；
非法 glob 或缺失值 exit 2；无匹配时输出 `no files`（exit 0）。

#### Scenario: 按路径过滤并计数
- **WHEN** 变更集含 `a.txt`、`sub/b.txt`、`pkg/x_test.go`，运行 `diffwalk mark list --path 'sub/**' --count --json`
- **THEN** 计数只含 `sub/b.txt`（total 为 1）

#### Scenario: 互斥与非法 glob
- **WHEN** 运行 `diffwalk mark list --path 'sub/**' --stale` 或 `diffwalk mark list --path '['`
- **THEN** 均退出 2 并输出错误说明
