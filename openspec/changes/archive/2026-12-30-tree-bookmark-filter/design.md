# Design

## 决策

- `reviewedFilter` 枚举追加在末尾（`filterBookmarked`），`next`/`label` 更新；`next` 正向 all → unreviewed → reviewed → commented → outdated → bookmarked → all，反向对称。`tree-review-filter` keymap Long 同步。
- `fileBookmarkCount(path)`：`len(m.bookmarks[path])`（`m.bookmarks` 为 scope 的 path→anchorKey→true，reload 已装载，`B` 切换即时更新）。
- 状态区 token：在 `statusTokens` 中、评论计数之后、low-attention 之前追加；文本 `⚑ N`（`⚑` 为 diff 页书签 gutter 同一符号，宽度已知 `1 + 1 + digitLen(N)`），颜色用 `m.theme.Accent`（与 diff gutter 标记一致）；无书签不输出。`DIFFWALK_ICONS=0` 时仍为 `⚑`（非 Nerd Font 字形，`widthOfSimple` 可处理 wide? `⚑` 是 East Asian ambiguous width：用 `makeStatusTokenKnown` 需确认 simple width 集包含 `⚑` 且宽 1——检查 `widthOfSimple`；若不算 simple 则用 `makeStatusToken` 走 vw 回退）。
- `rebuildIfBookmarkFilter()` 与 `rebuildIfCommentedFilter()` 同形：`if m.revFilter == filterBookmarked { m.rebuild() }`；在 `diffBookmarkKey` 的切换分支后调用；reload 应用（`applyReloadResult` / reloadMsg 分支）若 `revFilter == filterBookmarked` 调用 `m.rebuild()`（bookmarks 已替换）。
- `counts()`（标题计数）与 `keep()` 同步加 `filterBookmarked`，避免标题文件数与可见行不一致。
- 空状态提示：`no bookmarked files` / `the tree shows only bookmarked files` / `u show all files`。
- 测试用现有 ui 测试构造 model 的 helper（查找 `newTestModel`/类似），设置 `m.bookmarks`、`m.files`、`m.revFilter`，断言 `viewTree` 输出与 `m.rows`。

- 状态区书签 token 用 ASCII 字形 `b`（与 mark 同处状态区的 ASCII 习惯一致）：`b N`，宽度 `1+1+digitLen(N)` 均为 simple，避免 `⚑` 不在 `simpleWidthRune` 白名单导致 `statusTokensSimple` 退化为 vw 扫描；diff 页 gutter 仍保留 `⚑`/`*`。

- reload 路径：`applyReloadResult` 末尾已经调用 `m.rebuild()`（在 bookmarks 替换之后），因此 async/sync reload 都会按最新书签集合重建；`sync` 路径的 `reloadIfBookmarkFilter` 无需额外调用。`diffBookmarkKey` 在切换后调用 `rebuildIfBookmarkFilter()`。
