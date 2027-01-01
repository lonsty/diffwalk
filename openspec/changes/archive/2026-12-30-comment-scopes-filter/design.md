# Design: comment scopes --match

## 决策

- `cmd/diffwalk/comment.go`：`cmdScopes` 增加单值 `--match QUERY` flag；
  空格分词、大小写不敏感，每个 term 都必须出现在 `key`/`kind`/`mode` 拼接文本中
  （`scopeMatchesQuery`/`filterScopesByQuery`）。过滤在列表排序/分页与 prune 之前
  对 `db.ListScopes()` 结果应用：列表输出自然过滤，`--prune` 的候选集也被限定；
  命名的 `--prune KEY` 在过滤后的 byKey 中查找，不在匹配结果中的 key 视为未找到。
- JSON/JSONL 行沿用既有 `cliScope` 的 `updatedAt`（RFC3339，零时间输出空串，
  与既有契约一致，不再改 omitempty）。
- completion `comment scopes` 增加 `--match`；README synopsis/说明与 usage 同步。
- 测试：`cmd/diffwalk/comment_scopes_match_test.go` 覆盖 JSONL updatedAt 必现、
  多 term/大小写/无命中、`--empty`/`--prune --dry-run --match` 限定、命名 key 在
  匹配外视为未找到、文本列表过滤。
