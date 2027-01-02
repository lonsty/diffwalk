# Proposal

## Why

本轮把书签纳入 `comment review`：
1. 汇总新增 `bookmarks` 对象 `{total, files, stale}`（total=当前 scope 书签数，files=有书签的变更文件数，stale=checks 判定的 stale 书签数），每文件条目新增 `bookmarks` 计数（当前 scope 该书签数）。
2. `--check` 新增 `staleBookmarks` 计数：stale 书签 > 0 使 `ok=false`、退出 1、check 行显示 `pending (... , N stale bookmarks)`；JSON `check` 对象新增 `staleBookmarks`。
3. `--sort` 新增 `bookmarks`（书签数降序，ties by path），`markdown` 与文本汇总行加入书签信息。
4. `--path`/`--text`/`--status` 等现有过滤不影响书签计数（书签按变更集统计，与 reviewed 计数一致）。

## What Changes

- `cmd/diffwalk/comment_review.go`：`reviewBookmarksJSON{Total,Files,Stale}`；`reviewFileJSON.Bookmarks int`；`reviewResult.Bookmarks`；`reviewCheckJSON.StaleBookmarks`；`reviewHeaderLineJSON.Bookmarks`；`--check` 计算 stale 书签（复用 `bookmarkAnchorEvaluator`）并纳入 ok/exit；text 行 `bookmarks: N` 追加到汇总与每文件行；jsonl header 带 bookmarks。
- `cmd/diffwalk/file_sort.go`：`fileSortKeys` 加 `bookmarks`；`fileSortRow.bookmarks`；`sortFileRows` 支持降序。
- `cmd/diffwalk/comment_review_md.go`：markdown 报告 summary 段与文件行加入书签计数与 stale 提示。
- `cmd/diffwalk/comment.go`：`commentUsage` 的 review 行/说明与 `usageHead`/`completion.go` review 选项 `--sort` 枚举加 `bookmarks`。
- README：`## Comment CLI` 的 review 段与 `comment review --json` 形状说明补书签；`## Bookmark CLI` 提 review 集成。
- spec delta：`comment-cli` 三个 ADDED Requirement（review 书签汇总、--check stale 书签门禁、--sort bookmarks 与 markdown/text 输出）。
- 测试：`cmd/diffwalk/comment_review_bookmarks_test.go`（汇总/每文件计数、stale 与 --check 退出 1、--sort bookmarks、json/jsonl/markdown/text 形状、无书签时零值且不建库）。
