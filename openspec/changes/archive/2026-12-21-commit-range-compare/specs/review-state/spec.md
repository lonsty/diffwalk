# Spec Delta

## ADDED Requirements

### Requirement: commit 比较对象的独立范围身份
单 commit 与连续 commit 区间比较 MUST 各自拥有独立于 ref 范围的 scope key（由基线父提交与最新 commit 派生）并在 scope 元数据中记录 kind 为 `commit` 或 `commits`；其评论与审阅标记 MUST 与任何 ref 范围及其他 commit 区间隔离，互不覆盖。commit 比较 MUST 始终按 two-dot 记录模式与基线。

#### Scenario: 单 commit 评论隔离
- **WHEN** 用户在单 commit 范围创建评论后切换到 ref 范围
- **THEN** ref 范围不显示该评论，两个范围各有独立 scope 与 kind

#### Scenario: 连续区间独立条目
- **WHEN** 用户加载两个不同的连续 commit 区间
- **THEN** 数据库中保留两个独立 scope 条目，评论与标记互不覆盖
