# Design

## 决策

- doctor `store`：在 `QuickCheck` 通过后枚举 `sqlite_master` 中的必需表集合（`store.RequiredTables`：`repos`、`scopes`、`marks`、`bookmarks`、`comments`、`messages`，与 `schemaSQL` 用测试锁步），缺失任意表时 detail 追加 `; missing: <comma list>` 且 status 为 `warn`（不 fail，doctor 仍 ok；共享库由旧版本创建时对每个仓库都提示，属于全局 store 状态）。存在全部：`ok <path>; tables: N/N`。`MissingTables` 返回 `(missing, error)`，读 schema 失败为 `fail`。
- doctor 新 `bookmarks` 检查：位置在 `store` 之后。若 `c.checkRepo` 得到仓库且数据库文件存在：`store.OpenReadOnly(repo)`，先 `db.HasTable("bookmarks")`（走 `sqlite_master`，不用错误字符串匹配）；缺表 → `warn` `not available (old store schema: missing bookmarks table)`；否则读 `db.BookmarkCounts() (rows, scopes int, err error)`（`SELECT COUNT(1), COUNT(DISTINCT scope_key) FROM bookmarks WHERE repo_key=?`），detail 用 `pluralize` 输出 `<rows> bookmarks in <scopes> scope(s)`（rows 0 → `no bookmarks`）；库不存在 → `ok` `not created yet`；仓库外 → `ok` `no repository`。打开/查询失败 → `fail`。
- doctor 顺序变为 version, git, delta, repo, ignore, store, bookmarks, claude, env, config, history（更新 usage、README 与既有顺序测试）。
- UI footer：沿用 `tree-review-filter-state` 的先例（state 相关 footer-only keymap 行），新增 `diff-bookmark-state` footer-only 行（`HintKey: "B"`、`Short: "bookmark"`，无 Help/Readme 行以免重复），diffPage.Hint 用 `hintWithDesc("diff-bookmark-state", desc)`，desc 为 `bookmark` 或 `bookmark (N)`（N 为当前 scope 该文件的锚点数，与树页 `b N` 同源 `fileBookmarkCount`，含已失效锚点）。`diff-bookmark` 帮助条目保持单一来源。
- keymap `diff-bookmark` 的 Long 说明 footer 显示当前文件书签数；同步 README Keys。
- README `## Bookmark CLI` 开头加 quick start 三行示例。

## 边界

- doctor 只读；不修改 schema。

## 实现后补充

- 移除 `diff-bookmark` 的 footer 是否用 `hintWithDesc("diff-bookmark", ...)` 的分歧：`diff-bookmark` 无 Short，footer 单列 `diff-bookmark-state`，与 `tree-review-filter-state` 一致。
- 新增测试：`TestDoctorStoreTablesAndBookmarks`（计数、缺表 warn）、`TestRequiredTablesMatchesSchema`、`TestBookmarkCountsScopeTotals`、`TestDiffFooterBookmarkCount`。
