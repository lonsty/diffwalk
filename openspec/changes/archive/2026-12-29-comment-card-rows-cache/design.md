# Design

## Context

`renderCommentCardRow`（`comment_card.go:266`）对每个 body 行调用 `commentCardBodyRows(c, inner)`，而 `rebuildDiffDisplay` 计算卡片行数时也调用 `commentCardRows` → `commentCardBodyLines` → `commentCardBodyRows`（重复一次）。`commentCardBodyRows` 的消息格式（作者/时间分隔）与换行只依赖评论线程内容、`inner` 宽度与主题颜色（分隔行文本与颜色相关字段），不依赖选中/悬停或光标。`editorHistoryWrap` 已经为回复编辑器做了相同的按宽度缓存。

## Goals / Non-Goals

**Goals:**

- 相同 (评论内容, 宽度) 下的换行结果只计算一次，渲染与高度计算共用。

**Non-Goals:**

- 不改卡片布局、换行规则与样式。
- 不改 diff 显示列表的构建逻辑。

## Decisions

- 在 `commentState` 增加共享指针缓存 `cardWrapCache`（map key：评论 ID + 内容指纹/版本 + inner 宽度 → `[]cardBodyRow`），由于 model 按值拷贝，使用共享指针并在评论内容变更入口失效；`commentCardRows` 与 `renderCommentCardRow` 都从缓存取。
- 失效策略：按内容键（评论 id + 消息数/更新时间的哈希或直接比较 `Comment` 内容摘要 + inner）不自增手工失效 —— 为避免在十余个入口加失效调用，可记录该评论的线程内容指纹（消息条数 + 各消息 Body/Author/Seq + Resolved/ResolvedBy/UpdatedAt）与 inner；键不匹配即重算。缓存容量按当前文件评论数有界（只缓存当前 diff 的卡片），在 `rebuildDiffDisplay`/reload 时清理旧文件的条目或整个 map。
- 备选：仅在 `diffDisplay` 中存预计算 rows → 显示行只存指针/行号即可，但 `commentCardRows` 仍需高度且 `renderCommentCardRow` 被测试直接调用；模型级缓存兼容测试。 注意 `renderCommentCardRow` 被测试直接调用（comment_thread_test 构造 `diffDisplay{comment:&card}`），缓存缺失时需能现场计算并缓存。

## Risks / Trade-offs

- [缓存与评论内容不同步] → 内容指纹作为缓存键的一部分，变化即未命中；测试覆盖回复/编辑/解决。
- [值拷贝模型与共享缓存] → 同 help/picker 模式：共享指针，键包含内容与宽度；空指针时现场计算。

## Open Questions

（无）
