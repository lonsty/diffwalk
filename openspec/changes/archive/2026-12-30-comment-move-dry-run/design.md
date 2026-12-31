# Design

- `cmd/diffwalk/comment.go`：
  - `cmdMove`：value/bool flags 加 `dry-run`；校验顺序不变（`--stdin` 分派前 `--dry-run` 透传进 `cmdMoveBatch`）。`dryRun` 时用 `openRepoDBReadOnly()` 打开存储（不创建）；在通过 all 校验（存在、scope、行解析、anchor 冲突）之后，不调用 `db.UpdateAnchor`，直接用当前 `cm`（anchor 为旧值）输出：文本 `would move <id> (<path> <anchor>)`（`comment.LocationShort(&cm)` 原来用 updated，dry-run 用 cm 即可），`--json` 输出 `toCLIComment(cm, spec.key, false, false)`。
  - `cmdMoveBatch`：`dryRun` 时用只读存储打开；循环中已完成全部校验并构造 `updates`，dry-run 时跳过 `db.UpdateAnchors`，按 `rows` 顺序用 `db.GetComment(row.ID)`（或循环中缓存）输出：文本每行 `would move <id> (<path> <anchor>)`，`--json` 输出按输入顺序的评论对象数组。
  - 只读打开：与 resolve dry-run 相同（`openRepoDBReadOnly()`），存储不存在时视为空库——但 move 需要评论存在，所以空库会在 GetComment 报 not found（退出 1），与真实路径一致。
- `cmd/diffwalk/completion.go`：`move` subFlags 加 `--dry-run`。
- `commentUsage` 与 README（move 段）加 `--dry-run` 说明。
- 测试：新增 `cmd/diffwalk/comment_move_dry_run_test.go`：单条 dry-run（文本/JSON、anchor 未改变、只读不创建库）、批量 dry-run（顺序、校验失败回滚式失败、无写入）、`--dry-run` 冲突检测（目标锚点被其他评论占用仍退出 1）、completion 断言。
