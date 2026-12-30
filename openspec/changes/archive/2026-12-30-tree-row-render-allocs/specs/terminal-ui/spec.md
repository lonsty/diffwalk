# Spec Delta

## ADDED Requirements

### Requirement: 文件树选中与悬停行高名单遍写入并保持字节一致
文件树 `renderRow` 对选中/悬停行应用 `SelBg`/`HoverBg` 背景时 MUST 在行内容构造阶段一次写入，MUST NOT 对已格式化整行再做一次 `applyBg` 二次扫描分配；在 `NO_COLOR`（mono）主题下无背景时 MUST 直接返回原始行。优化后的输出 MUST 与旧实现 `withHover(line, selected, hovered, theme)` 在 dark/light/mono 主题、普通/选中/悬停状态及含内部 SGR（`\033[39m`、`\033[0m`、`\033[K`）的行上逐字节一致。

#### Scenario: 选中行与旧实现字节一致
- **WHEN** 对同一文件树行分别以选中、悬停、普通状态在 dark/light 主题下渲染
- **THEN** 新输出与 `applyBg` 参考实现逐字节相同，且选中行不再额外分配一份整行字符串

#### Scenario: mono 主题不写背景
- **WHEN** `NO_COLOR` 使 theme 无颜色（mono）
- **THEN** 选中/悬停行输出与普通行一致，无任何 SGR 背景序列，也不做高温高亮扫描

### Requirement: 文件树状态区评论计数无中间临时字符串
`appendStatusTokens` 构造评论计数 token（含 `✓`/评论计数/`!N`）与低关注/统计 token 时 MUST 直接在栈缓冲/构造器中按颜色前缀写出，MUST NOT 为每个 token 生成 `fg(...)` 中间字符串；生成的状态区文本 MUST 与参考拼接逐字节一致，宽度记录 MUST 正确（simple 标志与宽度计算不变）。

#### Scenario: 状态区 token 字节一致
- **WHEN** 文件分别处于已审阅、有评论（open/resolved/outdated 组合）、低关注与普通状态
- **THEN** 新构造器产出的 token 文本、宽度与 simple 标志与参考实现一致
