# Proposal

## Why

行内评论功能上线后，几处交互细节影响阅读与操作：diff 页滚轮滚动会改变当前行光标；并排布局中被评论的长行折行后评论卡片重复出现；ref 选择器双击分支不能像双击提交那样直接确认；加载状态与操作反馈分散在页面主体与页脚且不会自动消失。统一修复这些体验问题可让评审流程更稳定、可预期。

## What Changes

- **diff 页滚轮只滚动视口**：滚轮不再把当前行光标拉到可见区域边缘；光标保持原选中行，只有键盘移动光标或定位操作时才重新把光标带入可见区域。
- **折行代码行只显示一次评论卡片**：并排布局中一条被评论的代码行折成多个显示行时，评论卡片只在该组折行的最后一行下方出现一次，不再在每个续行重复渲染；折叠高亮覆盖该行的全部显示行。
- **ref 选择器双击分支直接确认**：单击分支继续选中分支并在右列展示其提交列表；双击分支则直接选择该分支的默认值——最新提交（若目标端为当前分支则为 working tree 行），提交异步加载完成后再完成选择。
- **统一底部状态栏反馈**：所有加载状态（reloading、rendering、scanning、sending 等）、操作提示与页面错误统一显示在底部状态栏（页脚），不再插入页面主体前缀行；临时操作反馈显示 3 秒后自动消失，加载状态持续到操作结束，错误状态持续到被新的成功操作清除；键位提示在无反馈时照常显示在底部。
- 更新帮助页、`--help`、README 与相关测试。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `terminal-ui`: ref picker 双击分支确认语义、鼠标滚轮在 diff 页不改变选中行、新增底部状态栏统一反馈与自动消失要求。
- `diff-viewer`: 滚动与定位中明确滚轮只滚动视口、不改变当前行光标，键盘移动仍保持光标可见。
- `review-comments`: 行内评论展示与折叠中明确折行续行不重复渲染评论卡片，卡片只出现在整组折行之后。

## Impact

- 代码：`internal/ui/diff.go`（`scrollDiff` 去掉光标回拉、`rebuildDiffDisplay` 折行卡片去重）、`internal/ui/mouse.go`（picker 分支双击、注释/状态清理）、`internal/ui/picker.go`（双击分支默认确认与异步提交完成后确认）、`internal/ui/model.go`（状态栏与通知定时器状态、消息处理）、`internal/ui/layout.go`（`scaffold` 页脚状态栏渲染）、`internal/ui/tree.go`、`internal/ui/repo_picker.go`、`internal/ui/claude_sessions.go`、`internal/ui/comment.go`（提示统一走底部状态栏）、`cmd/diffwalk/main.go`（把 `tea.Program.Send` 绑定到通知调度器）、`internal/ui/help.go`、`README.md`。
- 不新增外部依赖；窗口框架高度与各页面主体行数保持不变。
- 测试：更新滚轮、忽略配置提示、布局/状态相关断言；新增折行评论卡只出现一次、picker 分支双击（同步缓存与异步加载两种路径）、状态栏优先级与 3 秒过期测试。
