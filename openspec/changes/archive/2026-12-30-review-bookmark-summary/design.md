# Design

## 决策

- 数据来源：review 已有 `spec`、`files` 与 `store.OpenReadOnly`，新增 `bookmarks := db.LoadBookmarks(spec.key)`；stale 判定复用 round 296 的 `bookmarkAnchorEvaluator`（单次 ListChanged + 按路径缓存 diff anchors），仅当需要 stale（`--check` / json / jsonl / markdown / text 汇总都带 stale 字段）时计算：review 本身已有 `files`（派生变更集），但 evaluator 需要 ListChanged 的完整 entries（含 OldPath），直接 newBookmarkAnchorEvaluator(spec).status 即可复用缓存；`--check` 与汇总字段始终计算 stale（scope 派生成功时）。只读打开，不建库。
- `reviewBookmarksJSON{Total int, Files int, Stale int}`：Total=scope 全部书签行数；Files=有书签的变更文件数（只统计 changedSet 内的文件，与 comments/marks 统计口径一致）；Stale=checks 的非 ok 书签数（含路径不在变更集/锚点不在 diff）。`reviewFileJSON.Bookmarks` 统计该文件在当前 scope 的全部书签数（不管是否 stale，与 `b N` 树 token 一致）。
- `--check`：`checkOK = unreviewed==0 && open==0 && outdated==0 && staleBookmarks==0`；`reviewCheckJSON.StaleBookmarks`；文本 check 行 `pending (N unreviewed, N open, N outdated, N stale bookmarks)`（stale 为 0 时与原格式逐字节一致，仅在 >0 时追加 ` , N stale bookmarks` —— 具体：追加 `, %d stale bookmarks`）；markdown 的 check 段同步。
- `--sort bookmarks`：`fileSortKeys` 追加；`fileSortRow.bookmarks`；比较器 `a.bookmarks > b.bookmarks`（降序，ties path）。`--sort` 错误信息自动含 bookmarks。
- 文本输出：汇总行 `marks   : ...` 之后加一行 `bookmarks: N (M files, K stale)`；每文件行在 `comments: ...` 之后追加 `  bookmarks: N`（N>0 或始终输出？——始终输出保持列稳定，0 也显示；空文件列表 `no files` 时只显示汇总行）。
- jsonl header 加 `bookmarks` 对象；check line 加 `staleBookmarks`。
- markdown summary 段加 `Bookmarks: N (M files, K stale)`；文件行 table/list 追加 `N bookmarks`（按现有 md 结构看后调整）。
- completion：`comment review --sort` 枚举加 `bookmarks`；`comment list`/`summary` 的 `--sort` 不加（只有 review 统计书签）。
- 兼容：无 bookmarks 表的老库 `LoadBookmarks` 返回空 map；无书签时所有字段为 0，check 格式不变。

## 边界

- 只读 review，不改书签；不影响 mark list；stale 计数与 `diffwalk bookmark checks` 逐条一致。

- 错误处理：`bookmarkAnchorEvaluator.status` 返回 git 错误时不当作 stale，而是把错误写到 stderr 并退出 1（与 `bookmark checks` 一致）。
- `--ignore-whitespace`：被空白视图隐藏的变更文件上的书签仍计入 `total`，但不计入 `files`，且计为 stale（pending）使 `--check` 失败，与隐藏文件上的评论 pending 语义一致。
- `comment review --jsonl`：header 行的 `bookmarks` 是 `{total,files,stale}` 对象，file 行的 `bookmarks` 是整数计数（README 已注明）。
