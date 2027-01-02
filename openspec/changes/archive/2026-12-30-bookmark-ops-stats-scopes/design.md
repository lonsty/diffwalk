# Design

## 决策

- `store.ListScopes`：子查询增加
  `(SELECT COUNT(1) FROM bookmarks b WHERE b.repo_key=s.repo_key AND b.scope_key=s.scope_key)` 与
  `(SELECT COUNT(1) FROM marks m WHERE m.repo_key=s.repo_key AND m.scope_key=s.scope_key)`；`ScopeInfo{..., Bookmarks, Marks int}`。
- `comment scopes`：`cliScope` 加 `Bookmarks int` `json:"bookmarks"`、`Marks int` `json:"marks"`（text 行追加 `  N bookmarks` 当 >0，否则保持旧行？——统一输出：`%s  [%s]  %s  base %s  %d comments  %d bookmarks  updated %s`（marks 不显示在文本行，只在 JSON，避免破坏既有测试？检查现有测试文本行断言：需要更新）。为最小破坏：保留旧文本行格式并在 bookmarks>0 时追加 `  N bookmarks`；JSON 始终带 bookmarks/marks 字段。
- `--empty` 新谓词：`si.Comments == 0 && si.Bookmarks == 0 && si.Marks == 0`（只读 scope 行也无内容），--prune 使用同一谓词（pruneScopes 检查 Comments 的地方加 Bookmarks/Marks）；错误消息 "still carries comments" 改为 "still has content (comments, bookmarks or marks)"。
- `--sort bookmarks`：`sortScopes` 加分支按 `si.Bookmarks` 降序（ties key/updated 沿用现有逻辑）；usage/completion 枚举加。
- `stats`：`statsCLI` 新增 store 读取：`db, ok := c.openRepoDBReadOnly()`（discover 后），读 `db.LoadBookmarks(spec.key)`，按 path 计数；若 db 不可用或不存在则全 0 且不建库；无 `--by-*` 时仍提供 `bookmarks.total/files`。文本 summary 行追加 `bookmarks: N (M files)`（仅当 >0？统一追加会破坏既有 stats 文本测试——改为仅 bookmarks.total>0 时输出额外行，保持旧输出在无书签时逐字节一致）。表格列：by-dir/by-status/by-file 行尾加 `bookmarks` 列仅在 store 可用且 scope 有书签时？——为了避免旧测试大改且保持可读，统一在 --by-file 行尾部加 `bookmarks N`（仅当 bookmarks.total>0），by-dir/by-status 同。JSON 行结构始终带 `bookmarks` 字段（0 也输出）——旧测试解析成 struct 不受影响，若有 golden 字符串需更新。
- `--sort bookmarks`：`statsSortKeys` 加 `bookmarks`（降序），`sortStatsDirs`/`sortStatsStatuses`/`sortStatsFileRows` 支持；--by-* 必需（无分组时拒绝 exit 2，与 status 同）。
- 只读边界：stats 打开 DB 用 `OpenReadOnly`（`openRepoDBReadOnly` 模式），不创建数据库。

## 边界

- 不改 mark/comment 语义；`DeleteScopes` 已级联删除 bookmarks；scope prune 仅收紧 empty 判定。

- `--empty`/`--prune` 语义：只把“无评论且无书签”的 scope 视为空（仅审阅标记不保留 scope，沿用旧语义）；位置参数 prune 报错信息列出实际内容（comments/bookmarks）。
- `stats` 文本输出仅在 scope 有书签时追加 `bookmarks` 汇总行与表格列，保持无书签输出逐字节不变；JSON 始终带 `bookmarks{total,files}` 与行级 `bookmarks` 字段。

- `deriveStatsScope` 的 no-AutoBase 回退也计算 `key`/`kind`/`base`（用 `store.ReviewIdentity`/`BaselineCommit` 按 HEAD..working-tree 推导），否则单 trunk 仓库 stats 读不到 TUI 写在该 scope 下的书签。
- `ListScopes` 对缺 bookmarks/marks 表的旧库回退到仅 comments 子查询，只读列出仍可见 scope。
- `stats` 打开只读 store 出错时写 stderr 并退出 1（不静默当 0）。
