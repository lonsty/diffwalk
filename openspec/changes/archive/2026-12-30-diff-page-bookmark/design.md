# Design

## 决策

- `internal/ui/model.go` 增 `bookmarks map[string]map[string]bool`（key = path，
  value = anchorKey(old,new)）；`diff-bookmark` handler `diffBookmarkToggle(k)`：
  解析当前锚点（复用 `diffCopyCurrentAnchor`），toggle `bookmarks[path][key]`；
  notice `bookmarked a.txt:2` / `unbookmarked a.txt:2`；不可注释行 notice
  `nothing to bookmark on this line`。
- `diffBookmarkNext(k)`（`'`）：按 path 排序后按 (old,new) 顺序取下一个
  （最后一个之后回到第一个）；若目标不是当前文件则调用 openDiff 并传入
  jump 锚点（复用 comments overview 的 jump 机制 `commentsPage.jumpPath`?
  或 diffJumpAnchor 字段；采用记录 `pendingBookmarkAnchor`，在 applyDiffLoaded
  中定位到对应 meta 行并清空）。当前文件则直接移动 `diffCur`。
  无书签 notice `no bookmarks`。
- 渲染：diff 行左侧装饰对 bookmarked 行加标记（在 rebuildDiffDisplay 的装饰
  前缀中加 `⚑`/`*`，需检查 diff 行渲染结构）；树行不加。
- keymap 条目 `diff-bookmark`（Keys "B"，但 b 在 diff 页未占用？检查 keymap：
  `b` 是 tree-refs 在树页；diff 页 b 未用）与 `diff-bookmark-next`（Keys "'"）。
  dispatch 测试 ctxDiff 补 "b", "'"。
- 测试：toggle、标记渲染、跨文件跳转（构造两个文件 bookmarks 后按 `'`）、
  空书签 notice、keymap 文档。

## 风险

- `b` 在 diff 页是否已被占用需确认（keymap 中 diff-* 键列表无 b；
  tree-refs b/h 仅 ctxTree）；`'` 未被任何页面使用。
