# Design

## Context

`model.update` 的 `diffLoadedMsg` 错误分支（`internal/ui/model.go:972`）设置 `diffLines = []string{"diff failed: ..."}` 并清空 `diffMeta`/`diffDisplay`/`diffCodePos`/`diffHunks`。`viewDiff`（`diff.go:878`）在 `diffLoading == false` 时遍历 `diffLines`，非空所以 `empty=false`，然后从空 `diffDisplay` 循环 0 行并补空白行 → 页面全白，错误文本根本不被绘制。`diffPage.Status`（`pagespec.go:308`）只返回 `rendering…`。

## Goals / Non-Goals

- 目标：diff 加载失败时正文显示可见原因与重试提示，状态栏给出错误文案。
- 非目标：不改变正常加载/empty 文件（`no changes in this file`）路径；不新增重试自动机制。

## Decisions

- `diffState` 增加 `diffErr string`。`diffLoadedMsg` 错误分支：`m.diffErr = msg.err.Error()`，`m.diffLines = nil`（或保留单行用于非视图路径？`diffLines` 为空时 `viewDiff` 的 empty 分支会显示 no changes，故需要先判断 `diffErr`），仍清空 `diffMeta`/`diffDisplay`/`diffCodePos`/`diffHunks`，`m.diffLoading=false`。
- `viewDiff` 最前面：若 `m.diffErr != ""`（且不在 loading），用 `centerBlock` 展示 `diff failed: <diffErr>`（Deleted/错误色）、`m.diffDetail()+" · "+m.diffMode()`、`r retry · Esc back`，并直接返回（仍拼 bottom 信息卡逻辑可跳过——错误时无 outdated 模式数据，保持简单）。
- `applyDiffLoaded`、`diffReload`、`closeDiff` 清空 `diffErr`。
- `diffPage.Status`：`diffLoading` 优先 `rendering…`，否则 `diffErr != ""` 返回 `diff failed: <err>`（错误色 `Deleted`）。
- 测试：构造 `diffLoadedMsg{err: errors.New("boom")}` 更新模型后断言正文含 `diff failed: boom`、状态栏含相同文案、不显示 `no changes in this file`；`r` 清空错误并进入 loading。
