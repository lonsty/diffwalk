# Design: comment-move-stdin

## Decisions

1. `cmd/diffwalk/comment.go`：
   - `cmdMove` 的 bool flags 增加 `stdin`。`--stdin` 时走 `cmdMoveBatch(pf)`：拒绝 `--path/--new/--old/--scope` 与位置参数（退出 2），读全部 stdin，调用 `parseCommentMoveBatch` 解析。
   - `commentMoveLine struct { Line int `json:"-"`; ID string `json:"id"`; Path string `json:"path"`; New *int `json:"new,omitempty"`; Old *int `json:"old,omitempty"` }` + `parseCommentMoveBatch(data)`：跳过空行，校验 `id` 非空、`path` 非空、`new|old` 恰好一个且 >0、批内 id 不重复，错误统一 `line N: ...` 前缀。
   - `resolveBatchLineTarget` 增加 `sub` 参数，让批量移动的错误前缀为 `diffwalk comment move: line N: ...`（`add` 保持原输出）。
   - `cmdMoveBatch`：打开 repo/db，`deriveScope`，`LoadCommentsChecked(spec.key)`，`ListChanged` 一次，构造 `batchAnchors`；逐行：
     - 查 `existing[path]` 找 id（用 `db.GetComment` 失败映射为 `line N: comment %q not found ...`）；
     - `db.CommentScope(id)` 必须等于 `spec.key`，否则 `line N: ... belongs to scope ...`；
     - 用 `resolveBatchLineTarget` 解析目标锚点；
     - 目标物理锚点批内去重（`seen` map，重复报 `line N: duplicate anchor ...`）；
     - `anchorConflict(spec, existing, path, hit.old, hit.new, id)`（排除自身），冲突报 `line N: ...`；
     - 收集 `store.AnchorUpdate`。
   - 校验全部通过后一次 `db.UpdateAnchors(updates)`（单事务）；成功后文本每行 `moved <id> (<path> <loc>)`，`--json` 输出 `[]cliComment`（与 `add --stdin` 一致恒为数组）。
2. `internal/store/store.go`：
   - `AnchorUpdate{ID, Path string; Old, New int; Quote, Blob string}`；
   - `UpdateAnchors(updates []AnchorUpdate) ([]comment.Comment, error)` 在 `inTx` 中逐条 `UPDATE comments SET path=?, old_line=?, new_line=?, quote=?, blob=?, updated_at=? ...`，`RowsAffected()==0` 返回 `&MissingCommentError{ID: id}` 回滚整批，`touchScopeTx`，事务内读回更新后的评论。空切片返回空切片。
   - 单条 `UpdateAnchor` 可保留（内部与 `UpdateAnchors` 共享同一 SQL），本轮不改其语义。
3. completion：`move` 子命令 flags 加 `--stdin`。
4. 用法/README：`commentUsage` 增加 `move --stdin` 行与说明段；README 的 `## Comment` 段补充批量移动说明。
5. 测试：`cmd/diffwalk/comment_move_batch_test.go` 覆盖：多行成功（文本 + `--json`）、行级错误（JSON、缺 id、缺 path、new/old 互斥/非正、重复 id、重复目标锚点、未知 id）、scope 不符、锚点冲突整批不写入、互斥 flag、空输入、单条 move 不受影响；store 单测 `TestStoreUpdateAnchorsAtomic`（不存在 id 回滚整批）。

## Risks

- `--stdin` + 位置参数同时给出：报错 `--stdin does not take comment ids` 退出 2。
- 批量写入事务长但行数小（人工批量），SQLite 单事务即可。
