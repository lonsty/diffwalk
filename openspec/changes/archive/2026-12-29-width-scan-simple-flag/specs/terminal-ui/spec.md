# Spec Delta

## ADDED Requirements

### Requirement: 行构造器在同一次宽度扫描中获得简单字符标志

行构造器追加文本 SHALL 在同一次扫描中同时得到显示宽度与“是否所有 rune 都属于简单宽度集合”的标志，MUST NOT 对同一文本再做第二遍 rune 遍历判断是否需要 `vw` 回退；`Width()`、`displayWidth()`、`String()` 的结果 MUST 与旧实现完全一致（含控制字节、0x7f、转义内字节、PUA、组合字符与 emoji）。

#### Scenario: 单次扫描结果与旧两遍扫描一致
- **WHEN** 行构造器追加纯 ASCII、SGR 转义、控制字节、0x7f、CJK、PUA 图标、组合字符或 emoji 文本
- **THEN** 宽度、是否需要 `vw` 重扫与输出字符串与旧的 `widthOf` + 逐 rune 判定一致

#### Scenario: 转义内特殊字节保持等价
- **WHEN** 转义序列内部出现非简单字节或多字节 rune
- **THEN** simple 标志与旧的全串 rune 判定一致
