# Design

## store

`internal/store/store.go` 新增 `DeleteCommentsMany(ids []string) ([]comment.Comment, error)`：

- 在单个事务 `inTx` 内按传入顺序逐个 `SELECT` 评论（不存在或不属于本仓库返回 `*MissingCommentError{ID}`，整批回滚），`DELETE FROM comments WHERE repo_key=? AND id=?`（消息表 `ON DELETE CASCADE` 外键清理），每个成功删除前 `touchScopeTx(tx, id)` 记录范围活动；返回被删评论列表（含 scope 键可用 `CommentScope` 或在事务内读取）。
- 空列表返回空切片 nil，不触碰数据库。
- 保持 `DeleteComment(id)` 为单条实现（内部可复用同一逻辑）。

## CLI `cmdDelete`

- 参数：`valueFlags: ["as","scope","base","head","compare"]`、`boolFlags: ["all","json","dry-run"]`、`multiFlags: ["status","path","author","text"]`。与 `cmdResolve` 相同的校验顺序：`--all` 与显式 id 互斥、显式 id 模式拒绝 `--scope/--base/--head/--compare/--status/--path/--author/--text`（exit 2，`only applies with --all`）、空值 flag 走 parseFlagsMulti 的既有校验、`--as` 必需。
- `--all`：复用 `resolveCommentScope` 与 `filterCommentsByText/Path/Author`；`!known` 报错（与 `resolve --all` 一致，exit 1）；`statusFilter` 经 `cliStatusTypes` 校验（exit 2 未知值）；选定后排序 id（`sort.Strings` 与 resolve --all 一致）。
- 显式 id：`splitIDArgs(pf.pos)`，至少一个；`--dry-run` 仅 `db.GetComment` 校验存在性；非 dry-run 调 `db.DeleteCommentsMany(ids)`，`*store.MissingCommentError` 输出 `comment %q not found in this repository (a missing id rolls back the whole batch)` 并 exit 1。
- 输出：JSON `cliBulkResult{Action:"deleted"/"deleted"}` + `writeBulkJSONMode`（dry-run 附 `"dryRun": true`）；文本逐行 `<id> deleted` 或 dry-run `<id> would be deleted by <actor>`（复用 `bulkVerb`，action 用 `"deleted"` 得到 `would be deleted`）；空结果 `no comments`（`--all` 无匹配）。单 id 非 dry-run 文本保持 `<id> deleted`。

## 文档/测试

`commentUsage` 更新 `delete` 行与说明；README `Comment CLI` 增补批量删除/`--dry-run`/`--json` 说明；`TestCommentCLIBulkDelete` 覆盖多 id（空格/comma 去重）、缺失 id 回滚且无写入、`--all` 过滤（status/path/author/text）与空结果、dry-run（文本与 JSON，数据库与 scope updated_at 不变）、显式 id 拒绝范围/过滤 flag、未知 --status、空 --as 等错误码。
