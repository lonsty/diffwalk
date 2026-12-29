# Proposal

## Why

重建 diff 视口（`rebuildDiffDisplay`）会对每一行调用 `commentOnLine` → `commentFor`，后者对该文件的全部评论做线性遍历并逐条拼接锚点字符串比较。长文件且评论较多时，每次打开文件、光标触发重建或评论变动都出现 O(行数 × 评论数) 的查找开销。

## What Changes

- 为当前文件维护评论锚点索引（`anchorKey -> 候选 comment id 列表`），在 `rebuildDiffDisplay` 开始时一次性构建，`commentFor` 优先查索引，无索引时回退线性扫描。
- 在所有评论集合变更入口（新增、编辑、回复、删除、重新挂载、重读、reload）统一失效索引，保证下次查找立即看到最新状态。
- 保持既有语义：跳过 outdated 评论，同一锚点存在多条评论时取其一。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

（无；本 change 通过 `terminal-ui` 的 ADDED 需求补充性能约束）

## Impact

- 代码：`internal/ui/comment.go`（索引构建/失效与 `commentFor`）、`internal/ui/diff.go`（`rebuildDiffDisplay` 构建索引）、`internal/ui/comment_outdated.go`、`internal/ui/model.go`（失效调用点）。
- 测试：新增覆盖索引与线性扫描结果一致、各变更路径同步的回归测试。
- 不影响 `internal/git`、`internal/store`、`internal/comment` 与 CLI。
