# Proposal: mark list --path glob 过滤与 --count 兼容

## 背景

`mark add/remove --path PATTERN`（第 279 轮）与 `stats --path`（第 284 轮）已支持
gitignore 风格 glob 选择变更文件，但 `mark list` 只能按 `--reviewed/--unreviewed/
--low-attention` 过滤，无法"只看 `internal/**` 的审阅状态"或统计某路径剩余的未审文件；
`mark list --count` 也无法限定路径。审阅者常在 mark 与 stats 间切换，语义应一致。

## 目标

- `diffwalk mark list --path PATTERN`（可重复，glob 语义与 `mark add/remove --path`、
  `stats --path` 完全一致，复用 `extractMarkPaths`/`validateMarkGlob`/`matchMarkGlob`，
  逗号不拆、多 pattern 并集）：只列出匹配的变更文件；与 `--reviewed`/`--unreviewed`/
  `--low-attention` 取交集，与 `--sort`/`--reverse`/`--limit`/`--offset`、
  `--json`/`--jsonl`、`--count [--json]`、空白视图选项组合均生效（计数为过滤后、
  分页前）。不匹配任何文件时输出 `no files`（exit 0），`--json` 的 files 为空数组、
  计数为 0。
- 与 `--stale`、`--scope` 互斥（exit 2：它们读存储而非变更集，路径过滤无意义）；
  非法 glob / 缺失值 exit 2；`--help` 优先于 `--path` 缺失值（与 stats 一致）。
- 摘要计数 `reviewed/unreviewed/lowAttention` 与 `--count` 按过滤后集合重新计算；
  同时给出 `pathFilter`？否——JSON 字段不变，仅过滤 files 与计数，避免破坏现有契约。
- 更新 mark usage / README Mark CLI / completion（mark list 加 `--path`）、
  review-state + cli-completion spec delta；新增 `cmd/diffwalk/mark_list_path_filter_test.go`。

## 非目标

- 不改 `mark add/remove --path`、`stats --path` 和 comment 的 `--path` 语义；
  `--stale`/`--scope` 不支持路径过滤。
