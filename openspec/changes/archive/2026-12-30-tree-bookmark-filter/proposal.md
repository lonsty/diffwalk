# Proposal

## Why

书签已经持久化到 scope 并有 CLI，但 TUI 树页完全看不到“哪些文件有书签”：文件行状态区没有书签 token，`u`/统一审阅过滤也没有 bookmarked 状态。评审者在多文件变更里无法一眼找出自己标过书签的文件，也没有办法只列出带书签的文件逐个跳转（成熟评审/IDE 工具如 GitHub Files changed 的 bookmark 过滤、VS Code 的大纲书签都会在列表行显示标记并支持过滤）。

本轮为树页补齐书签可见性：
1. 树文件行状态区新增书签 token（`⚑ N`，当前 scope 下该文件的书签数，放在评论计数与 low-attention 之间、diff stat 之前；无书签不显示）。
2. 树审阅状态过滤 `u`/`U` 新增 `bookmarked` 状态（有至少一个书签的文件），循环顺序 all → unreviewed → reviewed → commented → outdated → bookmarked → all（`U` 反向）；空结果提示 `no bookmarked files` / `the tree shows only bookmarked files` / `u show all files`。
3. 在 diff 页切换书签（`B`）或 reload 后，若当前过滤是 `bookmarked`，树即时重建跟随（与 commented/outdated 过滤对评论变更的重建一致）。
4. 更新 keymap/help/README 文本与 spec。

## What Changes

- `internal/ui/model.go`：`reviewedFilter` 新增 `filterBookmarked`（`next`、`label` 返回 `bookmarked`）。
- `internal/ui/tree.go`：`counts()` 与 `rebuild()` 的 `keep` 增加 `filterBookmarked`（`m.fileBookmarkCount(f.Path) > 0`）；空过滤提示增加 bookmarked 分支；状态区 token `appendBookmarkCountToken`（`⚑ N`，主题色 Bookmark/Accent，宽度已知）。
- `internal/ui/diff.go`：`diffBookmarkKey` 切换后调用 `m.rebuildIfBookmarkFilter()`；新增 `fileBookmarkCount(path) int`。
- `internal/ui/comment.go` 或 model 审批/刷新路径：`applyReloadResult` 在 `revFilter == filterBookmarked` 时重建（bookmarks 随 reload 到达）。
- `internal/ui/keymap.go`：`tree-review-filter` 的 Long 与 README 行更新（`u`/`U` 列表加 bookmarked），`diff-bookmark` 的 Long 提到树行计数；运行 `UPDATE_README=1` 更新 README Keys 表。
- README `### Reviewing` 的状态区 token 说明与 `### Bookmarks` 段补充树行标记与过滤说明。
- spec delta：`terminal-ui`（树页书签 token 与过滤要求）、`review-state`（bookmarked 过滤语义）。
- 测试：`internal/ui/tree_bookmark_test.go`（token 渲染、过滤保留/隐藏、循环顺序与反向、空提示、diff 切换书签后过滤刷新、reload 后过滤刷新）。
