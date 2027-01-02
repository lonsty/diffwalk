# Spec Delta

## ADDED Requirements

### Requirement: diff 页 footer 显示当前文件书签计数
diff 页 footer 的 `B` 书签提示 SHALL 在当前文件有书签时把描述显示为 `bookmark (N)`（N 为当前 scope 该文件的锚点数），无书签文件显示 `bookmark`；`B` 切换或 reload 后计数 MUST 即时更新。

#### Scenario: 书签计数提示
- **WHEN** 当前文件有 2 个书签，渲染 diff 页 footer 提示
- **THEN** 提示文本含 `B` 与 `bookmark (2)`；取消一个书签后变为 `bookmark (1)`，全取消后为 `bookmark`
