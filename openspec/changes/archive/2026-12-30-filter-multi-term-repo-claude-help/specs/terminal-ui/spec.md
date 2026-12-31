# Spec Delta

## ADDED Requirements

### Requirement: 仓库选择页、Claude 选择页与帮助页搜索的多词 AND

仓库选择页 `/` 过滤、Claude 会话选择页 `/` 过滤与帮助页 `/` 搜索 SHALL 与树页/评论总览一致，将查询按空白切分为多个不区分大小写的词并执行 AND：仓库选择页每个词须命中仓库名或相对路径之一；Claude 选择页每个词须命中工作目录（原路径或 `~` 缩写）、显示名或会话 ID 之一；帮助页每个词须命中同一条 keymap 条目（按键、描述、短描述或备注任一字段）或同一条仓库状态图例行（符号或描述）。单词查询 MUST 与既有子串语义一致；空或仅空白查询 MUST 等同无过滤；无匹配时 MUST 显示原查询文本。仓库行、Claude 会话行的匹配高亮 MUST 按每个词分别标记并合并（`queryMatchSpans`）；帮助页无匹配说明 MUST 提示“空格分隔的词需全部匹配”。

#### Scenario: 帮助页多词搜索
- **WHEN** 帮助页搜索输入 `tree sort` 或 `sort tree`
- **THEN** 只显示同时匹配两个词的 keymap 条目（如 tree 的 sort 绑定），不显示仅匹配一个词的条目

#### Scenario: 仓库选择页多词过滤
- **WHEN** 仓库选择页输入 `go proj1`
- **THEN** 只保留 `go/proj1` 及其分组目录，两个词分别高亮；输入 `go nope` 时显示无匹配并回显原查询

#### Scenario: Claude 会话多词过滤
- **WHEN** 会话名为 `gamma`、目录 `/Work/A`，输入 `gamma work`
- **THEN** 该会话保留且两词分别高亮；输入 `gamma nowhere` 时无匹配

#### Scenario: 单词与空白查询不变
- **WHEN** 用户输入单词语查询或仅空白
- **THEN** 结果与旧子串语义一致，空白查询等同于无过滤
