# Spec Delta

## ADDED Requirements

### Requirement: 快捷项刷新避免重复解析 ref

ref 快捷栏刷新 SHALL 复用一次解析得到的 commit 结果完成去重、`Resolved` 元数据与 active 判定，MUST NOT 对同一个 ref 在单次刷新内重复执行 `rev-parse` 或等价解析命令。刷新得到的快捷项集合、顺序、标签与 active 标记 MUST 与一次性解析的结果一致。

#### Scenario: 单次刷新不重复解析同一 ref
- **WHEN** 变更列表重新加载触发一次 ref 快捷栏刷新
- **THEN** 对 base/head 与每个快捷项的 ref 只解析一次（或批量解析），不出现逐项重复的 `rev-parse` 进程

#### Scenario: 结果保持一致
- **WHEN** 快捷栏刷新后比较 active 标记、标签与顺序
- **THEN** 与原有逐项解析实现的结果完全一致，历史过短的 last n 项仍被隐藏
