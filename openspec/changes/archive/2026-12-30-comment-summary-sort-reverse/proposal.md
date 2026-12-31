# Proposal: comment summary --sort 扩展（open/resolved/outdated）与 --reverse

## Why

`comment review --sort`、`comment list --sort` 与 `mark list --sort` 都支持 `--reverse`，`stats` 也支持；但 `comment summary --sort` 只有 path/total/updated 且不支持 `--reverse`，无法把“待处理最多/已解决最多/outdated 最多”的文件排到最前，也无法反转顺序。本轮补齐 summary 排序键与 `--reverse`，并与 list/review 的排序语义保持一致（计数降序、路径升序为并列、`--reverse` 翻转最终顺序，文本/jsON/jsonl 同序）。

## What Changes

- `diffwalk comment summary --sort path|total|open|resolved|outdated|updated`（新键 open/resolved/outdated 按对应计数降序，并列 path 升序）与 `--reverse`（翻转最终顺序，含并列）；`--reverse` 只对 summary 生效，位置/过滤/scope 行为不变；未知 `--sort` 值或未知标志退出 2。
- `sortSummaryPaths(paths, key, reverse)` 增加新键与反转；`cliSummarySortKeys` 更新；`cliPathCounts` 已含 Open/Resolved/Outdated 字段（确认 JSON 字段名）。
- completion：`summary` 值补全 `--sort` 加入新值、`--reverse` 标志；`commentUsage` summary 行与说明、README Comment CLI 段更新。
- 测试：`cmd/diffwalk/comment_summary_sort_test.go`：构造 path 多重状态计数（open 多、resolved 多、outdated 多、updated 最新不同文件），验证每个排序键的文本/json/jsonl 顺序与 `--reverse`；未知值退出 2；过滤组合；completion 包含新值。

## Assumptions

- 与 list/review 一致，`--reverse` 简单翻转（并列也反转）；路径默认排序 + `--reverse` 变为降序路径。
- `updated` 键已有（LatestUpdated 降序）；不新增 `--limit/--offset`（summary 是聚合视图）。
