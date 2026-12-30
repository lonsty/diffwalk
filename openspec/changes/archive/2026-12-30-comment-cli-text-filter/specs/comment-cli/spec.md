# Spec Delta

## ADDED Requirements

### Requirement: comment list/export/summary 支持 --text 正文过滤

`diffwalk comment list`、`export` 与 `summary` SHALL 接受可重复的 `--text SUBSTR` 标志，保留线程中任意一条消息正文（根消息或回复）包含任一 SUBSTR 的评论；匹配 MUST 大小写不敏感且为子串匹配，每个 `--text` 标志为完整值原样保留（不按逗号切分、不裁剪首尾空格），多个 `--text` 之间为 OR，与 `--status`/`--path`/`--author` 之间为 AND。`--text=` 或仅空白值 MUST 以退出码 2 失败并输出 `--text needs a value`；过滤后无匹配时 `list` MUST 输出 `no comments` 且 MUST NOT 显示 stored-scopes 提示；`--count` 与 `--json` MUST 只包含匹配评论，`summary` 的 `counts`/`paths` MUST 只统计匹配评论。

#### Scenario: 匹配根消息与回复
- **WHEN** 评论 A 的根消息含 `Retry`、评论 B 的回复含 `retry later`、评论 C 无该词，用户运行 `diffwalk comment list --text retry`
- **THEN** 只列出评论 A 与 B，退出码 0

#### Scenario: 组合过滤与空结果
- **WHEN** 用户运行 `diffwalk comment list --text retry --status open --path dir` 或 `--text "a,b"`，或在无匹配时运行 `summary --text zzz`
- **THEN** 组合过滤要求全部条件同时满足（AND），`"a,b"` 作为一个完整子串匹配；无匹配的 `list` 输出 `no comments` 且不含 stored scopes 提示，`summary` 计数为 0

#### Scenario: 参数错误
- **WHEN** 用户运行 `diffwalk comment list --text=` 或 `diffwalk comment summary --text "  "`
- **THEN** 命令以退出码 2 失败，标准错误输出 `--text needs a value`

### Requirement: comment resolve/reopen --all 支持 --text 过滤

`diffwalk comment resolve --all` 与 `reopen --all` SHALL 接受 `--text SUBSTR`（规则与 list/export/summary 相同），只处理线程正文匹配任一 SUBSTR 的评论，并与 `--path`/`--author` 同时满足；显式 ID 模式传入 `--text` MUST 以退出码 2 失败并提示 `--text only applies with --all`；`--text` 空值 MUST 以退出码 2 失败。

#### Scenario: 按正文批量解决
- **WHEN** 范围中有两条 open 评论，一条正文含 `todo`，用户运行 `diffwalk comment resolve --all --text todo --as Claude`
- **THEN** 只有匹配的评论被 resolved，另一条保持 open

#### Scenario: 显式 ID 拒绝 --text
- **WHEN** 用户运行 `diffwalk comment resolve <id> --text todo --as Claude`
- **THEN** 命令以退出码 2 失败并提示 `--text only applies with --all`，评论状态不变
