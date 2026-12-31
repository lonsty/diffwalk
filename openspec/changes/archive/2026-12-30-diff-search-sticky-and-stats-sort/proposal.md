# Proposal: diff 搜索查询跨文件保持 + stats --sort 排序

## Why

两个用户可感知的体验/功能缺口：

1. 在 diff 页用 `/` 搜索后按 `J`/`K` 切到下一个文件时，查询被清空，需要重新输入——跨文件查找同一标识符（重构检查、找残留调用）时反复输入很烦。成熟工具（`less` 的跨文件搜索、`rg` 导航）在切换文件时保留查询并重新高亮。 
2. `diffwalk stats --by-dir` 的目录表固定按目录名升序，无法按改动规模找热点；mark list / comment review 已支持 `--sort/--reverse`，stats 缺失同族能力。

## What Changes

- diff 页跨文件搜索保持：
  - `J`/`K` 切换相邻文件（`gotoAdjacentFile`）和树页重新打开文件（`openDiff`）时保留当前 `searchQuery`（若搜索输入框处于激活态则先提交查询并退出输入态），加载完成后在新文件上重新计算命中（`applyDiffLoaded` 的 `refreshSearch` 已存在），命中数显示在 footer；无命中时同样走整文件 fallback 逻辑（查询保留时若新文件 diff 无命中则显示 `no match` 与整文件行数）。
  - 从 diff 返回树（`closeDiff`）、`r` 重载、`Esc` 清搜索、`f` 整文件切换、`c` 比较模式切换仍清空查询（与既有 `TestDiffSearchFallbackCachesAcrossQueriesAndReloadResets` 行为兼容：重载继续清空）。
  - 新增测试覆盖：J/K 保留查询并在新文件重算命中、无命中显示 no match、树页打开新文件保留、返回树/重载清空。
- `diffwalk stats --sort path|files|added|deleted|reverse`：
  - `--sort path`（默认，目录名升序）、`--sort files`（文件数降序）、`--sort added`（新增行降序）、`--sort deleted`（删除行降序），并列按目录名升序；`--reverse` 翻转最终顺序；`--sort` 不带 `--by-dir` 仍允许但仅影响目录表（不可见时不报错），未知值退出 2；`--sort`/`--reverse` 支持 `--json` 与文本一致顺序。
  - 更新 usage、completion、README、spec `cli-stats` delta。

## Assumptions

- 保留的查询在切到无命中文件时不会自动跳到整文件视图（需要用户按 Enter 才切换），与现有 no-match 行为一致。
- `--sort` 仅改变 `--by-dir` 表格行序；不带 `--by-dir` 时不产生可见变化但合法。
