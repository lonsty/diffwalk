# Spec Delta

## ADDED Requirements

### Requirement: 状态区 token 构造时记录宽度并在拼接、fit、右对齐中复用

文件树行状态区（`renderRow`）SHALL 在构造每个状态 token 时记录其显示宽度（`statusToken`），并在整区宽度求和、窄宽度 `fit` 截取、整区拼接与右对齐中复用记录宽度，MUST NOT 对同一 token 或 join 后的简单整区反复调用 `vw`/`widthOf` 重扫（遇非简单 rune 时允许一次性 `vw` 校正以与旧实现一致）；拼接文本、fit 丢弃顺序、右对齐列位置与输出字节 MUST 与旧实现完全一致。

#### Scenario: 各类行与宽度下状态区输出一致
- **WHEN** 文件行包含 reviewed、comment count（含 Nerd Font 评论图标与关闭图标回退）、outdated 警告、low、diff stat 任意组合，以及不同宽度、主题、图标开关、hover 与选中态
- **THEN** 整区文本、右对齐位置、裁剪/丢弃顺序与旧实现逐字节一致
