# Spec Delta

## ADDED Requirements

### Requirement: 渲染填充空格与规则线复用共享字符串且输出字节一致
界面渲染热路径上的空格填充（帧填充、行填充、列表空白行、居中缩进、编辑框尾部填充）与规则线/分隔线重复字符 MUST 通过共享只读字符串切片（`spaceString`/`repeatRule`/`repeatDash`）获得，MUST NOT 在每帧为常见宽度重新调用 `strings.Repeat` 分配新串；超出共享缓存长度时 MUST 回退到与 `strings.Repeat` 一致的结果，n <= 0 MUST 返回空串（有意不 panic）。所有替换点的渲染输出 MUST 与替换前逐字节一致（由既有参考测试与新增 `space_string_test` 保护）。

#### Scenario: 共享空格串与 Repeat 字节一致
- **WHEN** 对 0 到 300 的每个长度调用 `spaceString(n)`、`repeatRule(n)`、`repeatDash(n)`
- **THEN** 返回值与 `strings.Repeat(" ", n)` 等逐一字节相同，且常见宽度下 `spaceString` 不产生分配

#### Scenario: 渲染输出不变
- **WHEN** 渲染文件树、diff、ref picker、页脚与评论卡片
- **THEN** 全部既有参考/基准测试与新增空格串测试通过，帧字节与替换前一致
