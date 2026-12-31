# Design

- 新增共享校验/切片助手（comment.go 或新文件 page.go）：
  - `validatePageFlags(sub string, pf parsedFlags) (limit, offset int, ok bool)`：`--limit` 必须正整数（`diffwalk <sub>: --limit needs a positive integer`），`--offset` 非负整数（`--offset needs a non-negative integer`）；
  - `pageStrings`/泛型 `pageRows[T any](rows []T, offset, limit int) []T`（offset >= len 返回空非 nil；offset>0 切片；limit>0 截断）。
- `mark list`：flag 扫描加 `limit`/`offset`；`--stale`/`--scope` 与二者组合退出 2（`--stale cannot be combined with --limit or --offset` / `--scope cannot be combined with --limit or --offset`）；在排序后对 `res.Files` 应用分页；`res.Total` 保持过滤后总数；JSON 增加 `Limit int json:"limit,omitempty"`、`Offset int json:"offset,omitempty"`；文本与 JSONL 用分页后的行。
- `comment review`：flag 扫描加 `limit`/`offset`；校验后对 `res.Files`（排序/翻转后）分页；`res.Files` 用于文本、`--json` 的 files、`--jsonl` 文件行与 Markdown 清单；`Marks.Files/Reviewed/Unreviewed/LowAttention`、`Comments` 与 `Check` 仍为全量；`--markdown` 的 `## Comments` 继续用全量 changed 集合。
- 错误文案前缀用子命令名；与 `comment list` 的 `parseCommentListPage` 复用同逻辑（可让 list 也走新助手，保持文案不变）。
