# Spec Delta

## ADDED Requirements

### Requirement: 按评论 ID 查询所属范围
存储层 SHALL 支持按评论 ID 查询其所属的范围键，查询 MUST 限定在当前仓库；不存在或属于其他仓库的评论 MUST 返回未找到错误而不泄露其他仓库的信息。

#### Scenario: 查询评论所属范围
- **WHEN** 一条评论存在于仓库 A 的范围 `master...feature/x`
- **THEN** 在仓库 A 中按 ID 查询返回 `master...feature/x`，在仓库 B 中查询返回未找到错误
