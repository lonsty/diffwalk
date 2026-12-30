# Spec Delta

## ADDED Requirements

### Requirement: 仓库选择器与 Claude 会话行内联高亮并保持字节一致
`renderRepoRow` 与 `renderClaudeRow` 对选中/悬停行 MUST 在行构造阶段通过 `lineBuilder.highlighted(bg)` 一次写入 `SelBg`/`HoverBg` 背景（与文件树行相同机制），MUST NOT 在行构造完成后再次调用 `withHover`/`applyBg` 扫描整行；输出 MUST 与旧实现 `withHover(b.StringPadded(width), selected, hovered, theme)` 在 dark/light/mono 主题、普通/选中/悬停状态与常用宽度下逐字节一致。仓库目录计数标签 MUST 不再经 `fg()` 生成中间字符串，其字节 MUST 与 `fg(theme.Guide, count)` 一致。

#### Scenario: 选中行与旧实现字节一致
- **WHEN** 仓库行或 Claude 会话行以选中、悬停、普通状态在 dark/light/mono 主题与 30/60/100/140 列宽度下渲染
- **THEN** 新输出与 `withHover(StringPadded, ...)` 参考结果逐字节相同，选中行不再额外分配一份整行字符串

#### Scenario: mono 主题无背景
- **WHEN** `NO_COLOR` 使主题无颜色（mono）
- **THEN** 两类行在选中/悬停状态下与普通行输出一致，不写背景序列
