# Proposal: mark prune 清理失效审阅标记 + comment list 分页（--limit/--offset）

## Why

两处 CLI 规模化缺口：

1. `diffwalk mark list --stale` 能列出失效审阅标记（fingerprint 变化或路径已离开变更集），但清理它们只有两条路：`mark clear` 会连同仍然有效的标记一起清空，`mark remove <path>` 又拒绝不在变更集里的失效路径。缺少只清失效、保留有效标记的命令。
2. `diffwalk comment list` 在大型范围（数百条评论）下只能一次输出全部条目，脚本/agent 无法翻页读取；成熟 CLI（`gh api --paginate`、`git log -n`）都提供 `--limit`/`--offset`（或等价分页参数）。

## What Changes

- 新增 `diffwalk mark prune [--dry-run] [--json] [--base REF] [--head REF] [--compare MODE]`：
  - 从工作树推导当前范围（与其它 mark 子命令一致），打开只读快照计算失效标记集合（与 `mark list --stale` 同一判定：已存路径中不再通过 fingerprint 校验的，包括已离开变更集的路径）；
  - 非 `--dry-run` 且存在失效标记时，一次 `SaveMarks` 事务删除这些路径的标记，保留仍有效的标记；
  - 文本每行 `<path>  pruned`（dry-run 为 `<path>  would be pruned`），无失效标记输出 `no files`；`--json` 输出 `{action:"pruned", scope, paths, count}`（dry-run 附 `dryRun:true`，paths 恒为数组）；
  - `--dry-run`、无失效标记时不创建数据库/作用域行（只读打开）；未知标志、多余参数、`--scope` 退出 2；未知路径（无法解析）失败时退出 1 并保留原标记不变。
- `diffwalk comment list` 新增 `--limit N` 与 `--offset N`：
  - 在完成过滤、排序与 `--reverse` 之后对结果切片：`--offset N` 跳过前 N 条（默认 0，非负整数），`--limit N` 最多输出 N 条（正整数，空则不限）；
  - 对文本、`--json`、`--jsonl`、`--count` 一致生效（`--count` 统计分页后的条数，便于探测剩余数量）；
  - 非法值（非整数、`--limit 0`、负数）退出 2 并给出可读错误；不影响未给这两个参数时的既有输出。
- 更新 `markUsage`/`commentUsage`、README、completion（`mark prune`、`comment list --limit/--offset`）、spec delta（`review-state` 与 `comment-cli`）；新增测试覆盖 prune 保留/删除/ dry-run/无失效/非法参数/`--scope` 拒绝，以及 list 的 limit/offset 与过滤排序组合、JSON/JSONL/--count 一致性、非法值。

## Assumptions

- prune 只清失效标记，从不删除仍通过校验的标记；作用域保留（即使清空后），与 `mark clear` 一致。
- `--offset` 独立于 `--limit` 可用（只跳过）；两者与 `--reverse`/`--sort` 按“先排序切片后分页”的顺序组合。
