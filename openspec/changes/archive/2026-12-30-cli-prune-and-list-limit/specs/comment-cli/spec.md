# Spec Delta

## ADDED Requirements

### Requirement: comment list 分页（--limit/--offset）

`diffwalk comment list` SHALL 支持 `--limit N`（最多输出 N 条，N 为正整数）与 `--offset N`（跳过前 N 条，N 为非负整数），在过滤、排序与 `--reverse` 之后对结果切片，并一致作用于文本、`--json`、`--jsonl` 与 `--count` 输出；未给出时 MUST 保持原有输出；非法值（非整数、`--limit 0`、负数）MUST 以退出码 2 失败；分页参数 MUST NOT 改变未分页时可见的排序或过滤结果。

#### Scenario: 分页切片
- **WHEN** 范围有 5 条评论，运行 `diffwalk comment list --limit 2 --offset 1 --json`
- **THEN** 返回按排序后的第 2、3 条共 2 条评论，退出 0

#### Scenario: 与 count 和越界
- **WHEN** 运行 `diffwalk comment list --limit 10 --offset 99 --count`
- **THEN** 输出 `0 comments`，退出 0

#### Scenario: 非法值
- **WHEN** 运行 `diffwalk comment list --limit 0` 或 `--offset -1` 或 `--limit abc`
- **THEN** stderr 报错并以退出码 2 失败
