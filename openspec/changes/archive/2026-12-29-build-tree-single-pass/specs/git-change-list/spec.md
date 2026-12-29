# Spec Delta

## ADDED Requirements

### Requirement: 文件树构建不分配路径片段与目录路径串

文件树构建（`diff.BuildTree`）SHALL 通过扫描原路径中的 `/` 位置切出各段名与前缀目录路径，MUST NOT 用 `strings.Split` 分配每文件的片段切片，也 MUST NOT 用 `strings.Join` 为每层目录拼接路径串；生成的树节点（名称、路径、父子关系、目录优先与名称排序）以及 `Annotate` 计数 MUST 与旧实现逐文件一致。

#### Scenario: 嵌套路径与边界路径树结构一致
- **WHEN** 输入包含普通嵌套路径、单层文件、以 `/` 开头或含连续 `//` 的路径以及空路径
- **THEN** 生成的树节点名称、路径、层级顺序与计数与旧的 Split/Join 实现完全一致
