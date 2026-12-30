# Spec Delta

## ADDED Requirements

### Requirement: 评论编辑器撤销与重做
评论编辑器 SHALL 支持撤销（`Ctrl+Z`）与重做（`Ctrl+Shift+Z`，由键解码合成 `KeyCtrlZ`+Alt）：每次修改（键入/粘贴、换行、Backspace/Delete、词删除、行 kill、yank）前记录快照（文本行与光标），连续键入合并为一步，遇到光标移动、换行、删除、撤销/重做等边界时结束分组；撤销恢复上一快照并把当前状态压入重做栈，重做反向恢复；新修改 MUST 清空重做栈；撤销栈 MUST 有上限（200 步，超出丢最旧）。空栈的撤销/重做 MUST 为 no-op。撤销后文本与打开时一致时 `dirty()` MUST 为 false（Esc 不再要求丢弃确认）。键位单一来源表 MUST 新增 `editor-undo` 与 `editor-redo` 条目并同步到帮助页、`--help` 与 README。

#### Scenario: 连续键入一次撤销
- **WHEN** 编辑器内连续键入三个字符后按 `Ctrl+Z`
- **THEN** 三个字符一次全部撤销，光标回到键入前位置；再按 `Ctrl+Z` 回到更早状态

#### Scenario: 重做与新编辑清空重做
- **WHEN** 撤销后按 `Ctrl+Shift+Z`，再键入新字符后再次撤销到分叉点
- **THEN** 第一次重做恢复被撤销文本；新键入清空重做栈，之后不能重做旧分支

#### Scenario: 删除操作可撤销且分组边界正确
- **WHEN** 键入文字、按 `Shift+Enter` 换行、再删除一行后分别按 `Ctrl+Z`
- **THEN** 每次撤销只回退最近一步（删除 → 换行 → 键入），光标随快照恢复
