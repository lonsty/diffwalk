# Spec Delta

## ADDED Requirements

### Requirement: 高亮背景对无转义行走单次包裹快路径

`applyBg`（以及经由 `withHover` 的行选择/悬停高亮）在行内不含任何 `\033` 转义字节时 SHALL 直接输出 `open + line + "\033[49m"`（一次拼接），跳过逐字节 CSI 扫描循环；含 `\033` 的行 MUST 继续走原有逐字节扫描（保留背景参数剥离、reset 后重新声明背景、丢弃 `CSI 0K` 等语义）；两种路径的输出 MUST 与旧实现逐字节一致（含空行、非 ASCII UTF-8、含 ESC 但非 CSI 的行）。

#### Scenario: 无转义行输出一致
- **WHEN** 对空行、纯 ASCII 行、含非 ASCII 字符但无 ESC 的行调用 `applyBg`
- **THEN** 结果为 `open + line + "\033[49m"`，与旧实现逐字节一致

#### Scenario: 含转义行保持语义
- **WHEN** 行含 `\033[31m`、`\033[0m`、`\033[0K`、背景 SGR 或非 CSI ESC 序列
- **THEN** 输出与旧实现逐字节一致，高亮背景在被剥离后于 reset 处重新声明
