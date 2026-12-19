# Proposal

## Why

outdated 评论处理模式（`m`）存在三处体验与一致性问题：

1. **挂载路径不统一**：键盘 `j/k` 移动光标后 `Enter` 直接挂载，鼠标单击可评论行却先进入预挂载（虚线预览卡）再 `Enter` 确认，双击又跳过预挂载直接挂载；三条路径语义不同，增加学习成本，也容易在未确认预览的情况下误挂。
2. **信息卡原代码引用格式生硬**：信息卡与预挂载预览卡用 `orig: <代码>` 前缀展示原代码引用，与导出 Markdown 使用的 `> <代码>` 引用风格不一致，也与 GitHub/GitLab review 卡片的引用块风格不一致。
3. **已解析（resolved）的 outdated 评论不可见、不可恢复**：`x` 标记 resolved 后，`outdatedTargets` 过滤掉 `Resolved` 评论，diff 卡片也不渲染 outdated，导致它在模式和界面里完全消失（只能通过修改 `state.json` 恢复），不符合「评论可回溯、处置可逆」的目标。

## What Changes

- **统一挂载路径**：outdated 模式下任何把光标定位到可评论行的操作（键盘 `↑↓`/`j k`/分页/`g G` 移动，或鼠标单击）都进入**预挂载**（行下虚线预览卡、隐藏底部信息卡）；`Enter` 始终确认挂载当前预挂载目标；双击可评论行等价于「定位并确认」（直接挂载）；光标落到不可评论或已有评论行时清除预挂载并保持回到底部信息卡，提示拒绝原因；`Esc` 在预挂载态取消预挂载、普通态退出模式。取消/冲突等校验语义保持不变。
- **引用块格式**：信息卡与预挂载预览卡的原代码引用从 `orig: <quote>` 改为 Markdown 引用块格式（`> <quote>`，暗色引用样式；多行/折行时续行保持引用缩进），与导出文本的 `> quote` 及成熟 review 工具一致；行号标签（`was new N` / `was old N`）仍在卡片标题中。
- **已解决 outdated 留在循环中**：模式列表 `outdatedTargets` 包含已解决（resolved）outdated 评论，按 ID 顺序与未解决评论一起循环，信息卡/预览卡稳定显示（标题带 `✓ resolved`）；已解决评论沿用现有已解决样式（绿色 `✓ resolved` 标记 + 暗色行号标签，卡片配色与其他评论一致，不新增特殊只读配色）；在已解决评论上 **不支持 attach**（`Enter`/双击/单击预挂载拒绝并提示 `resolved outdated comment cannot be attached`），但支持 `x` 重新打开为未解决 outdated（与 active 评论 `x` 语义一致，批量恢复进可 attach 状态）、`d` 删除与 `s`/`S` 跳过；初始进入模式优先选中第一条未解决 outdated（若无未解决则选中第一条已解决）；未解决评论的数量统计（`!N`、`K outdated`、页脚）保持只统计未解决 outdated。

## Capabilities

### Modified Capabilities

- `review-comments`: outdated 处理模式的统一预挂载路径、已解决 outdated 评论保留在循环与只读/可重新打开语义。
- `terminal-ui`: 信息卡/预览卡引用块格式、已解决 outdated 评论的已解决样式（沿用绿色 `✓ resolved`）与模式内提示。

## Impact

- 代码：`internal/ui/comment.go`（模式列表包含 resolved、统一预挂载入口与只读校验、卡片内容/样式）、`internal/ui/diff.go`（`preAttach` 渲染/交互、卡片引用块）、`internal/ui/pagespec.go`（鼠标单击/双击与键盘 Enter 的统一、页脚提示）、`internal/ui/layout.go`（已解决卡片颜色/状态）、对应测试与 `README.md`。
- 依赖：在 `unify-footer-status-bar`（统一状态栏/键帽提示）之后实施效果最佳；本 change 不改变状态栏优先级模型。
- 兼容性：不改变评论存储、ID、active/outdated 判定与导出/发送过滤（resolved 评论仍被跳过）；不改变 active 评论的 `x`/`d`/`i` 行为。
