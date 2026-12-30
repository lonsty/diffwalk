# Spec Delta

## ADDED Requirements

### Requirement: comment delete 支持多 ID 原子批量
`diffwalk comment delete` SHALL 接受一个或多个评论 ID（空格或逗号分隔，重复 ID 去重并保持首次出现顺序），并在单个事务中原子删除全部线程及其消息；任一 ID 不存在或不属于当前仓库时 MUST 整批回滚、不修改任何评论或 scope 活动时间，并以退出码 1 失败且错误信息包含该缺失 ID。文本输出 MUST 为每行 `<id> deleted`；`--json` MUST 输出 `{action, scope, ids, count}`（`action` 为 `deleted`，`scope` 为所有 ID 共享的 scope，不共享时为空）；未给 ID 与多余参数 MUST 以退出码 2 失败。

#### Scenario: 多 ID 原子删除
- **WHEN** 用户运行 `diffwalk comment delete c1,c2 c3 --as Claude` 且三个 ID 都存在
- **THEN** 三条线程与其消息被删除，输出三行 `<id> deleted`，`--json` 返回 `count: 3` 与对应 `ids`

#### Scenario: 缺失 ID 整批回滚
- **WHEN** 用户运行 `diffwalk comment delete c1 missing --as Claude`
- **THEN** 退出码 1，标准错误指出 `missing` 且整个批次回滚，`c1` 仍存在

### Requirement: comment delete 支持 --all 过滤批量
`diffwalk comment delete --all` SHALL 删除评估范围内匹配 `--status`/`--path`/`--author`/`--text` 过滤条件的全部评论（含 resolved 与 outdated）。`--all` MUST 与显式 ID 互斥、需要可派生范围（outdated 状态未知的显式 `--scope` 以退出码 1 失败）、空值与未知 `--status` 以退出码 2 失败；无匹配时文本输出 `no comments`、`--json` 返回空 `ids` 数组。显式 ID 模式 MUST 拒绝 `--scope`/`--base`/`--head`/`--compare`/`--status`/`--path`/`--author`/`--text`（退出码 2，错误指出仅适用于 `--all`）。

#### Scenario: --all 按过滤删除
- **WHEN** 用户运行 `diffwalk comment delete --all --author Claude --path dir --as Claude`
- **THEN** 仅 `dir` 下作者为 `Claude` 的评论被删除，其他评论保留

#### Scenario: 显式 ID 模式拒绝批量标志
- **WHEN** 用户运行 `diffwalk comment delete c1 --path dir --as Claude` 或 `diffwalk comment delete c1 --status open --as Claude`
- **THEN** 退出码 2，标准错误指出该标志仅适用于 `--all`

### Requirement: comment delete 支持 --dry-run 预览
`diffwalk comment delete` SHALL 接受 `--dry-run`（显式 ID 与 `--all` 两种模式均可）：只校验 ID 存在性或过滤结果并输出将删除的评论，MUST NOT 删除任何评论或更新 scope 活动时间。文本输出 MUST 为每行 `<id> would be deleted by <actor>`；`--json` MUST 输出与正常模式相同形状的对象并附加 `"dryRun": true`（正常模式无此字段）；显式 ID 缺失时 MUST 仍以退出码 1 失败并指出该 ID。

#### Scenario: dry-run 预览
- **WHEN** 用户运行 `diffwalk comment delete c1 --dry-run --as Claude --json`
- **THEN** 输出 `dryRun: true` 与 `ids: [c1]`，数据库中 `c1` 仍存在；文本模式输出 `c1 would be deleted by Claude`

#### Scenario: dry-run 不触碰 scope 活动时间
- **WHEN** 用户对其他范围较新的评论运行 `delete --all --dry-run`
- **THEN** `scopes` 列表中各范围的更新时间保持不变
