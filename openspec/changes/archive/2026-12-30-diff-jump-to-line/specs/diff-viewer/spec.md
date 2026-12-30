# Spec Delta

## ADDED Requirements

### Requirement: diff 页按行号跳转
diff 页 SHALL 接受 `:` 打开行号输入，键入文件行号后按 `Enter` 把行光标跳到 diff 中对应的代码行：先匹配 new 侧行号，未命中再匹配 old 侧行号，折行续行 MUST 归一化到其逻辑行组首行并保持光标可见；命中后关闭输入并清除状态栏提示。输入只接受数字（最多 6 位），非数字键 MUST 被输入框消费而 MUST NOT 触发页面快捷键；`Esc` 取消并保持原光标；空输入按 `Enter` 视为取消。输入态中页脚 MUST 显示 `line <输入>` 徽标与输入提示；关闭 diff、重新加载、打开搜索或进入编辑器/切换页面 MUST 关闭并清空行号输入。未命中任何行号时 MUST 关闭输入并提示 `line N is not in this diff`，不移动光标。键位单一来源表 MUST 新增 `diff-goto-line`（`:`）条目并同步到帮助页、`--help` 与 README。

#### Scenario: 按行号跳转到 new 侧行
- **WHEN** diff 页按 `:`，键入 `3`，按 `Enter`
- **THEN** 行光标移到 new 侧第 3 行对应的代码行并滚动到可见位置，输入态关闭

#### Scenario: 回退匹配 old 侧与未命中
- **WHEN** 输入仅 old 侧存在的行号，或输入 diff 中不存在的行号 `9999`
- **THEN** 前者跳到 old 侧对应行；后者关闭输入并在状态栏提示 `line 9999 is not in this diff`，光标保持原位

#### Scenario: 取消与非数字输入
- **WHEN** 行号输入中按 `Esc`，或键入字母并按 `Enter`
- **THEN** `Esc` 关闭输入并保持光标与文本不变；字母被忽略，数字被保留用于跳转
