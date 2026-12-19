# Spec Delta

## MODIFIED Requirements

### Requirement: 评论稳定 ID 与完整行原文
系统 SHALL 为每条评论分配在全局数据库中唯一且稳定的评论 ID（8 位小写 base32 随机串，如 `7k2m6qxa`，无固定前缀），评论编辑、回复、解决/重新打开、重新挂载或重新加载后 MUST 保持不变；评论 MUST 保存评论时目标代码行的完整原文（不包含行号前缀、ANSI 与 diff 标记，不因终端宽度或并排折行被截断）。重新加载与导出、发送 MUST 使用该完整原文判断评论状态并展示引用。评论 ID MUST 在写入数据库后持续可用，供 `diffwalk comment` CLI 引用评论。

#### Scenario: 创建评论分配 ID 与完整原文
- **WHEN** 用户在 diff 代码行创建评论
- **THEN** 评论获得一个形如 `7k2m6qxa` 的唯一 ID，并保存该代码行的完整原文；终端宽度不足以完整显示该行时保存的原文仍为完整一行

#### Scenario: 重新挂载后 ID 不变
- **WHEN** 用户把一条 outdated 评论重新挂载到新的代码行
- **THEN** 该评论沿用原 ID，不再获得新 ID
