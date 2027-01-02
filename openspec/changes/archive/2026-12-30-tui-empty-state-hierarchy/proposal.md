# Proposal

## Why

第 5 轮审视 TUI 各页空状态（无变更、无匹配、无评论、无会话、无仓库、帮助搜索无结果、diff 加载失败）：各页文案内容已齐，但层级与配色不统一——标题和说明都用 Body，动作提示用 Faint 且与说明混排，没有"标题 → 原因 → 可执行动作"的视觉层次；某些页（评论空态）缺少可执行动作。

成熟应用背书：GitHub / VS Code 空状态采用"标题 + 弱化原因 + 明确下一步动作"三层结构；lazygit / k9s 空面板使用居中的状态标题与键位提示；Linear 搜索无结果用强调色标题 + 说明 + 清除动作。

## What Changes

- 新增共享空状态构造 `emptyStateLines`（`internal/ui/empty_state.go`）：
  - 首行：标题，粗体 + `theme.Accent`（错误块保留 `theme.Deleted`）；
  - 第二行：原因/上下文说明，`theme.Dim`；
  - 第三行：动作行，按 ` · ` 分 token，键帽粗体 `theme.Body`、说明 `theme.Faint`；纯文本与原文案逐字一致；
  - 每行按可见宽度裁剪，保持原来的块行数与居中布局。
- 逐页接入：文件树全部空态分支、仓库选择器、Claude 会话选择器、评论总览（空态与无匹配，补动作行）、diff 空态与加载失败块、帮助无匹配说明（保留按宽度换行，先换行纯文本再着色）。
- 新增 `internal/ui/empty_state_hierarchy_test.go`：各页三层配色/粗体、dark/light/mono（mono 无颜色 SGR）、2/10/20/40/100 宽度不溢出、块仍居中且行数不变、原键位文案不变。
- 更新 `terminal-ui` spec 与 README 空状态说明。

## Impact

仅 TUI 空状态/错误块的文字样式；文案、键位、页面高度、滚动、鼠标映射、页脚提示、帮助键表与 CLI 输出不变。
