# Spec Delta

## ADDED Requirements

### Requirement: 文件树按 outdated 评论过滤
文件树评审状态过滤 SHALL 在 `u`/`U` 循环中新增 outdated 档位：all → unreviewed → reviewed → commented → outdated → all（`U` 反向），标签为 `outdated`。该档位 MUST 只显示存在 至少一个 outdated 评论的文件（依据已加载的 outdated 快照，不修改任何标记或评论），标题统计、可见行与评论改动（解决/删除/重新锚定）后的重建 MUST 保持一致；无可见文件时 MUST 居中显示 `no outdated files` 与 `u show all files` 清除提示。键位单一来源表 MUST 更新 `tree-review-filter` 描述并同步帮助页、`--help` 与 README。

#### Scenario: u 循环到 outdated 只留过期评论文件
- **WHEN** 仓库有 A（outdated 评论）、B（open 评论）、C（无评论）三个改动文件，用户连续按 `u` 到过滤档位为 outdated
- **THEN** 树只显示 A，标题含 `outdated only`，页脚提示 `filter: outdated`；再按 `u` 回到 all 显示全部文件

#### Scenario: 空态与 U 反向
- **WHEN** 仅 B（open 评论）存在时处于 outdated 过滤，或用户在 all 档位按 `U`
- **THEN** 前者显示 `no outdated files` 与 `u show all files`；后者直接进入 outdated 档位

#### Scenario: 评论改动后即时刷新
- **WHEN** 在 outdated 过滤下解决或删除 A 的 outdated 评论
- **THEN** A 随之从可见树中移除（过滤重建），不改动其他文件
