# Spec Delta

## ADDED Requirements

### Requirement: 仓库选择页多词过滤

仓库选择页 `/` 过滤 SHALL 将查询按空白切分为不区分大小写的词并全部匹配（每个词命中仓库名或相对路径之一）；匹配仓库仍保留并展开祖先分组目录，标题显示匹配/总数；匹配高亮按每个词标注。

#### Scenario: 多词过滤仓库
- **WHEN** 树含 `Go/R1`、`go/sub/R2`，输入 `go r2`
- **THEN** 只显示 `go/sub/R2`，两个词高亮；输入 `go r1 r2` 无匹配并显示无匹配说明
