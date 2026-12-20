# Design

## Context

`internal/ui/pagespec.go` 的 `treePage.Hint` 在空闲态拼出页脚提示，`tree-reviewed` 条目来自键位表单源（`HintKey: "Space"`, `Short: "reviewed"`），通过 `m.hintFor("tree-reviewed")` 渲染。`treePage.Hint` 已用 `m.hintDescFor("tree-show-hidden", show)` 按状态切换描述，同一模式可直接复用。`m.currentNode()`（`model.go:1209`）在光标越界时返回 nil。

## Goals / Non-Goals

- 目标：树页空闲页脚的 `Space` 描述反映当前行类型（文件 `reviewed` / 目录 `fold`）。
- 非目标：不改键位表 `Long`/`Bindings`、不改帮助页与 README、不改目录行 `Space` 行为、不改其他页脚段或提示优先级。

## Decisions

- 在 `treePage.Hint` 中计算 `spaceDesc := "reviewed"`；若 `cur := m.currentNode(); cur != nil && cur.IsDir`，取 `spaceDesc = "fold"`；然后使用 `m.hintDescFor("tree-reviewed", spaceDesc)`。
- 复用 `keymapByID["tree-reviewed"].HintKey`（`Space`），确保键帽来自单源表不断裂。
- 无新状态字段，无性能影响（`Hint` 每次渲染已调用，`currentNode` 为 O(1)）。

## Risks / Trade-offs

- `treePage.Hint` 在过滤输入态/header 输入态提前返回，不触发新分支；窄终端页脚裁剪逻辑由既有三段布局处理，仅描述长度变化（`reviewed` 8 字符、`fold` 4 字符），不会挤掉 badge/tail。
