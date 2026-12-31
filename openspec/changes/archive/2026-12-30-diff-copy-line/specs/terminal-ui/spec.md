# Spec Delta

## ADDED Requirements

### Requirement: diff 页键位表新增 diff-copy-line

键位单一来源表 MUST 新增 `diff-copy-line`（`C`，diff 上下文），帮助页、`--help` 与 README 键位块 MUST 经同一来源生成并包含该条目；diff 页底部 idle 提示行 MUST 保持既有键位集合不变（100 列宽下 `Y send` 与 `? help` 仍完整可见），`C` 通过帮助页与 README 发现；原 `c`（切换 compare 模式）保持不变。

#### Scenario: 帮助与 README 含复制行键位

- **WHEN** 查看帮助页、`diffwalk --help` 与 README 键位表
- **THEN** 均包含 `C` 复制当前代码行的条目
