# Design

## Context

见 `proposal.md` 的 Why。`commentFor` 当前对 `m.comments[m.diffPath]` 整张 map 线性遍历、逐条拼接 `commentAnchor` 并比较，再由 `rebuildDiffDisplay` 对每一行调用。评论集合变化的入口分散在 `comment.go`（`rereadComments`、`applyDelete`、`applyEditRoot`、`applyCreate`、`addReply`）、`comment_outdated.go`（`deleteCommentByID`、`applyAnchorUpdate`）与 `model.go`（`applyReloadResult`）。

## Goals / Non-Goals

**Goals:**

- 每行评论查找由 O(评论数) 降为常数级，并保证索引与 `m.comments` 同步。
- 保持 `commentFor` 对调用方（含测试直接注入 `m.comments`）的既有语义。

**Non-Goals:**

- 不改评论域层数据结构、SQLite 存储与 CLI。
- 不引入跨文件索引或在渲染循环外缓存评论计数。

## Decisions

- 决定：在 `commentState` 增加 `anchorIndex map[string][]string` 与 `anchorIndexPath string`；`buildAnchorIndex(byFile)` 为每个 `anchorKey` 收集全部 id 并排序；`commentFor` 在索引存在且 `anchorIndexPath == m.diffPath` 时按 key 取候选并跳过 outdated，否则回退原有线性扫描。
- 在 `rebuildDiffDisplay` 开头重建当前文件索引（O(评论数) 一次），每行查 map（O(1)）。
- 所有评论集合写入口调用 `invalidateAnchorIndex()` 清空索引；outdated 状态变化不失效索引（outdated 在查找时过滤）。
- 备选：只在 `rebuildDiffDisplay` 临时建表 → `commentFor` 其他调用方（光标判断、`jumpComment`、`diffResolve` 等）仍需线性扫描；存模型字段更一致。

## Risks / Trade-offs

- [索引与 m.comments 不同步] → 所有写入口统一失效；直接修改 `m.comments` 的测试经 `rebuildDiffDisplay` 重建 index 或走回退分支。
- [空索引与无索引语义] → `commentFor` 区分 `anchorIndex != nil` 与 nil，并在 path 不匹配时回退扫描。

## Open Questions

（无）
