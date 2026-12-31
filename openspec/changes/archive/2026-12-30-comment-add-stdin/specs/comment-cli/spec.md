# Spec Delta

## ADDED Requirements

### Requirement: comment add --stdin 批量 JSONL 导入

`diffwalk comment add --stdin` SHALL 从标准输入读取 JSONL（每行一个 `{"path","new"| "old","message"}` 对象，空行跳过），先解析并校验全部行再批量创建，任一校验、锚点冲突或写入失败时 MUST 不留下部分评论（已创建条目回滚）并以退出码 1 或 2 失败；`--message` 可在行内缺省时作为默认消息，`--message -` MUST 与 `--stdin` 互斥（退出 2），无任何有效行 MUST 以退出码 2 失败。成功时文本每行输出 `added <id> (<path> <loc>, open)`，`--json` 输出 `cliComment` 数组。

#### Scenario: 多行导入
- **WHEN** 标准输入为两行合法 JSONL，运行 `diffwalk comment add --stdin --message "-"` 之外的合法组合
- **THEN** 两条评论均被创建，文本输出两行 added，退出 0

#### Scenario: 行级错误
- **WHEN** 第二行 `new` 为 0 或 path 不在变更集
- **THEN** 以退出码 2 或 1 失败并指明错误，第一行也不写入

#### Scenario: 冲突回滚
- **WHEN** 某行锚点与已有评论冲突
- **THEN** 整批不写入，退出码 1 并报告冲突评论 id 与行号
