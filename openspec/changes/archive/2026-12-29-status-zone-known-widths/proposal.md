# Proposal: 状态区固定文本 token 与注释计数按已知宽度构造

## Why

`appendStatusTokens` 每次构造状态 token 时仍为固定文本调用 `fg(...)`/`faint(...)` 拼接字符串再 `makeStatusToken` 做 `widthOfSimple` 扫描；普通文件行（无评论、无 reviewed/low）还要走 `fileCommentCounts`（`comment.Count` 遍历中每个文件都查 `m.comments[path]`、`m.outdatedComments[path]` 两次 map 查询）与 `vw(name)` 等重复扫描。CPU profile（`BenchmarkTreeView`）：`appendStatusTokens` 占 ~11%（含 `fileCommentCounts` map 查询 ~1.8%）。

## What Changes

- `appendStatusTokens` 中固定文本 token（`✓`、`low`、dimmed `+N -M` 的 `faint` 包装、以及常见的 diff stat）改为已知宽度构造：固定文本宽度常量，`faint`/`fg` 按同一字节形式拼接；`makeStatusTokenKnown(text string, w int, simple bool)` 直接生成 token，不调用 `widthOfSimple`。
- 注释计数仍用 `widthOfSimple`（含可变数字与图标，短串）。
- `fileCommentCounts` 在 path 无评论且无 outdated 记录时快速返回零值（避免 `comment.Count` 空 map 遍历与两次 map 查找导致的开销；仅在 `m.comments`/`m.outdatedComments` 有该 path 时才分类）。
- 输出字节与参考对照测试逐字节一致。

## Assumptions

- 以现有 `refRenderRowZoneWidth` 对照与新增 token 构造对照测试验证；`BenchmarkTreeView` 改善。
