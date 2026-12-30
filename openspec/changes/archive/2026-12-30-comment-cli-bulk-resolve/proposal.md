# Proposal: comment resolve/reopen 支持多个评论 ID 与 --all 范围批量操作

## Why

Agent 一次修复往往解决同一文件或整个范围的多个评论线程；目前 `diffwalk comment resolve <id>` / `reopen <id>` 只接受单个 id，需循环调用。成熟 CLI 支持批量操作（`gh pr comment` 批量、`git branch -D a b c`）；提供多 id 与范围批量入口可减少脚本循环与 TUI 刷新次数。

## What Changes

- `diffwalk comment resolve` 与 `reopen` SHALL 接受一个或多个评论 ID（位置参数多个或逗号分隔）；所有 ID 在同一数据库事务中更新（任一 ID 不存在则整批不修改并以退出码 1 报错，报告未找到）。
- 新增 `--all`（与 `--scope`/`--base`/`--head`/`--compare` 范围标志组合，互斥于显式 id 列表）：对该范围内当前 open 评论执行 resolve，或对 resolved 评论执行 reopen；不匹配的评论跳过；输出计数与被操作的 id 列表（文本模式每行 `<id> resolved by <name>` 或汇总 `resolved N comment(s): id1, id2`），`--json` 输出 `{action, scope, ids, count}`；`--all` 需要范围可推导（与 `list --status` 相同规则）且无匹配时输出 `no open comments` / `no resolved comments` 退出码 0、不修改数据库。
- `resolve`/`reopen` 仍要求 `--as NAME`，记录 source 为 claude。
- 更新 `commentUsage`、README Comment CLI 用法与说明、`comment-cli` 规范；补测试（多 id、逗号、混合不存在整批回滚、`--all` 文本/JSON、互斥标志、范围无匹配、`--as` 缺失）。

## Assumptions

- `store` 新增批量事务方法 `SetResolvedMany(ids []string, resolved bool, actor Actor) ([]comment.Comment, error)`，单个事务内逐条检查存在性，缺失返回 `ErrCommentNotFound` 并回滚；现有 `SetResolved` 调它或保留。
- `--all` 在 CLI 端用 `outdatedMap` 计算 outdated 状态后筛选 open/resolved（open=未 resolved 且未 outdated；resolved=resolved 且未 outdated，outdated 评论不参与 --all，避免误解决过时线程；与 TUI 三类型口径一致）。
