# Proposal

## Why

diff 页每次渲染可见的评论卡片行时，`renderCommentCardRow` 对每个卡片行都调用一次 `commentCardBodyRows`（`comment_card.go:304`），它会重新对整条线程的所有消息做词级换行；一屏多个卡片或长线程时，每个可见卡片行都重复包装同一线程的全部正文。`rebuildDiffDisplay` 计算卡片高度时已经包装过一次（`commentCardRows`），渲染又按行重算，属于重复工作。成熟 UI 对长文本换行结果按 (内容, 宽度) 缓存（类似编辑器行回流的 memo）。

## What Changes

- 为评论卡片的正文换行结果增加按卡片内容与宽度缓存的机制：同一评论线程在同一宽度下的 `commentCardBodyRows` 结果被复用（渲染与高度计算共用）；评论内容变化（编辑/回复/解决状态显示）、宽度变化或评论集合重载时缓存失效。
- 渲染结果（卡片行数、换行文本、样式、点击/悬停）保持不变。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

（无；本 change 通过 `terminal-ui` 的 ADDED 需求补充评论卡片渲染缓存约束）

## Impact

- 代码：`internal/ui/comment_card.go`（缓存查询/构建）、`internal/ui/model.go`（commentState 或独立缓存字段）、`internal/ui/comment.go`/`comment_outdated.go`（评论变更失效，或按内容键自动失效）。
- 测试：新增回归测试验证缓存与无缓存结果一致、宽度变化/评论编辑后重算、线程回复后新内容显示。
- 不影响其他模块与 CLI。
