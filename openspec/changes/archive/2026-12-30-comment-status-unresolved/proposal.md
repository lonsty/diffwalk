# Proposal: comment CLI --status 新增 unresolved（open + outdated 合并过滤）

## Why

TUI 评论总览页的状态过滤已支持 `unresolved`（open + outdated），但 CLI 的 `--status` 只接受 `open`/`resolved`/`outdated` 三种互斥类型，脚本要筛选“未解决（open 或 outdated）”只能发起两个命令再合并，`comment review --check` 的 pending 计数用的也正是 open+outdated 口径。本轮给所有接受 `--status` 的 comment 子命令补齐 `unresolved`（`list`/`export`/`send`/`summary`/`review`/`delete --all`），与 TUI 语义一致。

## What Changes

- `cliStatusTypes` 接受 `unresolved`（大小写不敏感，可与 open/resolved/outdated 组合，逗号/重复如常）；`unresolved` 匹配状态为 open 或 outdated 的评论（outdated 优先于 resolved，与三态判定一致）；`--status unresolved --status resolved` 等于不过滤（三态全覆盖）。未知值错误文案更新为 `use open, resolved, outdated or unresolved`。
- 所有过滤点（list/export/send/summary/review/delete --all 的 `filterSet` 与 `exportSelection`）按新规则匹配：将 `unresolved` 展开为 `open` 与 `outdated` 两个集合成员（在 `cliStatusTypes` 返回展开后的列表，去重），调用方无需改判定分支；但 `comment review --check` 的 open/outdated 拆分计数不受影响（按实际状态分别计数）。
- `export --status unresolved` 导出 open+outdated（不含 resolved）；`send --status unresolved`：send 只支持 open 的既有规则不变——`send` 仍拒绝任何非 open 状态（含 unresolved），错误文案沿用既有逻辑（检查 `cmdSend` 的 status 校验，确保 unresolved 也给出 only open 提示）。
- completion：所有 `--status(open|resolved|outdated)` 值提示更新为 `--status(open|resolved|outdated|unresolved)`（list/export/send/summary/review/delete）。
- usage/README/主 spec 同步；测试：新增 `cmd/diffwalk/comment_status_unresolved_test.go` 覆盖 list/summary/review/export/delete --all 的 unresolved 过滤、与 resolved 组合等于全量、未知值与空值错误文案、大小写、completion 新值；更新既有未知 status 文案断言（如有）。

## Assumptions

- `unresolved` 是便捷展开，不是第四种互斥类型；`--status=unresolved` 空值错误文案更新为 `(use open, resolved, outdated or unresolved)`。
- `send` 仍只允许 `--status open`（不因 unresolved 放开）。
