# Proposal: comment show 支持一次查看多个评论 ID

## Why

`diffwalk comment show <id>` 目前只接受恰好一个 ID。agent 在 `list`/`summary` 之后常需要把若干评论的完整线程（quote、全部消息、状态、outdated）批量拉出来阅读；现在只能逐个调用再拼接。与 `resolve`/`reopen` 已经支持“一个或多个 ID（逗号或空格分隔）”的约定对齐，`show` 也应支持多 ID，保持单 ID 输出完全兼容（文本格式不变；多 ID 时逐块输出并用空行分隔），`--json` 对单 ID 保持输出对象、对多 ID 输出按同样顺序的数组（成熟 CLI 如 `gh` 的批量查看/`git show <rev>...` 习惯）。

## What Changes

- `cmd/diffwalk/comment.go` `cmdShow`：
  - 位置参数用 `splitIDArgs(pf.pos)` 展开（一个或多个，空格或逗号分隔），必须至少一个；重复 ID 去重并保留首次出现顺序。
  - 单 ID：输出与现在逐字节一致（文本与 `--json` 对象）。
  - 多 ID：校验每个 ID 存在（按输入顺序；任一缺失仍以退出码 1 失败并点名该缺失 ID，不输出部分结果）；文本按顺序逐块输出（每块即现有单 ID 输出，块间空一行）；`--json` 输出数组 `[]cliComment`，顺序与输入一致。
  - `--scope`/`--base`/`--head`/`--compare` 语义不变：每个评论都按其自身所属范围 `commentScope` 输出 `scope`，并仅在评估范围等于其所属范围时计算 outdated（单 ID 行为不变；多 ID 时按同一推导范围判断，评属于其它范围的条目 `outdatedUnknown`）。
- 更新 `commentUsage`、README `Comment CLI` 的 show 行与 bullet。
- 不改变 store、其它子命令。

## Assumptions

- 多 ID 输出顺序严格等于参数顺序（先位置参数顺序、组内按逗号顺序，与 `splitIDArgs` 一致）。
- 多 ID 文本块之间一个空行；单 ID 输出末尾仍为一个换行（现有格式）。
- `--json` 多 ID 的空结果不可能出现（至少一个 ID 且缺失会退出 1）；单 ID 仍输出对象而非单元素数组，保持脚本兼容。
