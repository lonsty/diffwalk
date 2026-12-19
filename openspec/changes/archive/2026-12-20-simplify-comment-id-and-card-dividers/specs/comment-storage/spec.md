# Spec Delta

## MODIFIED Requirements

### Requirement: 全局唯一评论 ID
系统 SHALL 为每条新评论分配数据库中全局唯一且不复用的不透明 ID，格式为 8 位小写 base32 随机串（如 `7k2m6qxa`），在数据库主键唯一约束下生成；ID MUST NOT 带固定前缀，MUST NOT 依赖顺序计数，MUST NOT 因删除或重新挂载而变化。界面与 CLI 展示评论时 MUST 按创建时间与 ID 稳定排序。

#### Scenario: 新评论获得随机 ID
- **WHEN** 用户创建一条新评论
- **THEN** 评论获得形如 `7k2m6qxa` 的 8 位唯一 ID，创建多条评论时 ID 互不相同且不按数字递增

#### Scenario: 删除后 ID 不复用
- **WHEN** 用户创建并删除评论 `7k2m6qxa` 后再创建新评论
- **THEN** 新评论获得不同的 ID，`7k2m6qxa` 不再出现

#### Scenario: 重新挂载 ID 不变
- **WHEN** 用户把 outdated 评论重新挂载到另一代码行
- **THEN** 该评论沿用原 ID，不获得新 ID
