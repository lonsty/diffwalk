# Proposal

## Why

上一版 `outdated-comment-reattach` 的 `m` 重新挂载模式存在两类问题：

1. **上下文不足**：待处理评论只在单行状态栏里显示 ID 与摘要，看不到原代码引用 `Quote` 与完整正文，难以判断该重新挂载、解决还是删除。
2. **缺少出口**：`x` 与 `d` 只作用于 active 评论（走 `commentOnLine`），outdated 评论除了重新挂载之外没有跳过、解决或删除的操作，只能永远留在树页 `!N` 与页脚 `outdated` 计数中。
3. **命名与定位偏窄**：`m` 模式的职责不只是 reattach，而是集中处理当前文件的 outdated 评论——逐条查看后选择重新挂载、跳过、解决或删除；reattach 只是其中一个动作。

## What Changes

- 将 diff 页 `m` 模式定名为 **outdated 评论处理模式**（outdated comments mode）：进入时加载当前文件数字 ID 最小的未解决 outdated 评论，提供逐条查看与处置。
- **底部信息卡**：在该模式非预挂载状态下，diff 视图正文底部固定显示当前评论信息卡（ID、序号 `i/n`、原行标签 `was new N` / `was old N`、原代码引用 `Quote`、评论正文），代码区至少保留 3 行。
- **选择性处置**：
  - `Enter` 把当前评论重新挂载到光标所在可评论行（保留既有校验：不可评论行与目标行已有其他评论时拒绝并保持模式）；
  - `s` / `Tab` 跳过当前评论并切到下一条未解决 outdated 评论（循环）；`S` / `Shift+Tab` 切到上一条；
  - `x` 把当前评论标记为 resolved（持久化，从 `!N` / `outdated` 计数中消失）；
  - `d` 删除当前评论，沿用二次确认（再按 `d` 确认，其他键取消）。
- **自动推进**：挂载、解决或删除成功后立即加载剩余的下一条未解决 outdated 评论；没有剩余时退出模式并提示；跳过不改变评论状态。
- 状态栏与页脚键位提示反映模式内的全部动作与当前评论序号；帮助页与 README 更新 `m` 模式说明。

## Capabilities

### Modified Capabilities

- `review-comments`: outdated 评论处理模式的上下文展示（底部信息卡）、跳过/解决/删除处置与自动推进下一条、退出条件。
- `terminal-ui`: 底部信息卡渲染与代码区高度保证、状态栏与页脚提示在 outdated 评论处理模式下的内容。

## Impact

- 代码：`internal/ui/comment.go`（模式状态、下一条/上一条推进、resolve/delete outdated、信息卡内容生成）、`internal/ui/diff.go`（`m` 进入模式、`viewDiff` 底部信息卡占位与渲染、模式键路由）、`internal/ui/layout.go`（状态栏提示）、`internal/ui/pagespec.go`（页脚键位提示）、`internal/ui/help.go`、对应测试与 `README.md`。
- 持久化：不改变评论存储格式与评论 ID；resolve/delete 复用现有持久化写入。
- 兼容性：不改变 active 评论的 `i`/`x`/`d`/`z`/`y`/`Y` 与 `r` 刷新行为；不改变 `m` 进入条件与目标行冲突规则；鼠标/虚线预挂载交互拆分到独立后续 change，不在本次范围。
