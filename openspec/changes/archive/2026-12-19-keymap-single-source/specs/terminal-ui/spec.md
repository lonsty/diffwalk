# Spec Delta

## ADDED Requirements

### Requirement: 键位文案单一来源
系统 SHALL 维护一张统一的键位表作为键位文案的唯一数据源，每条键位包含唯一 ID、键名、页脚短说明、帮助长说明与所属分区。页脚空闲与上下文键帽提示、`?` 帮助页以及 `--help` 的键位段落 MUST 由该表派生，键位表与页脚/帮助/`--help` 三处的键名与短称谓 MUST 保持一致；`m` 键在所有文案中的称谓 MUST 统一为 `outdated`，MUST NOT 混用 `reattach` 称呼。新增或修改键位时 MUST 只改键位表一处。

#### Scenario: 页脚提示来自键位表
- **WHEN** 任一页面渲染空闲页脚或上下文键帽提示
- **THEN** 其键帽与说明文字取自键位表中对应条目的短说明，测试可逐条核对

#### Scenario: 帮助页与 --help 与键位表一致
- **WHEN** 用户打开 `?` 帮助页或运行 `diffwalk --help`
- **THEN** 两处列出的 diff 页 `m` 键说明都称其为 outdated 评论处理模式，不出现 `reattach` 称谓；两处都包含所有已声明键位的说明

#### Scenario: 键位 ID 唯一
- **WHEN** 检查键位表定义
- **THEN** 每个条目的 ID 唯一，且所有被页脚声明的键位 ID 都在表中存在
