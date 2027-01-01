# Spec Delta

## ADDED Requirements

### Requirement: 树页 W 与 diff 页 w 共享忽略空白状态

`w`（diff 页）与 `W`（文件树页）SHALL 读写同一忽略空白状态：任一页切换后两页的标题 badge、变更列表 reload 结果与 `DIFFWALK_WHITESPACE` 初始值语义一致，outdated 状态 MUST 继续按完整变更集推导（隐藏的仅空白文件上的评论不翻转 outdated）。

#### Scenario: 树页切换影响 diff 页
- **WHEN** 用户先按 `W` 隐藏仅空白文件，再打开 diff 页
- **THEN** diff 页标题显示 `[ignore-ws]` 且隐藏文件上的评论未变为 outdated
