# Design

## 数据结构

- 新增 `cliDirCounts{dir,total,open,resolved,outdated}`。
- `cliSummary` 增加 `ByDir bool json:"byDir,omitempty"`、`Depth int json:"depth,omitempty"`、`Dirs []cliDirCounts json:"dirs,omitempty"`；`Paths []cliPathCounts json:"paths"` 保持字段名恒输出数组（by-dir 时输出 `[]`），避免破坏既有 JSON 消费方。

## 聚合与过滤

- `cmdSummary` 现有路径计数完成后，若 `byDir` 为真：按 `statsDirKeyDepth(path, depth)` 把每个 `cliPathCounts` 聚合进 map，再按目录名排序生成 `[]cliPathCounts{Path: dir, ...}`（LatestUpdated 不参与），随后复用既有 `sortSummaryPaths` 与 `--reverse`。
- 过滤先作用于评论再聚合，语义与不带 `--by-dir` 一致。

## 参数校验

1. `--depth` 值用 `parseStatsDepth` 校验（非正整数退出 2）
2. `--depth` 无 `--by-dir` → 退出 2（`--depth only applies with --by-dir`）
3. `--by-dir` + `--sort updated` → 退出 2（`--sort updated only applies without --by-dir`）
4. 其余既有校验与输出顺序不变
