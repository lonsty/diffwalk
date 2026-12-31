# Proposal: mark list 与 comment review 支持 --limit/--offset 分页

## Why

`comment list` 已有 `--limit N` / `--offset N` 对排序后的结果分页，便于脚本分批处理；`mark list` 与 `comment review` 的文件行只能一次全量输出，大变更集下（例如 1000+ 文件）脚本无法按页拉取，也无法在 `--jsonl` 流上分批消费。本轮给两者补上与 `comment list` 语义一致的分页。

## What Changes

- `diffwalk mark list [--limit N] [--offset N]` 与 `diffwalk comment review [--limit N] [--offset N]`：在过滤与排序（`--sort`/`--reverse`）之后对文件行切片；`--offset` 跳过前 N 行，`--limit` 最多保留 N 行（均作用于文本、`--json` 的 `files`/行数组、`--jsonl` 文件行与 `--markdown` 的 `## Files` 清单；`## Comments` 不截断）。
- 顶层计数（`mark list` 的 `total`/`reviewed`/`unreviewed`，`comment review` 的 `marks.files/reviewed/unreviewed/lowAttention` 与 `comments`）MUST 仍为过滤后全量计数，不被分页截断改变；`comment review --check` 的门禁计数同样不受分页影响（`--check` 只读全量判断）；`mark list --json` 增加 `"limit"`/`"offset"` 字段（仅当显式给出时出现，omitempty）；越界页返回空文件数组（`--jsonl` 无输出，文本 `no files`）。
- 校验：`--limit` 必须为正整数、`--offset` 非负整数（否则退出 2，文案与 comment list 一致前缀为 `diffwalk mark list: ...` / `diffwalk comment review: ...`）；`--limit`/`--offset` 与 `mark list --stale`/`--scope`、`comment review --markdown`（？）——`--markdown` 允许分页文件清单（见上）但 `--comments` 不截断；`mark list --stale`/`--scope` 与 `--limit`/`--offset` 组合退出 2（与 `--sort` 同规则）。
- completion：`mark list` 与 `comment review` 补全加 `--limit`/`--offset`；usage/README/主 spec 同步。
- 测试：新增 `cmd/diffwalk/mark_review_limit_offset_test.go` 覆盖分页顺序、与 sort/reverse 组合、越界页、计数不变、check 不受影响、markdown 文件清单分页、错误值与 stale/scope 冲突、completion。

## Assumptions

- 语义与 `comment list` 完全一致（offset 先于 limit，limit 0 表示不限；`--offset` 超出返回空数组而非错误）。
- `comment review --check` 的分页只影响文本/JSON/Markdown 中展示的文件行，门禁计数与退出码不变。
