# Proposal: comment CLI 批量删除（多 ID 与 --all 过滤批量 + --dry-run）

## Why

`comment delete` 目前只接受恰好一个 id 且没有 `--dry-run`，而 `resolve`/`reopen` 已支持多 id（空格/comma）原子批量、`--all` + `--status`/`--path`/`--author`/`--text` 过滤、`--dry-run` 预览与 `--json` 输出。agent 清理过期线程（例如全部 outdated 评论、某作者误建的评论）时被迫逐条调用；同时 CLI 批量删除缺预览手段，与成熟 CLI（`git rm --dry-run`、`gh issue delete` 批处理脚本）的“先看后删”习惯不一致。

## What Changes

- `delete` 支持一个或多个 id（空格或逗号分隔，去重保序）并在单个事务内原子删除；任一 id 不存在/不属于本仓库时整批回滚并以退出码 1 失败并指出该 id（复用 `store.MissingCommentError` 语义）。
- `delete --all [--status ...] [--path ...] [--author ...] [--text ...]` 删除评估范围内匹配过滤条件的评论：与 `resolve`/`reopen --all` 相同，需要可派生范围（outdated 状态已知），与显式 id 互斥；`--all` 删除所有匹配项（含 resolved/outdated），与显式 id 模式一致不接受 `--scope`/`--base`/`--head`/`--compare` 等范围标志之外的组合规则与 resolve 对齐。
- `delete` 新增 `--dry-run`：只打印 `<ids> would be deleted by <actor>`（或 `--json` 带 `"dryRun": true`），校验 id 存在性但不写数据库、不改变 scope 活动时间。
- `delete --json` 输出与 resolve/reopen 相同的 `{action, scope, ids, count[, dryRun]}` 形状（action 为 `deleted`）。
- 文本输出保持逐条 `<id> deleted`（dry-run 为 `<id> would be deleted by <actor>`）；无匹配 `--all` 打印 `no comments`（与空结果一致）；usage/README/spec 同步；测试 `TestCommentCLIBulkDelete` 覆盖多 id、原子回滚、`--all` 过滤、dry-run、JSON 与错误码。

## Assumptions

- `--all` 以“所有匹配评论”为目标（不像 resolve/reopen 只选状态不同的项），删除本身无状态前置条件；outdated 状态不用于筛选（`--status outdated` 需要派生范围，与 list/export 一致）。
- 现有单 id 调用（`delete <id> --as Claude`）行为与输出不变。
