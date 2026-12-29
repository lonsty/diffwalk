# Spec Delta

## ADDED Requirements

### Requirement: 显示宽度测量对纯 ASCII 走字节快速路径

显示宽度测量（`widthOf`）SHALL 在输入的全部字节为 ASCII（可含本项目 SGR 转义序列）时按字节直接计算可见列数，MUST NOT 逐 rune 解码或查询宽字符表；包含非 ASCII 字节时 MUST 回退到原 rune 扫描。任意输入的宽度结果 MUST 与旧实现完全一致。

#### Scenario: 纯 ASCII 与 SGR 串结果一致
- **WHEN** 测量纯文本、含 SGR 颜色转义的 ASCII 串或非 ESC 控制字节串
- **THEN** 返回值与逐 rune 实现一致，且不进入 rune 解码循环

#### Scenario: 非 ASCII 串回退一致
- **WHEN** 输入包含 CJK 字符、PUA 图标、组合字符、emoji 或框线符号
- **THEN** 回退到原 rune 扫描，宽度与旧实现一致
