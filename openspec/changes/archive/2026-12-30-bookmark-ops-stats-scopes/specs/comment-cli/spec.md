# Spec Delta

## ADDED Requirements

### Requirement: comment scopes 统计书签与标记
`diffwalk comment scopes` SHALL 在 JSON/JSONL 输出中带 `bookmarks` 与 `marks` 计数字段，文本行在 scope 有书签时追加 `  N bookmarks`；`--sort bookmarks` 按书签数降序排序（ties 沿用现有规则），completion 的 `scopes --sort` 枚举包含 `bookmarks`。

#### Scenario: scopes 输出书签计数
- **WHEN** 某 scope 有 1 条评论与 2 个书签，运行 `diffwalk comment scopes --json` 与文本输出
- **THEN** JSON 该 scope 含 `bookmarks: 2` 与 `marks: 0`，文本行含 `2 bookmarks`

### Requirement: comment scopes --empty/--prune 保留有书签或标记的 scope
`diffwalk comment scopes --empty` SHALL 只列出无评论且无书签的 scope（仅审阅标记不视为内容，沿用旧语义）；`--prune` SHALL 只删除满足该条件的 scope，存在评论或书签的 scope MUST 被拒绝删除（按位置参数 prune 时报错且整批不删除）。

#### Scenario: 只剩书签的 scope 不视为空
- **WHEN** 一个 scope 没有评论但有一个书签，运行 `diffwalk comment scopes --empty` 或 `--prune --dry-run`
- **THEN** 该 scope 不出现在 empty 列表/不标记为 pruned；删除真正的空 scope 后该 scope 仍保留书签
