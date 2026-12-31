# Spec Delta

## ADDED Requirements

### Requirement: 树路径过滤与评论总览过滤的多词 AND 查询

树页路径过滤与评论总览 `/` 过滤 SHALL 将查询按空白切分为多个不区分大小写的词并执行 AND 匹配：树页要求每个词都是文件路径的子串；评论总览要求每个词至少命中路径、根消息摘要或根作者之一（不同词可命中不同字段）。查询为空或仅空白时 MUST 等同于无过滤；无匹配时 MUST 保持原样提示原查询文本（`no files match "<q>"` / `no comments match "<q>"`）。匹配高亮 MUST 按每个词分别标记并合并重叠或相邻区间；单词查询的行为与高亮 MUST 与既有大小写不敏感子串语义一致。过滤状态、徽标 `filter <query>`、状态过滤组合（AND）与 Esc/Enter 行为 MUST 不变。

#### Scenario: 评论总览多词 AND
- **WHEN** 评论位于 `a.txt`、作者 `Claude`、摘要 `fix renderer`，用户在评论总览输入 `a.txt fix` 或 `a.txt claude`
- **THEN** 只显示该评论行，两个词分别高亮；输入 `b.txt fix` 时无匹配并显示 `no comments match "b.txt fix"`

#### Scenario: 树多词路径过滤
- **WHEN** 树中存在 `alpha/file_1.go` 与 `beta/file_2.go`，用户输入 `alpha file_1`
- **THEN** 只保留 `alpha/file_1.go` 及其目录，两个词分别高亮；输入 `beta file_1` 时无匹配并显示原查询

#### Scenario: 单词与空查询不变
- **WHEN** 用户输入单词语查询或仅输入空白后 Enter/Esc
- **THEN** 匹配集合与高亮位置与旧单子串语义一致，空/空白查询等同无过滤
