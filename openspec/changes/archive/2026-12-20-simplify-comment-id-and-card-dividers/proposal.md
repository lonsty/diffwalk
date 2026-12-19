# Proposal

## Why

评论 ID 的 `c` 前缀没有任何语义，只是沿用了旧 `c<N>` 序列格式的遗留；评论卡片里根消息与回复仅以空行和 `author:` 一行文本区分，视觉上无法快速分辨消息边界、回复作者与时间。

## What Changes

- **BREAKING**：评论 ID 去掉 `c` 前缀，改为 8 位小写 base32 随机串（如 `7k2m6qxa`），仍为全局唯一、不复用；`ValidID` 校验同步改为 8 位字符。旧格式 ID 不做兼容（与上一变更的"不考虑兼容"一致），已有数据库中的旧 ID 不被视为有效。
- 评论卡片回复之间增加分割线：每条回复前渲染一条暗色横线，线上带回复作者与本地时间（`author · YYYY-MM-DD HH:MM`）；根消息作者仍在卡片标题，回复正文保持评论正文配色，悬停/折叠行为不变。
- 同步规格 `comment-storage`、`review-comments`、`terminal-ui` 与 README 中的 ID 示例和卡片说明；示例 ID 更新为无前缀格式。

## Capabilities

### New Capabilities

无。

### Modified Capabilities

- `comment-storage`: 全局唯一评论 ID 格式改为 8 位小写 base32，无前缀。
- `review-comments`: 评论稳定 ID 的格式描述与场景示例更新。
- `terminal-ui`: 评论卡片展示线程回复时使用带作者与时间的分割线。

## Impact

- `internal/comment/comment.go`：`NewID`、`ValidID` 与注释。
- `internal/ui/comment_card.go`：卡片正文行模型与分割线渲染。
- 相关测试（`internal/comment/comment_test.go`、`internal/ui/comment_thread_test.go`）与 README。
- 规格 `comment-storage`、`review-comments`、`terminal-ui`。
