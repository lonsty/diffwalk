# Proposal

## Why

1. outdated 处理模式（`m`）下鼠标悬停移动（`MouseActionMotion`）在每次经过代码行时都会在 `handleReattachMouse` 开头调用 `rereadComments()`，即每个 motion 事件都查一遍 SQLite 并重建评论 map；开启 all-motion 时拖动鼠标会高频触发数据库读取，与悬停仅更新高亮的语义不符。
2. 仓库选择页保留过滤（`/` + Enter）后，页脚仍显示空闲态的 `⏎ open  Tab fold` 等提示，但过滤态下 `Tab`/`Space` 折叠是明确的 no-op（`repoFold` 直接返回）、`h`/`←` 不折叠目录、目录已在过滤视图中固定展开——提示与实际行为矛盾。

## What Changes

- `handleReattachMouse` 先处理 `MouseActionMotion`（仅更新 hoverRow，不触碰评论状态或数据库），其余事件（滚轮/点击按下）才执行 `rereadComments` 与评论校验。
- 仓库选择页过滤保留时（`p.filtering() && !p.filterMode`）页脚提示改为与过滤视图一致的提示：保留 `↑↓ move  ⏎ open  / filter  r rescan  ? help  q quit`，但去掉 `Tab fold` 误导性提示——具体为在过滤保留态显示 `↑↓ move  ⏎ open  / edit filter  Esc clear`（另有 `q quit`）。实现上为 `repoPickerPage.Hint` 增加过滤保留分支，使用已有键位条目（`repo-move`、`repo-open`、`repo-filter`、`filter-clear`、`repo-quit`）组合。
- 同步规格与测试。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `terminal-ui`: outdated 模式鼠标悬停不重读评论存储；仓库选择页过滤保留态页脚提示反映可用操作。
