# Spec Delta

## ADDED Requirements

### Requirement: comment resolve/reopen 支持 --dry-run 预览批量变更

`diffwalk comment resolve` 与 `reopen` SHALL 接受布尔标志 `--dry-run`：按正常执行相同的 ID/`--all`/`--path`/`--author`/outdated 规则计算将被处理的评论集合，但不修改数据库、不刷新范围 `updatedAt`；文本输出 MUST 使用将来时（`<id> would be resolved by <actor>` / `<id> would be reopened by <actor>`；无匹配仍输出 `no open comments`/`no resolved comments`）；显式 ID 缺失 MUST 仍以退出码 1 失败并点名该 ID；`--json` MUST 输出 `{action, scope, ids, count, dryRun: true}`（`dryRun` 仅 dry-run 时出现，正常模式 JSON 不变）；`--as NAME` 仍为必需。

#### Scenario: --all 预览
- **WHEN** 范围内有 2 条 open 与 1 条 resolved 评论，用户运行 `diffwalk comment resolve --all --dry-run --as Claude`
- **THEN** 输出 2 行 `would be resolved`，退出码 0，数据库与范围 `updatedAt` 不变；`--json` 含 `dryRun: true`、`action: "resolved"`、`count: 2` 与对应 `ids`

#### Scenario: 过滤与空匹配预览
- **WHEN** 用户运行 `diffwalk comment reopen --all --dry-run --author Claude --as Claude` 或对无 open 评论的范围运行 `resolve --all --dry-run --as Claude`
- **THEN** 前者只列出 Claude 的 resolved 评论；后者输出 `no open comments`（JSON 为 `dryRun: true, ids: [], count: 0`），均不修改数据库

#### Scenario: 显式 ID 预览与缺失 ID
- **WHEN** 用户运行 `diffwalk comment resolve id1 id2 --dry-run --as Claude`，或包含不存在的 `id`
- **THEN** 前者打印两行将来时输出且数据库未变，退出码 0；后者退出码 1，标准错误点名缺失 ID，其余 ID 未变
