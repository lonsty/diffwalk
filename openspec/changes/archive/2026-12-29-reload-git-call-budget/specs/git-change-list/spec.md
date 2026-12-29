# Spec Delta

## ADDED Requirements

### Requirement: reload 与 quick pick 刷新消除重复 git 解析

一次变更列表 reload 与 quick pick 刷新 SHALL 复用已取得的 HEAD 分支名、短哈希与同一 rev/merge-base 的解析结果，MUST NOT 对同一 ref 或 HEAD 在同一轮刷新中重复启动 git 进程；解析结果、MR/range 身份、quick pick 条目与活跃项 MUST 与旧实现一致。

#### Scenario: 同一 reload 内 HEAD 分支只查询一次
- **WHEN** 执行一次 `New` 或 `Reload` 的完整 reload 流程
- **THEN** 同一轮中 `git rev-parse --abbrev-ref HEAD` 最多启动一次，reload 与 quick pick 刷新得到相同的分支名

#### Scenario: HEAD 短哈希与 rev 解析复用
- **WHEN** 快速选择或 ref 解析需要 HEAD 的短哈希或同一 rev 的提交哈希
- **THEN** 复用 HEAD 快照与同一轮解析缓存中的结果，不重复执行 `rev-parse`

#### Scenario: three-dot 基线只计算一次 merge-base
- **WHEN** 比较模式为 three-dot 且 reload 计算变更列表与基线提交
- **THEN** 同一轮只执行一次 `git merge-base`，变更列表与基线提交使用同一结果
