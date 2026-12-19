# Proposal

## Why

上一 change 把评论领域逻辑下沉到 `internal/comment`，但 UI 包内的评论相关状态与行为仍然平铺在 `model` 与 `comment.go`（~1780 行）中：评论存取、多行编辑器、outdated 处理模式、导出剪贴板、卡片渲染混在一处，且 `model` 直接持有 10 多个评论/编辑器/outdated 字段。加新功能时无法判断该改哪里，改一处也看不出影响范围。本 change 按 feature 聚合评论相关的状态、行为与视图。

## What Changes

- 状态分组：`model` 内嵌 `commentState`（`comments`、`outdatedComments`、`foldedComments`、`nextCommentID`、`clipOut`、`commentsDir`、`exported`）与 `outdatedState`（`reattachID`、`hasPreAttach`、`preAttachOld`、`preAttachNew`）；字段名通过提升保持不变，调用点与测试无需改写。编辑器保持独立值类型 `commentEditor`（已是深模块）。
- 按 feature 拆分 UI 文件（纯移动与分组，不改行为）：
  - `comment.go`：评论存取、查找、计数与折叠状态；
  - `comment_editor.go`：`commentEditor` 及其键处理、内联编辑器渲染、保存/取消；
  - `comment_outdated.go`：outdated 模式状态机、预挂载、信息卡/预览卡、键位与鼠标；
  - `comment_export.go`：导出剪贴板、`comments.md` 副本与发送文本；
  - `comment_card.go`：评论卡片/编辑器框/虚线框的行渲染与换行计算。
- 架构约束：评论 feature 的状态只能属于 `commentState`/`outdatedState`/`commentEditor`；后续新状态放入对应单元而不是继续平铺进 `model`。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `terminal-ui`: 补充界面代码组织约束（按 feature 聚合的状态、行为与视图单元，不改变任何用户可见行为）。

## Impact

- `internal/ui/model.go`：评论/outdated 字段收进嵌入的 `commentState`/`outdatedState`。
- `internal/ui/comment.go` 拆分为 `comment.go`、`comment_editor.go`、`comment_outdated.go`、`comment_export.go`、`comment_card.go`；`diff.go`/`pagespec.go` 中对应的评论渲染与鼠标处理器移入上述文件。
- 不改 CLI、键位、界面文案、持久化格式与用户可见行为。
