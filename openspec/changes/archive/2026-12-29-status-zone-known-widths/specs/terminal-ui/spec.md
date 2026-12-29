# Spec Delta

## ADDED Requirements

### Requirement: 固定状态 token 按已知宽度构造且无评论文件快速跳过计数

状态区固定文本 token（reviewed `✓`、low `low`、dimmed diff stat、非 dimmed diff stat）SHALL 以已知宽度直接构造（`makeStatusTokenKnown`），MUST NOT 再调用 `widthOfSimple` 扫描；`fileCommentCounts` SHALL 在文件既无评论又无 outdated 记录时返回零值计数，MUST NOT 遍历空 map。token 文本、宽度、状态区拼接与行输出 MUST 与旧实现逐字节一致。

#### Scenario: 固定 token 与无评论文件输出一致
- **WHEN** 文件行包含或不含 reviewed/low/comment/diff stat，主题与图标开关不同
- **THEN** token 文本与宽度、整区文本与 `renderRow` 输出与旧实现一致，无评论文件计数为零值且无额外分配
