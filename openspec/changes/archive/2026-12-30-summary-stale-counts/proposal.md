# Proposal: comment summary 新增 --stale 分组与 --by-author 默认作者排序

## 背景

`diffwalk comment summary` 已支持 `--by-dir [--depth N]` 与 `--by-author` 聚合，
`comment review` 有 outdated 概念但 summary 聚合里没有"过期评论"的独立视图；
用户提到"stale" 时通常想一次看到哪些文件/目录/作者名下堆积了 outdated 评论。
另外 `--by-author` 默认仍按作者名排序（虽然 `--sort author` 可用），但目录/路径默认
按名字，对作者聚合按评论量更直观（与 `comment scopes` 默认按活跃度一致）。

## 目标

- `comment summary` 新增 `--stale [--depth N]`：按路径（`--stale`）或目录
  （`--stale --depth N`）聚合仅统计 outdated 评论，复用现有排序键（`files`
  不适用，沿用 path/total/open/resolved/outdated/unresolved 中适用于 outdated 的键）、
  `--reverse`、`--json`/`--jsonl`、分页与过滤。
- `--json` 新增 `"stale": true` 布尔（omitempty）；`--jsonl` 每行 shape 保持不变（数值即 outdated 汇总）。
- 文本输出沿用现有三态行，并在 `total:` 行后增加 `stale: <N> outdated` 行。
- README comment CLI 与 usage 说明；新增测试 `cmd/diffwalk/summary_stale_test.go` 覆盖文本、
  JSON/JSONL、stale 过滤与目录聚合、参数互斥（`--stale` 与 `--by-author`）。

## 非目标

- 不改变 outdated 判定规则；不改变现有 `--by-dir`/`--by-author` 输出。
