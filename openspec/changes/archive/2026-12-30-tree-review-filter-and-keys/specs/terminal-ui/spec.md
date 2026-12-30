# Spec Delta

## ADDED Requirements

### Requirement: 树页评审过滤包含 commented 状态

树页 `u`/`U` 评审过滤 MUST 循环四种状态 all → unreviewed → reviewed → commented（`U` 反向）；`commented` 状态 MUST 只显示有任意状态评论（open、resolved 或 outdated）的文件，并与路径过滤、low-attention 开关同时满足（AND）；过滤标签 MUST 为 `commented` 并体现在树标题（`commented only`）与页脚提示（`filter: commented`）；当没有可见评论文件时空态 MUST 显示 `no commented files` / `the tree shows only files with comments` / `u show all files`；评论新增、删除、解决或外部重读导致文件评论集合变化时，`commented` 过滤的可见行 MUST 随之刷新；`u`/`U` 与其它过滤状态的行为 MUST 不变。

#### Scenario: 循环与过滤
- **WHEN** 树页依次按 `u` 四次（从 all 开始）或按 `U` 一次
- **THEN** 标签依次为 unreviewed、reviewed、commented、all（`U` 从 all 直接到 commented），树行仅显示选中状态的文件，commented 仅保留有评论的文件

#### Scenario: 组合过滤与空态
- **WHEN** 用户设置路径过滤后再切到 commented，或在没有评论的变更集中切到 commented
- **THEN** 前者只显示路径匹配且有评论的文件；后者显示 `no commented files` 空态并提示 `u show all files`

#### Scenario: 评论变化刷新
- **WHEN** commented 过滤开启时给一个原本无评论的文件新增评论或删除其最后一条评论
- **THEN** 该文件从树行中出现或消失
