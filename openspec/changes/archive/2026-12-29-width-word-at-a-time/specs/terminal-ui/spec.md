# Spec Delta

## ADDED Requirements

### Requirement: ASCII 宽度快速路径按字节块跳过普通字符

ASCII 宽度快速路径 SHALL 在非转义状态下遇到连续普通可打印 ASCII 字节块时按块直接累加宽度，MUST NOT 逐字节做边界与状态判断；含转义、控制或高位字节时必须按原逐字节状态机处理，宽度结果 MUST 与旧实现一致。

#### Scenario: 长 ASCII 路径块加速结果一致
- **WHEN** 测量不含转义的长 ASCII 路径、文件名或数字串
- **THEN** 宽度与逐字节实现一致

#### Scenario: 含转义与控制字节仍一致
- **WHEN** 输入混合 SGR 转义、控制字节或非 ASCII 字符
- **THEN** 逐字节状态机与 rune 回退行为不变，宽度一致
