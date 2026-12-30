# Spec Delta

## ADDED Requirements

### Requirement: 列表页半页翻页
文件树、仓库选择、Claude 会话选择与 ref picker 页 SHALL 支持半页移动：`PgDn` 或 `Ctrl+D` 向下、`PgUp` 或 `Ctrl+U` 向上，每次移动 `max(1, 当前可见列表行数/2)` 行并把光标夹紧在列表首尾之间，视口跟随光标。ref picker 分支列翻页 MUST 走与逐行移动相同的提交重载路径，提交列翻页 MUST 在接近已加载末尾时触发已有的分页加载。半页移动 MUST NOT 改变审阅标记、过滤条件或选中值。键位单一来源表 MUST 为各列表页新增对应 `*-half-down` / `*-half-up` 条目并同步到帮助页、`--help` 与 README。

#### Scenario: 文件树半页移动与边界
- **WHEN** 文件树有 60 行、可见 10 行，光标在第 0 行时按 `PgDn`
- **THEN** 光标移到第 5 行且仍可见；按 `PgUp` 回到第 0 行；在末行按 `PgDn` 仍停在末行

#### Scenario: 仓库与 Claude 选择页翻页
- **WHEN** 仓库选择页或 Claude 会话选择页光标在顶部时按 `Ctrl+D`
- **THEN** 光标按可见行数的一半下移并夹紧到末尾，列表不越界

#### Scenario: ref picker 列翻页
- **WHEN** ref picker 分支列焦点时按 `PgDn`，或提交列焦点时按 `Ctrl+D`
- **THEN** 分支列光标下移半个可见页并按新分支重载提交；提交列光标下移半个可见页

### Requirement: 文件树 V 键整批切换审阅标记
文件树页 SHALL 接受 `V` 键整批切换当前变更集的审阅标记：存在未审阅文件时 MUST 把变更集内全部文件标记为已审阅，否则 MUST 清空全部已审阅标记；仅对实际变化的路径刷新指纹并持久化，目录计数 MUST 同步更新，非“全部文件”过滤视图 MUST 重建并夹紧光标。状态栏 MUST 提示受影响的文件数量（标记为 `marked N files reviewed`，清空为 `cleared N reviewed marks`，单复数正确）；空变更集或没有标记变化时 MUST 为 no-op。键位单一来源表 MUST 新增 `tree-review-all` 条目并同步到帮助页、`--help` 与 README。

#### Scenario: 一键全部已审阅与清空
- **WHEN** 变更集有 3 个文件且都未审阅，用户按 `V`
- **THEN** 3 个文件全部变为已审阅并持久化，目录计数更新，状态栏显示 `marked 3 files reviewed`；再按 `V` 三个标记清空并显示 `cleared 3 reviewed marks`

#### Scenario: 过滤视图与空树
- **WHEN** review-state 过滤为 unreviewed only 时按 `V`，或变更集为空时按 `V`
- **THEN** 过滤视图按新标记重建且光标夹紧不越界；空变更集不报错、不提示
