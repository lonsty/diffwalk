# Proposal: comment CLI 支持 --since / --until 时间过滤

## Why

`comment list/export/summary` 与 `resolve/reopen/delete --all` 已支持按状态、路径、作者、正文过滤，但无法按时间窗口筛选：agent/脚本常需要"只看最近 1 小时的评论"或"某天之后新增的评论"（类似 `gh pr list --search "created:>..."`、`git log --since/--until`、`journalctl --since`）。数据模型里每条评论已保存 `CreatedAt`（`created_at` 列，UTC 毫秒），实现成本只在 CLI 过滤层。

## What Changes

- 新增 `--since TIME` 与 `--until TIME` 两个带值标志（作用于 `list`、`export`、`summary`、`resolve --all`、`reopen --all`、`delete --all`，与 `--status`/`--path`/`--author`/`--text` 同集合、AND 组合；显式 ID 的 `resolve/reopen/delete` 与 `delete --seq` 以退出码 2 拒绝）。
- 时间解析 `parseTimeFilter(sub, flag, raw)`：接受 RFC3339（如 `2026-12-30T08:00:00Z`、带时区偏移）、日期 `YYYY-MM-DD`（按 UTC 解析；`--until` 日期形式取当天结束 `23:59:59.999999999`，`--since` 取当天 `00:00:00`）、相对时长（如 `30m`、`2h`、`7d`、`1w`，相对当前时间往前，仅 `--since`/`--until` 均可，解释为 `now - duration`）以及 `now`；空值、未知格式 MUST 以退出码 2 失败并说明接受的格式。
- 过滤规则：保留 `CreatedAt >= since`（若给出）且 `CreatedAt <= until`（若给出）的评论；`--since` 晚于 `--until` MUST 视为空结果（不作为用法错误）；过滤是无状态纯函数 `filterCommentsByTime(comments, since, until)`。
- `commentUsage` 与 README 说明补充两个标志与格式；新增单测覆盖解析（RFC3339、日期、相对时长、now、空值、非法值）、各命令接线（list/export/summary/resolve --all/delete --all 过滤、显式 ID 拒绝、组合过滤）以及边界（since 含边界、until 含边界、since>until 空结果）。

## Assumptions

- 时间比较基于评论线程的 `CreatedAt`（根评论创建时间），非 `UpdatedAt`；需要"最近活动"场景可组合现有 `--sort updated`。
- 相对时长按解析时刻计算，测试用注入的 `now` 函数或宽松断言避免时钟抖动。
