# Spec Delta

## ADDED Requirements

### Requirement: 行构造器复用缓存的前景 SGR 前缀

行构造器（`lineBuilder`）为纯文本着色 SHALL 使用按颜色字符串缓存的前景 SGR 前缀直接写入输出并增量累加文本宽度，MUST NOT 为每次着色重新解析颜色并拼接完整着色字符串后再扫描转义序列测宽；输出字节序列与行宽 MUST 与 `add(fg(color, text))` 完全一致（含 256 色、`#rrggbb`、空色、非法色与内置主题切换）。

#### Scenario: 行构造着色输出与 fg 拼接一致
- **WHEN** 文件树、仓库选择器或 Claude 会话行渲染器以未样式化文本调用 `lineBuilder.addColored`
- **THEN** 构造出的行与逐次 `add(fg(color, text))` 的字节输出和 `Width()` 完全相同

#### Scenario: 内置主题与特殊颜色前缀缓存正确
- **WHEN** 主题为 dark、light 或 mono，或颜色为 256 色索引、`#rrggbb`、空串、非法字符串
- **THEN** 缓存前缀与 `sgrFgOpen` 逐项一致，无前缀时退化为纯文本追加

#### Scenario: 含宽字符与图标文本宽度不漂移
- **WHEN** 着色文本包含 PUA 图标、CJK 字符、组合字符或 emoji
- **THEN** 行宽与旧路径一致，分隔符与右侧状态区对齐不变
