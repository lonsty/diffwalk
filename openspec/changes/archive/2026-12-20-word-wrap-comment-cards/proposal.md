# Proposal

## Why

评论卡片与 outdated 底部/预览卡使用 `wrapCommentLines` 按固定列硬换行，会把英文单词从中间切断（如 `sinc` / `e this comment`、`MatchA` / `ny`），与编辑器（`wrapEditorRows` 已按词软换行）不一致，阅读体验差。

## What Changes

- `wrapCommentLines` 改为单词感知换行：在不超过宽度时优先在最后一个空格处断行，长单词/无空格文本才按列硬断；保留作者原有换行；换行后去掉行尾空格或保留语义不变，不改变卡片高度计算的正确性（高度仍按结果行数）。
- 卡片、preview 卡和 outdated 信息卡（共用 `wrapCommentLines`）同步受益；引用块 `> ` 前缀保持每行开头。
- 编辑器已按词换行，此处不改变编辑器行为。

## Capabilities

### New Capabilities

无。

### Modified Capabilities

- `review-comments`: 评论卡片与 outdated 卡片正文按词软换行。
