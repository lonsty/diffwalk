# Spec Delta

## ADDED Requirements

### Requirement: 显示宽度测量单遍扫描含非 ASCII 的串

显示宽度测量（`widthOf`）SHALL 用一个字节驱动循环完成全部扫描，ASCII 字节直接处理、仅在遇到高字节时解码该 rune，MUST NOT 先扫描纯 ASCII 前缀失败后再从头用 rune 循环重扫；任意输入（含 0x7f、控制字节、CSI 转义、非法 UTF-8、PUA/组合字符/emoji）的宽度结果 MUST 与旧实现一致。

#### Scenario: 含非 ASCII 字符的串只扫描一遍
- **WHEN** 测量包含 `✓`、PUA 图标、CJK 字符或 emoji 的行
- **THEN** 宽度与旧实现一致，不再先走 ASCII 快速路径失败后重扫

#### Scenario: ASCII 快速路径保持加速
- **WHEN** 测量纯 ASCII 或含 SGR 转义的 ASCII 串
- **THEN** 仍按 8 字节普通可打印块跳过字节状态机，结果不变

#### Scenario: 特殊字节与转义语义不变
- **WHEN** 输入含 0x7f、控制字节、CSI 转义或在 ESC 后跟多字节 rune
- **THEN** 宽度与旧 rune 实现完全一致

## MODIFIED Requirements

### Requirement: 显示宽度测量对纯 ASCII 走字节快速路径

显示宽度测量（`widthOf`）SHALL 在输入的全部字节为 ASCII（可含本项目 SGR 转义序列）时按字节直接计算可见列数，MUST NOT 逐 rune 解码或查询宽字符表；包含非 ASCII 字节时 MUST 在同一个单遍字节驱动扫描中仅对高字节解码 rune，MUST NOT 先扫描 ASCII 前缀后再从头用 rune 循环重扫。任意输入的宽度结果 MUST 与旧实现完全一致。

#### Scenario: 纯 ASCII 与 SGR 串结果一致
- **WHEN** 测量纯文本、含 SGR 颜色转义的 ASCII 串或非 ESC 控制字节串
- **THEN** 返回值与逐 rune 实现一致，且不进入 rune 解码循环

#### Scenario: 非 ASCII 串回退一致
- **WHEN** 输入包含 CJK 字符、PUA 图标、组合字符、emoji 或框线符号
- **THEN** 同一次扫描中解码高字节 rune 并计数，宽度与旧实现一致

### Requirement: ASCII 宽度快速路径按字节块跳过普通字符

ASCII 宽度快速路径 SHALL 在非转义状态下遇到连续普通可打印 ASCII 字节块时按块直接累加宽度，MUST NOT 逐字节做边界与状态判断；含转义、控制或高位字节时 MUST 按单遍字节状态机逐字节处理（高字节仅用于解码该 rune 的宽度），宽度结果 MUST 与旧实现一致。

#### Scenario: 长 ASCII 路径块加速结果一致
- **WHEN** 测量不含转义的长 ASCII 路径、文件名或数字串
- **THEN** 宽度与逐字节实现一致

#### Scenario: 含转义与控制字节仍一致
- **WHEN** 输入混合 SGR 转义、控制字节或非 ASCII 字符
- **THEN** 逐字节状态机与高字节 rune 解码行为不变，宽度一致
