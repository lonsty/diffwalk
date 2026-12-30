# Spec Delta

## ADDED Requirements

### Requirement: 页眉标题与页脚键帽提示单 Builder 构造并保持字节一致

页面框架渲染页眉标题（`pageTitle`/`fitPageTitle`）、ref chip 区（`headerChips`/`chipSpanParts`）与页脚键帽提示（`keyHint`/`hintFor`/`hintDescFor`/`hintGroup`）时 MUST 使用单个预分配 `strings.Builder` 写入各段（含主题前景色 SGR 前缀与重置），MUST NOT 通过多层 `fg`/`bold`/`underline` 临时字符串逐段 `+` 拼接；输出结果（含 mono/`NO_COLOR` 空颜色、MR/range/WT/pinned 状态、窄终端 chip 缩名与标题裁剪）MUST 与旧实现逐字节一致，且完整字符（combining grapheme）不得因分段写入被破坏。

#### Scenario: 逐字节一致性
- **WHEN** 对同一模型状态分别调用新实现与旧拼接参考实现渲染标题、chips 与键帽提示
- **THEN** 在所有主题（dark/light/mono/自定义空色）、图标开关、宽度 10–200、hover、编辑侧与 MR/range 组合下字符串完全相等

#### Scenario: 页眉提示构造分配减少
- **WHEN** 运行 `BenchmarkTreeView` 渲染树页一帧
- **THEN** 每帧分配次数不高于改动前且输出字节不变
