# Design

## Context

`model.rebuild()`（`internal/ui/model.go:623`）根据 `showAll` 与 `filter` 过滤 `m.files` 后调用 `diff.BuildTree(visible)` 与 `diff.Annotate`。`BuildTree` 把每个新建目录节点设为 `Expanded: true`（`internal/diff/diff.go:69`）。因此 `applyTreeFilterKey`（输入/backspace）、`clearTreeFilter`、`treeLowAttention`、`applyReloadResult` 都会丢失折叠状态。`TreeNode.Path` 对目录是相对仓库根的目录路径，可在重建前后匹配。

## Goals / Non-Goals

- 目标：重建前后的目录折叠状态按目录路径保留。
- 非目标：不持久化折叠状态到磁盘（会话内保留即可）；不改 repo picker；不改变过滤时目录自动展开的匹配逻辑（过滤中匹配目录仍需展开显示匹配文件，重建后应把记录的折叠状态保留但过滤视图仍能看到匹配文件——见决策）。

## Decisions

- 在 `rebuild()` 开始遍历 `m.tree` 收集 `collapsed := map[string]bool{}`：仅记录 `n.IsDir && !n.Expanded` 的目录 `Path`（只记录折叠的，展开为默认）。
- 构建新树后遍历新树：若 `collapsed[n.Path]` 为真，则设 `n.Expanded = false`。
- 与过滤的交互：过滤状态下用户仍可折叠目录（`treeFold` 直接改节点 `Expanded`）；输入过滤字符重建时按路径保留该折叠状态，因此过滤中折叠不被“输入字符”重置。清除过滤后同样保留用户折叠过的目录。过滤新匹配的目录如果之前从未折叠则默认展开，匹配文件可见。
- 重新加载（`applyReloadResult`）调用 `rebuild()` 时目录已在旧树中折叠的保持折叠。

## Risks / Trade-offs

- 目录先被折叠、过滤查询不匹配其中文件时，该目录不在新树中（记录丢弃不造成问题）；清除过滤后目录重新出现，因 `rebuild` 先收集当前（已无该目录）的折叠状态 → 无法恢复。为覆盖这一点，`filterAnchor` 思路可扩展，但成本高。折中方案：折叠状态记录也保留在 `m.collapsedDirs map[string]bool`，在 `rebuild` 时合并：旧树遍历时把折叠目录加入集合，展开操作从集合删除，新树按集合设置。这样目录临时从过滤结果消失再回来后仍保持折叠。需要跟随 `treeFold`/`treeReviewed`/`treeOpen`/`treeBack`/`expandAll`/`handleTreeMouse` 的展开/折叠更新集合。成本可接受，行为最符合“记忆折叠状态”。
