# Spec Delta

## ADDED Requirements

### Requirement: comment list 空结果提示已存范围

`diffwalk comment list` 文本模式在当前范围本身没有评论（未使用 `--status` 过滤）且当前仓库数据库中存在其他有评论的已存范围键时，SHALL 在 `no comments` 行后追加一行 `stored scopes: ...` 列出最多三个范围键（含逗号或空格的范围键加引号；超出以 `, …` 省略，当前范围键不重复）并提示运行 `diffwalk comment scopes`；无其他范围或结果因 `--status` 过滤而为空时 MUST NOT 输出该提示；`--json` 输出 MUST 保持 `[]` 不变；提示不改变退出码（0）也不修改数据库。

#### Scenario: 空库仅输出 no comments
- **WHEN** 新仓库没有任何已存范围，用户运行 `diffwalk comment list`
- **THEN** 标准输出为 `no comments`，不出现 `stored scopes` 提示，退出码 0

#### Scenario: 其他范围存在时提示
- **WHEN** 仓库存在其他范围的评论，用户运行 `diffwalk comment list --scope missing...key`
- **THEN** 输出 `no comments` 及包含已存范围键与 `diffwalk comment scopes` 的提示行，退出码 0

#### Scenario: JSON 输出不变
- **WHEN** 用户运行 `diffwalk comment list --json --scope missing...key`
- **THEN** 标准输出为 `[]`，退出码 0
