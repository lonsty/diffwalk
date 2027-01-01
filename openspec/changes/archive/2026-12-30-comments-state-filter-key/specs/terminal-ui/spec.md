# Spec Delta

## ADDED Requirements

### Requirement: comments overview f 键切换未处理过滤
comments overview 页面 SHALL 支持 `f` 键在状态过滤 `all` 与 `unresolved`（open+outdated）
之间切换：当前为 `all` 时切到 `unresolved`，否则切回 `all`，切换后可见行与光标按既有
status-filter 规则同步；`s`/`S` 循环顺序 MUST 保持不变。

#### Scenario: f 键切换
- **WHEN** comments overview 当前状态过滤为 all，按 `f`
- **THEN** 只显示未处理（open/outdated）评论，再按 `f` 恢复全部
