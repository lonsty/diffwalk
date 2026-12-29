# Spec Delta

## ADDED Requirements

### Requirement: 树重建剪枝缓存的基础文件树骨架

文件树重建（`rebuild`）在 `m.files` 路径集合未变化时 SHALL 从缓存的基础树按当前可见性条件剪枝（复用文件节点、仅新建可见目录节点），MUST NOT 每次重新 `diff.BuildTree` 为全部文件分配节点并排序；`m.files` 被替换（reload）或路径集合变化时 MUST 重建基础树。剪枝后的树节点（名称、路径、父子关系、顺序）、目录 `Files`/`Reviewed` 计数、`rows` 与输出 MUST 与从 `visible` 重新 `diff.BuildTree` 的结果完全一致。

#### Scenario: 过滤与已读切换结果与全量建树一致
- **WHEN** 在 `showAll`、路径过滤、已读过滤多种组合下重建树，以及 reload 替换文件列表
- **THEN** 树结构签名、目录计数与可见行与全量 `BuildTree` 一致
