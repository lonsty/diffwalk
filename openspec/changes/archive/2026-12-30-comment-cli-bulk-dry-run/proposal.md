# Proposal: comment resolve/reopen 支持 --dry-run 预览批量变更

## Why

`diffwalk comment resolve --all` / `reopen --all`（以及多 ID 批量）会一次性修改很多评论；agent 或脚本在真执行前无法确认某组过滤（`--path`/`--author`/`--status` 经由范围推导）究竟会选中哪些评论、哪些因 outdated 被跳过。成熟 CLI（`git clean -n`、`gh`、`kubectl --dry-run`）提供 `--dry-run` 只输出将要变更的 ID 与动作、不改数据库。加 `--dry-run` 让 agent 可以“先看后做”，也便于人工核对批量范围。

## What Changes

- `diffwalk comment resolve` / `reopen` 新增布尔标志 `--dry-run`：
  - 显式 ID 模式：逐 ID 校验存在（缺失仍以退出码 1 点名该 ID，不修改数据库），按正常顺序输出每个 ID 的“将执行”结果；
  - `--all` 模式：按现有过滤（`--path`/`--author`/outdated/状态）算出目标 ID 集合，不调用 `SetResolvedMany`，输出与正常 `--all` 相同结构；
  - 文本输出用将来时：`<id> would be resolved by <actor>` / `<id> would be reopened by <actor>`（无匹配仍输出 `no open comments`/`no resolved comments`；显式 ID 缺失错误文案与正常模式一致）；
  - `--json` 在 `{action, scope, ids, count}` 基础上增加 `dryRun: true`（仅 dry-run 时出现；正常模式 JSON 不变），`ids`/`count` 为将被处理的 ID；不修改数据库、不刷新范围 `updatedAt`。
- 更新 `commentUsage` 与 README `Comment CLI` 段落。
- 不改变其它子命令或正常（非 dry-run）执行路径。

## Assumptions

- `--dry-run` 与显式 ID 和 `--all` 均可组合；`--dry-run` 下仍需 `--as`（与正常执行一致）。
- dry-run 不检查目标评论当前状态（显式 ID 模式即使已 resolved 也报告将 resolve，与正常 `SetResolvedMany` 语义一致——正常执行会对已 resolved 的 ID 照样置 resolved 并更新 resolved_by）。
