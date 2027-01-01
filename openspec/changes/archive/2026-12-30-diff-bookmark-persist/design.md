# Design

## 决策

- `internal/store/store.go`：
  - `schemaSQL` 增加
    `CREATE TABLE IF NOT EXISTS bookmarks (repo_key TEXT NOT NULL, scope_key TEXT NOT NULL, path TEXT NOT NULL, anchor_key TEXT NOT NULL, PRIMARY KEY (repo_key, scope_key, path, anchor_key), FOREIGN KEY (repo_key, scope_key) REFERENCES scopes(repo_key, scope_key) ON DELETE CASCADE);`
    （老库 `Open` 时 `CREATE TABLE IF NOT EXISTS` 自动建表，向后兼容）。
  - `LoadBookmarks(scope string) map[string]map[string]bool`：查询当前 repo/scope 行，
    返回 `path -> anchorKey -> true`。
  - `SetBookmark(scope, mode, kind, baseCommit, path, anchorKey string, on bool) error`：
    在一个事务里 `ensureScopeDS` / `touchScopeTx`；`on` 时 `INSERT OR IGNORE`，
    否则 `DELETE` 该行；空 path/anchorKey 直接报错；`on=false` 且 scope 不存在时不创建
    scope（no-op）。
  - `DeleteScopes` 在删除 marks 后显式 `DELETE FROM bookmarks WHERE repo_key=? AND scope_key=?`。
- `internal/ui/store.go`：`LoadBookmarks(scope)`、`SetBookmark(scope, baseCommit, mode, kind, path, anchorKey, on)`（nil/unavailable 时无害化）。
- `internal/ui/model.go`：
  - `reloadInput` 不变；`performReload` 在 `in.store != nil` 时 `bookmarks = in.store.LoadBookmarks(scope)`，放入 `reloadResult.bookmarks`。
  - `applyReloadResult` 安装 `m.bookmarks = res.bookmarks`（当 store 可用时才覆盖，否则保留内存书签；与 comments 的 store-unavailable 合并策略一致：store 不可用时把 `res.bookmarks` 合并进现有 `m.bookmarks`）。
- `internal/ui/diff.go`：`diffBookmarkKey` 切换后调用 `m.persistBookmark(path, key, on)` 调 `m.store.SetBookmark(m.rangeKey(), m.baseCommit, m.compare, kind, path, key, on)`；`m.rangeKey()` 与 `comment.go` 写入 comment 用的范围键一致（`m.rangeKey()` 已存在）。存储错误忽略（与 marks 保存 best-effort 一致）。
- 键位/README：`keymap.go` 中 `diff-bookmark` Long 改为 `toggle a bookmark on the current line (persisted per review scope; bookmarked rows show a marker)`，README 自动同步；README Design 段如有 “in memory only” 也一并更新。
- 测试：
  - `internal/store`：`bookmarks_test.go` 验证 set/load/remove 幂等、scope 隔离、空 key 报错、DeleteScopes 级联清理。
  - `internal/ui`：`diff_bookmark_persist_test.go` 用真实 `ReviewStore`（临时 DIFFWALK_HOME）验证 `B` 写入存储后重建模型/重载能读回，取消后消失；store 不可用仍工作于内存。
