# Design

## 决策

- `cmdList` 解析 flag 增加 `count`；校验：`--count` 与 `--jsonl` 互斥（exit 2），
  与 `--stale`/`--scope` 互斥（exit 2，在对应分支前检查）。
- 计数口径：现有循环在 filters 前统计 Reviewed/Unreviewed 为全量变更文件；
  `--count` 下改为统计过滤后（paging 前）的 `res.Files`：total = len(过滤后)、
  reviewed/unreviewed/lowAttention 从过滤后的行数统计，与 `--json` 的 total 一致。
- `markListResult` 增 `LowAttention int json:"lowAttention"`（plain list --json
  也带该计数，计数覆盖全量变更文件，与 Reviewed/Unreviewed 口径一致）。
- `--count --json` 输出 `markCountResult{Total,Reviewed,Unreviewed,LowAttention}`
  其中 Total/Reviewed/Unreviewed 为过滤后计数；text 输出 `<N> files`。
- 测试：`mark_count_test.go` 覆盖无过滤/RV 过滤/分页/--jsonl 互斥/--stale 互斥/
  --json lowAttention、count JSON 解码。
