# Spec Delta

## ADDED Requirements

### Requirement: comment scopes 支持 --empty 过滤空范围

`diffwalk comment scopes --empty` SHALL 只列出评论数为 0 的已存范围（无评论但仅有 marks 或仅基线记录的范围也算空范围），文本与 `--json` 输出形状与不带 `--empty` 时一致（JSON 数组字段 `key`/`mode`/`kind`/`base`/`comments`/`updatedAt`）；无空范围时文本 MUST 输出 `no empty scopes`，`--json` MUST 输出 `[]`，退出码 0；`--empty` MUST NOT 修改数据库；未知标志或多余位置参数仍以退出码 2 失败。

#### Scenario: 只列出空范围
- **WHEN** 仓库有一个有评论范围和一个仅有标记的空范围，用户运行 `diffwalk comment scopes --empty`
- **THEN** 只输出该空范围（comments 为 0 且 shape 与默认一致），退出码 0

#### Scenario: 无空范围
- **WHEN** 所有已存范围都至少有一条评论，用户运行 `diffwalk comment scopes --empty`
- **THEN** 文本输出 `no empty scopes`，`--json` 输出 `[]`，退出码 0

### Requirement: comment scopes --prune 清理空范围

`diffwalk comment scopes --prune` SHALL 删除本仓库的空范围（评论数为 0，含其 marks、comments 与 messages 行）并必须提供 `--as NAME`；默认清理全部空范围，给出位置参数时只清理这些范围键（不存在的键忽略，但任一键对应有评论的范围 MUST 以退出码 2 拒绝整批且不删除任何数据）；`--dry-run` 只预览不修改数据库；`--json` MUST 输出字段 `action`（`pruned`）/`scope`（空串）/`scopes`（键数组）/`count`/`dryRun`（仅 dry-run 时出现）的对象；文本模式每个键一行（dry-run 为 `<key> would be pruned by <as>`，否则 `<key> pruned by <as>`）；空白位置参数 MUST 以退出码 2 拒绝；无空范围时文本输出 `no empty scopes`，JSON 输出 count 为 0 且 `scopes` 为 `[]`，退出码 0；未给 `--prune` 时使用 `--as` 或 `--dry-run` MUST 以退出码 2 失败。

#### Scenario: 预览与真实清理
- **WHEN** 仓库有空范围，用户运行 `diffwalk comment scopes --prune --as Claude --dry-run` 后运行 `diffwalk comment scopes --prune --as Claude`
- **THEN** dry-run 只打印 `<key> would be pruned by Claude` 且数据库不变；真实运行打印 `<key> pruned` 并删除该范围行及其 marks，之后 `scopes` 不再列出它

#### Scenario: 拒绝清理有评论的范围
- **WHEN** 用户运行 `diffwalk comment scopes --prune --as Claude <有评论范围键>`
- **THEN** 以退出码 2 失败并点名该键，仓库内任何范围均未删除

#### Scenario: JSON 输出与无空范围
- **WHEN** 用户运行 `diffwalk comment scopes --prune --as Claude --json` 且仓库只有有评论范围
- **THEN** 标准输出为 `{"action":"pruned","scope":"","scopes":[],"count":0}`，退出码 0

#### Scenario: 标志依赖校验
- **WHEN** 用户运行 `diffwalk comment scopes --as Claude` 或 `diffwalk comment scopes --dry-run`
- **THEN** 以退出码 2 失败并说明这些标志仅用于 `--prune`
