# Proposal

## Why

规格「预挂载预览卡与模式提示」要求 outdated 评论处理模式在普通（未预挂载）状态下状态栏提示单击预挂载与双击一步挂载（场景「模式中鼠标提示」）。当前实现进入 `m` 后页脚只列出键帽式操作（`↑↓ move ⏎ attach } { x resolve d delete esc cancel`），没有任何鼠标操作提示；帮助页只在 `m` 的行内 Notes 中提及鼠标，用户进入模式后看不到可用的单击/双击操作。

## What Changes

- 在 outdated 模式普通态（非预挂载、无确认态）的键帽提示末尾追加一段暗色说明文字 `click pre-attach · double-click attach`（与现有键帽同一行、同样由页面声明提供）。预挂载态提示（`⏎ attach  esc cancel`）保持不变。
- 同步 `openspec/specs/terminal-ui/spec.md` 与测试（断言普通模式 hint 包含鼠标操作说明，且不破坏窄终端 badge/tail 保留）。
- 不改变任何键位与鼠标行为。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `terminal-ui`: outdated 模式普通态页脚提示补充单击预挂载与双击挂载说明。

## Impact

- `internal/ui/pagespec.go`: diff 页 `Hint` 的 `diffOutdatedActive` 分支追加鼠标说明文本。
- 测试：`internal/ui/footer_layout_test.go` 新增断言。
