# Proposal: 评论概览导出/发送遵循概览过滤条件

## 背景

评论概览页（`C`）的文本过滤（`/`）与状态过滤（`s`）会缩小可见行；`y` 导出与 `Y` 发送（以及带过滤时的批量 `x`/`d`）已作用于可见集合，但目前 `y`/`Y` 仍导出/发送**全部** open 评论，用户过滤出"仅 open"或输入查询后按 `y` 会得到与屏幕不一致的清单。第 235 轮后过滤组合更细，这一不一致更明显。

## 目标

当评论概览页有生效的文本过滤或状态过滤时：
- `y`（导出一份可复制 Markdown 到剪贴板和 `.git/diffwalk/comments.md`）与 `Y`（发送到 Claude 会话）只包含**可见行**中未被过滤掉的评论（即 `commentsVisible()` 的 id 集合）。
- 状态过滤为 `resolved`/`outdated` 时，导出格式支持包含 resolved 评论（复用 `comment.FormatOptions{IncludeResolved: true}`）；`outdated` 评论仍在导出中带上现有 `(outdated)` 标注？——检查 `comment.Format` 无法区分 outdated；改为导出仅选择可见评论，outdated 评论照常导出并在正文保留原文（不加标注，避免误导）；提示文案 `exported N comments (filtered)` / 无可见评论时 `no visible comments to export`。
- `Y` 发送与导出使用同一份过滤后文本；无可见评论时提示 `no visible comments to send`。
- 无过滤时行为完全不变（导出全部 open 评论，`exportText` 字节一致）。

## 非目标

- 不改 CLI 导出/发送
- 不改 diff 页与树页的 `y`/`Y`（无概览过滤状态）
