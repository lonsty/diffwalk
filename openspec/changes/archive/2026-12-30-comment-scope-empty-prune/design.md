# Design

## Store 层

```go
// DeleteScopes removes the given scope keys (and their marks, comments and
// messages) for this repo in one transaction. Unknown keys are ignored.
// Returns the number of scope rows removed.
func (d *DB) DeleteScopes(keys []string) (int, error)
```

- 去重 key，空 key 跳过；`inTx` 内对每个 key：
  - `DELETE FROM messages WHERE comment_id IN (SELECT id FROM comments WHERE repo_key=? AND scope_key=?)`
  - `DELETE FROM comments WHERE repo_key=? AND scope_key=?`
  - `DELETE FROM marks WHERE repo_key=? AND scope_key=?`
  - `DELETE FROM scopes WHERE repo_key=? AND scope_key=?`，累计 RowsAffected。
- 不依赖 `foreign_keys` pragma（显式删子表），与 `DeleteCommentsMany` 一致。
- 增加 `DB.ScopeExists`/`GetScope`？不需要：CLI 可从 `ListScopes()` 现成数据挑出空/非空 key。

## CLI 层

`cmdScopes` 改为 `parseFlagsMulti(args, []string{"as"}, []string{"json", "empty", "prune", "dry-run"}, nil)` 支持位置参数（范围键子集）。流程：

1. 解析；校验 `--prune` 需要 `--as NAME`（`requireActor`）；`--as` 无 `--prune` 时忽略或报错？保持严格：`--as` 只在 `--prune` 有意义，未给 `--prune` 时报 `--as only applies with --prune`（退出码 2），与 delete 风格一致；`--dry-run` 同理仅 `--prune`。
2. 打开 db，`scopes := db.ListScopes()`。
3. 非 prune 路径：若 `--empty` 过滤 `si.Comments == 0`；文本/JSON 输出同现有，空结果文本 `no empty scopes`（--empty 时）或 `no stored scopes`；JSON 仍为 `[]`。
4. prune 路径：
   - 选择：位置参数非空时，对这些 key 校验——每个 key 必须在 `ListScopes` 中，且 `Comments > 0` 的 key 直接报错（退出码 2，点名），不执行删除；不存在 key 忽略。空范围过滤后 `--empty` 无额外影响（默认只选空）。
   - 位置参数为空时选所有 `Comments == 0` 的 scope（`--empty` 可同样叠加）。
   - 若选择为空：文本 `no empty scopes`，JSON `{action:"pruned", scope:"", scopes:[], count:0, dryRun?}`，退出码 0。
   - `--dry-run` 不调用 DeleteScopes；文本每个 key 一行 `<key> would be pruned by <as>`（`bulkVerb` 风格）；否则调用 `db.DeleteScopes(keys)`，文本 `<key> pruned`。
   - JSON：`cliScopePruneResult{Action, Scope string, Scopes []string, Count int, DryRun bool omitempty}` 用独立结构体避免污染 bulk 形状；sort keys 保持 `ListScopes` 顺序。

## 测试

- store：创建两个 scope（一个有评论+回复+marks，一个仅 marks/base），DeleteScopes 后前者评论/消息/marks/scopes 全空，后者 scopes/marks 空，另一仓库 scope 不受影响；重复删除返回 0。
- CLI：`--empty` 文本/JSON、`scopes --prune --as Claude --dry-run`（DB 未变）、`scopes --prune --as Claude`（删空范围，评论范围保留）、指定含评论 key 拒绝退出码 2 且 DB 未变、无空范围输出、`--json` 形状、`--as`/`--dry-run` 无 `--prune` 拒绝、未知标志退出码 2。
