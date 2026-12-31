# Design: comments-bulk-actions

## Decisions

1. `internal/ui/comments_page.go`：
   - 新增 `commentsBatchActive() bool`：`m.commentFilterActive() || m.commentsStateFiltered()`。
   - `commentsResolve(k)`：无过滤时沿用单条逻辑；有过滤时取 `vis := m.commentsVisible()`，计算目标方向 `wantResolve := 任一可见行状态 != "resolved"`（即存在未解决行则统一 resolve，否则统一 reopen；outdated 行的 resolved 标记按 `c.Resolved` 判断），收集 id 列表，调用 `m.batchResolveComments(ids, wantResolve)`。
   - `commentsDelete(k)`：有过滤时记录 `pendingBatch = true`、`pendingIDs = 可见 ids`、`pendingPaths = 对应路径`，`pendingConfirm = confirmDeleteComment`；无过滤时保持 `pendingID/pendingPath` 单条。`X`（`commentsDeleteAll`）无论过滤与否都进入同一个批量确认。
   - `commentsState` 增加 `pendingBatch bool`、`pendingIDs []string`、`pendingPaths []string`；确认模型 `confirmKind` 增加 `confirmDeleteComments`（prompt 带数量：`delete N comments? d confirm · any other key cancel`，confirmKey `d`，cancelNotice `delete cancelled`）。
   - `handleConfirmKey` 增加 `case confirmDeleteComments`：调用 `m.batchDeleteComments(ids, paths)`。
2. `internal/ui/store.go`：`ReviewStore.SetResolvedMany(ids, resolved, actor)`、`ReviewStore.DeleteCommentsMany(ids)`。
3. 批量执行函数（新文件 `internal/ui/comments_batch.go`）：
   - `(m *model) batchResolveComments(ids []string, resolved bool) bool`：先 `rereadComments()`，调用 store 事务；store 失败（非 ignorable）时 notice `resolve failed: ...` 并回滚内存变更（不改内存）；成功则对每个 id 更新 `m.comments[path][id].Resolved`、清理 `foldedComments`、`markCommentLoaded`；无 store 时逐条内存更新。最后 `m.syncCommentsViewport()` 与 notice `resolved/reopened N comments`。
   - `(m *model) batchDeleteComments(ids, paths []string) bool`：先 `rereadComments()`，store `DeleteCommentsMany`；遇到 `*store.MissingCommentError` 时 notice `comment not found: <id>` 且不修改内存（事务已回滚）；成功或 store 不可用时按 id 逐个调用 `deleteCommentInMemory`（从 `deleteCommentByID` 抽出的内存部分，不触发逐条 store 删除），`invalidateAnchorIndex`、`rebuildIfCommentedFilter`、`syncCommentsViewport()`。
4. `internal/ui/keymap.go`：新增 `comments-batch-resolve`（HintKey `x`，Short `resolve`，Long 说明过滤时批量）、`comments-batch-delete`（`d`）、`comments-delete-all`（`X`，HintKey `X`，Short `all`，Long `delete all visible comments (press twice to confirm)`）；`commentsResolve`/`commentsDelete` 的 Long 改为同时描述单条与过滤批量。`README.md` 键位由测试自动校验（`UPDATE_README=1`）。
5. `pagespec.go`：commentsPage Hint 在 `pendingConfirm` 时使用 confirm-delete/confirm-cancel（已有），无需改；新增 `comments-delete-all` 仅在帮助页出现（不进 footer hint 以免拥挤）。
6. 测试：`internal/ui/comments_batch_test.go`，覆盖过滤批量解决方向、批量删除确认/取消、`X`、过滤后行消失与光标夹紧、无过滤单条语义不变、store 事务失败回滚 notice；`keymap_single_source_test.go` 自动校验新条目；README 键位更新。

## Risks

- `x` 在有过滤时变成批量，可能与“只想切换当前行”的预期冲突：通过 badge 之外的 notice（操作后 `resolved/reopened N comments`）提示实际数量；帮助/README 明确说明。
- 过滤批量 resolve 的方向选择（存在未解决则统一解决）在混合状态下是确定的，写入测试固定。
