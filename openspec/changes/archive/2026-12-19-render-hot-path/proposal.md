# Proposal

## Why

性能 profile 与代码事实显示几条可量化的浪费：`renderRow` 每行多次调用 `vw()`（`ansi.StringWidth` → uniseg 字宽计算，占树视图 profile 的 37%）；`pageSpec()` 每次调用都重新构造页面声明结构体（`View`、`scaffold`、`statusBarText`、鼠标悬停/点击等 15 处调用，每帧多次）；拖拽窗口时每个 `WindowSizeMsg` 都立刻起一个 `delta` 子进程重渲染；`reload()` 与 `reloadCmd()` 是同一加载管道的两份拷贝，改指纹/审阅逻辑要改两处；`reloadMsg` 处理中刚算完 outdated 又立刻调用的 `loadCmdMode` 再算一次。

## What Changes

- 页面声明改为包级预构造值（`var treePage = pageSpec{...}`），`pageSpec()` 返回这些值而不是每次新建结构体字面量；帮助覆盖层仍从底层声明组合。
- 为 `vw()` 增加纯 ASCII + 本项目自产 SGR 的快速路径（复用 `widthOf`），非 ASCII 仍走 `ansi.StringWidth`，所有既有宽度行为不变。
- 窗口尺寸变化触发的 diff 重渲染防抖：连续 `WindowSizeMsg` 只触发一次 `delta` 重渲染（最后一次尺寸），旧代际的延迟消息被丢弃。
- 提取 `reload()` 与 `reloadCmd()` 共享的加载管道为纯函数 `performReload`，同步/异步入口共用，避免两份逻辑漂移。
- reload 落地后对正在显示的 diff 重新加载时，复用刚计算的 outdated 结果，不再重复执行一次 `ComputeOutdated`（避免对每个有评论的文件重复 `git show`）。
- 行为与既有键位、文案、布局不变。

## Capabilities

### New Capabilities

### Modified Capabilities

- `diff-viewer`: 修改「异步 diff 加载与渲染」：连续终端尺寸变化 MUST 合并为一次重新渲染（防抖），尺寸变化期间界面保持响应。
- `terminal-ui`: 修改「渲染性能约束」：新增重新加载管道去重约束——同一轮 reload/diff 重新加载 MUST NOT 重复执行同一加载管道或重复计算 outdated 状态。

## Impact

- `internal/ui/pagespec.go`（包级预构建声明）
- `internal/ui/style.go`（`vw` ASCII 快速路径）
- `internal/ui/model.go`（`performReload`、`reload`/`reloadCmd` 去重、窗口缩放防抖）
- `internal/ui/diff.go`（`rerenderCmd` 与防抖消息、outdated 复用开关）
- 测试：`internal/ui/render_hot_path_test.go`（新增，含缩放防抖、加载管道去重、`vw` 与 `widthOf` 一致性），既有测试保持通过。
