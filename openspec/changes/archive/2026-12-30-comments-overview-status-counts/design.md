# Design: 评论概览标题状态分布

## 决策

- 在 `TitleSegs` 的 detail 中、`only` 后缀之后追加 `· open X · outdated Y · resolved Z`，由 `m.commentsVisible()` 遍历 `m.commentRowStatus(row)` 统计。
- 无评论（0 行）时不追加分布，保持 `0 comments` 简洁；有过滤/状态过滤时分布反映可见行（如 `2 of 3 · unresolved only · open 1 · outdated 1 · resolved 0`）。
- 现有测试断言标题含 `N of M` 与 `<label> only`，追加内容不破坏；新增测试断言分布计数随状态过滤与 resolve/delete 变化。
- README “Comments overview” 段补一句标题分布说明。
