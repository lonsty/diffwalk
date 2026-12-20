# Design

## Context

`internal/ui/model.go` 的 `case reloadMsg:` 在 `applyReloadResult` 之后检查 `m.diffShowing()`，直接 `loadCmdModeOpt(m.diffPath, m.diffOpened, false)`。`m.diffShowing()` 只要求 `cur == pageDiff && diffPath != ""`，未检查路径是否仍在新 `files` 中。文件离开后 `git diff -- path` 输出为空，`viewDiff` 的 empty 分支把它渲染成 `no changes in this file`，标题仍显示旧路径。

## Goals / Non-Goals

- 目标：文件离开变更集时关闭 diff、回到树页并提示。
- 非目标：不改 `diffReload`（diff 页 `r` 只刷新当前文件）与 `diffLoadedMsg` 的错误显示；不自动跳到相邻文件（没有明确的目标文件，回到树页由用户决定下一步）。

## Decisions

- 在 `reloadMsg` 中 `if m.diffShowing()` 内先判断 `m.fileAt(m.diffPath) == nil`：
  - 为 nil：记录 `path := m.diffPath`，调用 `m.closeDiff()`（清理 diff 状态、按树光标规则定位；文件已不在 rows 中所以光标保持原位），`m.setNotice(path + " is no longer in the change set")`，返回 `m, nil`。
  - 否则保持现有逻辑。
- `closeDiff` 同时清空 `diffLoading`、重载与搜索等临时状态，避免残留 loading 指示。

## Risks / Trade-offs

- `reloadMsg` 测试中有时构造合成的 `files` 为空（如 `model_test.go:137`、`status_test.go:52`）；这些用例都在树页（`cur != pageDiff`），不触发新分支。新增测试覆盖 diff 页场景。
