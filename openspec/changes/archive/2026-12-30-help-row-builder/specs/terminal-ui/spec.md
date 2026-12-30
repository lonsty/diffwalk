# Spec Delta

## ADDED Requirements

### Requirement: 帮助页行渲染单 Builder 拼装并保持字节一致

帮助页行渲染（`helpRow`，含 keymap 行与仓库状态图例行）MUST 使用单个预分配 `lineBuilder` 写入 3 空格缩进、Accent 着色的 key 列（按 `helpKeyWidth` 补齐空格）与 Body 着色的描述；输出 MUST 与旧实现逐字节一致（含 mono/自定义主题、空 key/描述、宽或非简单字符 key 与中文/emoji 描述），且不得改变帮助页对齐、换行与过滤结果。

#### Scenario: 逐字节一致
- **WHEN** 对任意 key/描述与主题调用 `helpRow` 并与旧实现参考比较
- **THEN** 字符串完全相同

#### Scenario: 帮助行分配减少
- **WHEN** 运行 `BenchmarkHelpRow`
- **THEN** 每次分配不高于旧参考实现且输出字节不变
