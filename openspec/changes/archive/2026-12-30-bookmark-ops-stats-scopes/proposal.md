# Proposal

## Why

round 295–298 把书签接入了 TUI、`diffwalk bookmark` 与 `comment review`，但仍有两处运维可见性缺口：
1. `diffwalk comment scopes`（列出/修剪 scope）与 `comment scopes --empty`/`--prune` 只统计评论：一个只剩书签（或 marks）的 scope 会被 `--empty` 当作“空 scope”列出并被 `--prune` 删除（连同书签一起删掉），同时 scope 列表里看不到每个 scope 有多少书签，无法判断哪些 scope 是活的。
2. `diffwalk stats` 完全看不到书签/审阅密度：评审者想知道变更集里书签分布（每目录/状态/文件的书签数），与 added/deleted 一起看以定位需要重读的区域。

本轮补齐：
- `store.ScopeInfo` 增加 `Bookmarks int`（ListScopes 子查询统计 bookmarks 行数）；`comment scopes` 输出（text/json/jsonl）带 `bookmarks` 字段；`--empty` 改为“无评论且无书签且无 marks 的 scope”（需要查询 marks 计数，ListScopes 也带 `Marks int`），`--prune` 的 empty 判定同步使用新定义（有书签/有 marks 的 scope 不再被删）；`--sort` 新增 `bookmarks`。
- `diffwalk stats` 新增 `--by-dir`/`--by-status`/`--by-file` 行字段 `bookmarks`（当前 scope 各文件/分组书签数），汇总对象新增 `bookmarks: {total, files}`，`--sort bookmarks`；stats 仍只读打开 store（`OpenReadOnly`，不建库）。

## What Changes

- `internal/store/store.go`: `ScopeInfo.Bookmarks`, `ScopeInfo.Marks`; `ListScopes` 子查询增加 bookmarks/marks 计数。
- `cmd/diffwalk/comment.go`: `cliScope.Bookmarks`/`Marks`（json/jsonl/text 行 `N comments  M bookmarks`）；`--empty` 谓词改为 `Comments==0 && Bookmarks==0 && Marks==0`；`--prune` 空 scope 判定同步；`--sort bookmarks` 排序键；usage 更新。
- `cmd/diffwalk/stats.go`: stats 打开只读 store（repo scope 派生后）读取 `LoadBookmarks(spec.key)`；`statsResult.Bookmarks statsBookmarksJSON{Total,Files}`；`statsDirJSON`/`statsStatusJSON`/`statsFileRowJSON` 加 `Bookmarks int`；`--sort bookmarks`；text 表格加 bookmarks 列；stats 仍不创建数据库、无 store 时全 0。
- completion: `comment scopes --sort` 枚举加 `bookmarks`；`stats --sort` 枚举加 `bookmarks`。
- usage/README：`## Comment CLI` scopes 与 `## Stats` 段更新；spec delta `cli-diagnostics`（stats bookmarks）与 `comment-cli`（scopes bookmarks/empty/sort）。
- 测试：`cmd/diffwalk/bookmark_ops_scopes_test.go`（ListScopes counts、scopes text/json/jsonl bookmarks、--empty 不列只剩书签/只剩 marks 的 scope、--prune 保留、--sort bookmarks）；`cmd/diffwalk/stats_bookmarks_test.go`（by-dir/by-status/by-file bookmarks 列、json/bookmarks 对象、--sort bookmarks、只读不建库）；store `ListScopes` 计数测试。
