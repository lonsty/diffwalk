# Spec Delta

## ADDED Requirements

### Requirement: 基线提交记录单条幂等写入

记录当前比较范围的基线提交 SHALL 通过单条幂等 upsert 完成，MUST NOT 先读取现有基线再决定是否写入；记录后该 scope 的 `base_commit` MUST 等于传入的非空基线值，传入空值 MUST 不覆盖已有基线。

#### Scenario: 记录基线写入一次往返
- **WHEN** 一次 reload 完成并记录解析出的基线提交
- **THEN** 仅执行一条 upsert 语句，scope 的 base_commit 为传入值

#### Scenario: 空基线不覆盖已有值
- **WHEN** 以空 baseCommit 调用记录基线
- **THEN** 已有 base_commit 保持不变
