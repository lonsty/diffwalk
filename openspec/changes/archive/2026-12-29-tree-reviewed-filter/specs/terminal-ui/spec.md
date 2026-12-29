# Spec Delta

## ADDED Requirements

### Requirement: 文件树按已读状态循环过滤

树页 SHALL 提供按已读状态过滤可见文件的循环开关（全部 → 仅未读 → 仅已读），按键 `u` 切换；过滤与低关注开关、路径过滤可叠加，目录计数、标题统计、`n`/`N` 跳转与空状态 MUST 反映过滤后的可见文件集；reload 后过滤状态保持。键位/帮助/README MUST 由 keymap 单一来源同步生成。

#### Scenario: 切换已读过滤
- **WHEN** 树页按 `u`
- **THEN** 可见文件在全部、仅未读、仅已读之间循环，目录 reviewed/total 与标题计数反映可见集合，无可见文件时显示可清除过滤的空状态，再按 `u` 回到全部
