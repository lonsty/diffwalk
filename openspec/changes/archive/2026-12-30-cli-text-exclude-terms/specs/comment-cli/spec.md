# Spec Delta

## ADDED Requirements

### Requirement: comment --text 与 scopes --match 支持 !term 排除
`comment` 子命令中接受 `--text SUBSTR` 的 `list`/`export`/`summary`/`review`/`send`/`resolve --all`/`reopen --all`/`delete --all` SHALL 把以 `!` 开头且 `!` 后至少含一个非 `!` 字符的值作为排除词：线程任意消息正文（不区分大小写）包含该子串即被剔除；其余值为包含词，多包含词之间仍为 OR，包含词与排除词按 AND 组合；仅由 `!` 组成的值（`!`、`!!`）MUST 按字面包含词处理；`!word` 值原样保留（不 trim、不按逗号切分），以空格开头的 `" !word"` 不触发排除。`diffwalk comment scopes --match QUERY` 的空格分词中 `!term` SHALL 排除 key/kind/mode 包含该子串的 scope，其余词仍为 AND 包含，`--prune --match` 同规则；`--text=` 等空值仍以退出码 2 失败。

#### Scenario: --text 排除词
- **WHEN** 评论 A 正文含 `retry`，评论 B 回复含 `retry later` 且含 `WIP`，用户运行 `diffwalk comment list --json --text retry --text '!wip'`
- **THEN** 只列出评论 A，退出码 0

#### Scenario: 纯排除与裸 !
- **WHEN** 用户运行 `diffwalk comment list --json --text '!wip'`，或 `--text '!'` 且某评论正文含 `!`
- **THEN** 前者保留所有不含 `wip` 的线程，后者按字面匹配含 `!` 的线程

#### Scenario: scopes --match 排除
- **WHEN** 存在 scope `master...feature/x` 与 `master...feature/x-old`，用户运行 `diffwalk comment scopes --match 'feature !old' --jsonl`
- **THEN** 只输出 `master...feature/x`
