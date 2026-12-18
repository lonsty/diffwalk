# Proposal

## Why

outdated 评论处理模式（`m`）目前只支持键盘操作：进入模式后鼠标被整体禁用（`model.update` 的 `tea.MouseMsg` 直接返回），不能滚轮快速浏览 diff，也不能点击选行或一步挂载；确认挂载后只能靠光标 + `Enter`，对习惯鼠标浏览的 diff 使用方式效率较低。

## What Changes

- 在 outdated 评论处理模式中放开鼠标：
  - 滚轮滚动 diff 视图，不移动光标、不改变当前处理的评论；
  - 单击可评论行：把光标移到该行并进入**预挂载（pre-attach）**状态，在该行下方显示虚线边框的预挂载预览卡（显示当前评论的 ID、原行标签、原代码引用与正文），同时隐藏底部信息卡；
  - 预挂载状态下移动光标或单击其他可评论行，预挂载预览跟随；
  - 双击可评论行：**一步挂载**（直接把当前评论重新挂载到该行，不保留预挂载确认阶段）；
  - 单击不可评论行或已有其他评论的行给出拒绝提示并保持现状。
- 预挂载状态下的键盘语义：`Enter` 确认挂载、`Esc` 取消预挂载（回到模式并重新显示底部信息卡），再次 `Esc` 退出模式；`s`/`S`/`x`/`d` 等处置动作在预挂载状态下先与普通状态一致或取消预挂载后执行（实现明确：处置动作作用于当前评论，不影响预挂载目标冲突校验）。
- 模式内状态栏与页脚键位提示区分普通状态与预挂载状态。

## Capabilities

### Modified Capabilities

- `review-comments`: outdated 评论处理模式支持鼠标滚轮/单击预挂载/双击一步挂载，以及预挂载状态下的确认与取消。
- `terminal-ui`: 预挂载行下虚线预览卡渲染、预挂载/确认状态下的状态栏与页脚键位提示。

## Impact

- 代码：`internal/ui/model.go`（放开模式内鼠标拦截并路由到模式处理）、`internal/ui/comment.go`（预挂载状态、跟随光标、`s/S/x/d` 与预挂载的交互、双击一步挂载）、`internal/ui/diff.go`（`diffDisplay` 预挂载行、`rebuildDiffDisplay` 展开、`viewDiff` 隐藏信息卡与虚线边框渲染）、`internal/ui/pagespec.go`（模式鼠标处理、页脚提示）、`internal/ui/layout.go`（状态栏提示）、`internal/ui/help.go`、对应测试与 `README.md`。
- 依赖：在 change `reattach-pre-attach-ui`（outdated 评论处理模式、底部信息卡、skip/resolve/delete、自动推进）实现后实施。
- 兼容性：不改变非模式下的 diff 页鼠标/键盘行为；不改变评论存储、ID 与 active/outdated 判定。
