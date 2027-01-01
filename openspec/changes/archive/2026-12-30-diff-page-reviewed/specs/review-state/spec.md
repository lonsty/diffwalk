# Spec Delta

## ADDED Requirements

### Requirement: diff 页 v/V 切换审阅标记

diff 页 SHALL 支持 `v` 切换当前文件的审阅标记、`V` 切换整个变更集的所有标记（与树页 `V` 相同逻辑）：`v` MUST 立即更新树节点、目录计数、审阅过滤/排序与持久化存储（只重算该文件指纹），并在状态栏提示 `marked reviewed · <path>` 或 `unreviewed · <path>`；显式切换 MUST 清除打开加载的自动标记状态（在途加载落地后不得再次自动标记）；标记 reviewed 前 MUST 拒绝 diff 加载失败（`diffErr` 非空）或文件内容在渲染后已变化（指纹不一致）的情况，分别提示 `cannot mark reviewed: diff failed` 与 `file changed on disk · r reloads` 且不写库；`V` 在存在未审阅文件时全部标为已审阅并提示 `marked N files reviewed`，否则清空全部标记并提示 `cleared N reviewed mark(s)`。当前文件缺失（`diffPath` 为空或不在变更集）时 `v` MUST 为 no-op；`V` 始终作用于整个变更集。

#### Scenario: diff 页 v 取消已读
- **WHEN** 用户打开 a.txt 的 diff（已自动标为 reviewed）后按 `v`
- **THEN** a.txt 变为 unreviewed、状态栏提示 `unreviewed`，重新打开该文件前 reload 不再视为已审阅，存储中的标记被删除

#### Scenario: diff 页 v 重新标记
- **WHEN** 文件为 unreviewed 时在 diff 页按 `v`
- **THEN** 文件变为 reviewed 并写库，树页目录计数同步

#### Scenario: diff 页 V 全部切换
- **WHEN** 变更集含 2 个文件且仅 1 个已审阅时在 diff 页按 `V`
- **THEN** 两个文件均变为 reviewed，状态栏提示 `marked 1 file reviewed`；再按 `V` 清空并提示 `cleared 2 reviewed marks`

#### Scenario: 显式切换不被在途打开加载覆盖
- **WHEN** 打开文件后 diff 加载尚未落地时用户按 `v` 取消已读
- **THEN** 加载落地后文件保持 unreviewed（不被自动重新标记）

#### Scenario: 加载失败或内容变化时拒绝标记
- **WHEN** diff 加载失败（`diffErr` 非空）或文件指纹与渲染时的快照不一致时用户按 `v` 标记
- **THEN** 不写库、文件保持 unreviewed，并提示 `cannot mark reviewed: diff failed` 或 `file changed on disk · r reloads`
