# Design

## Context

`internal/ui` 已有统一的页面声明（`pageSpec`）与模态解析（`activeModal()`/`pointerModal()`），但「返回」动作分散在各页面的 `Keys`/`updateXxx` 实现中：

- `treePage.Keys` 先调用 `backToRepoPickerKey(k)` 再处理 `filter`，导致 fromPicker 且有过滤时 `Esc` 跳过清过滤；`q` 分支直接 `tea.Quit`。
- `diffPage.Keys` 的 `esc` 先走 `backToRepoPickerKey(k)`，fromPicker 时跳过 tree；`q`/`h`/`left` 走 `closeDiff()`。
- `picker` 的 `q` 与 `esc` 均回 tree；`claude` 的 `esc`/`q`/`h`/`left` 均回上一页；`repo` 的 `esc`/`q` 退出。
- `help` 的 `esc`/`q`/`?` 关闭。

没有单一「返回一级」入口，所以语义在六处各自表达，无法保证阶梯一致。

## Goals / Non-Goals

**Goals:**
- 引入单一 `m.backKey(k)` 返回栈解析，`Esc` 与 `q` 走同一路径，按「输入/模式 → 覆盖层 → diff → tree → 仓库列表/退出」逐级返回。
- `h`/`←` 从页面返回职责中剥离，只保留结构导航。
- 过滤/搜索清除始终优先于返回（含 fromPicker 场景）。
- fromPicker 下 diff 先回 tree，再回仓库列表。
- 键位表、帮助、`--help`、README 同步删除旧返回别名。

**Non-Goals:**
- 不改变确认态、评论编辑器、outdated 模式的局部 `Esc` 语义（它们仍是各自模态的取消键，只被纳入返回阶梯的最上层）。
- 不处理文本输入模态统一（留在下一 change `unified-text-input`）；本 change 只调整已有过滤/搜索按 `Esc`/`q` 的阶梯顺序。
- 不改鼠标返回/退出的语义（无鼠标返回操作）。

## Decisions

### 1. 单一 `back()` 解析函数
在 `internal/ui/model.go` 或新文件 `back.go` 中新增：

```
func (m model) backStep() (tea.Model, tea.Cmd, bool)
```

优先级顺序（与现有分支等价行为合并）：
1. diff 搜索输入/查询非空：清搜索，留在 diff。
2. tree 过滤输入活跃或过滤非空：清过滤，留在 tree。
3. help 覆盖层：关闭 help。
4. pageDiff：`closeDiff()` → tree。
5. pagePicker：回 tree。
6. pageClaude：回上一页。
7. pageTree：`fromPicker` → `backToRepoPicker()`；否则 `tea.Quit`。
8. pageRepo：`tea.Quit`。

`Esc` 与 `q` 在 `handlePageKey` 中统一交给 `backStep()`，但文本输入态优先：`tree.filterMode` 先由 `treeFilterKey` 处理（`q` 是字符）；`diff.searchMode` 与 `picker.searching` 下 `q` 按可打印字符下传球籍页处理，`Esc` 由 `backStep` 清空输入。outdated 模式的 `updateReattachKey` 将 `q` 与 `esc` 同等处理（取消预挂载或退出模式）。确认态、编辑器、header 输入继续由各自模态优先消费。`diffPage.Keys`、`treePage.Keys`、`updatePicker`、`updateClaudePicker` 中不再重复 `esc`/`q`/`h`/`←` 分支。

备选：
- 每页继续自己处理，只修各处 bug —— 仍会有六个实现点，后续新增页面容易再次漂移，否决。
- 把所有键（含 `h/←`）收进表驱动 dispatch —— 属于后续 `keymap-driven-dispatch` change 的目标，本 change 先收敛返回语义，避免一次改动过大。

### 2. `h`/`←` 剥离返回
- `diffPage.Keys` 删除 `q`/`h`/`left` 的返回分支，返回只由 `backStep()` 处理。
- `claude` 的 `updateClaudePicker` 删除 `h`/`left`；`q` 保留为返回但统一由 `backStep()` 走（若 `handlePageKey` 拦截了 `q`；页面内 `updateClaudePicker` 不再处理 `esc`/`q`，只处理结构调整与 `r`/`enter`）。
- `picker`：`esc`/`q` 由 `backStep()` 处理（先清搜索再回 tree 的分支在 backStep 中完成）。
- `repo`：`esc`/`q` 由 `backStep()` 退出。

### 3. 键位表条目
- `tree-esc` 改为统一返回条目或新增 `back` 条目：Keys `esc q`，Long 说明逐级返回；删除 `tree-quit`、`picker-quit`、`diff-back` 中的 `h`/`←`，`claude-cancel` 删除 `h`/`←`。
- README 用 `UPDATE_README=1` 重生成。

## Risks / Trade-offs

- [既有测试断言 `q`/`h`/`left`/fromPicker 行为] → 更新对应测试（`review_fix_test.go` 的 `TestDiffEscFromPickerReturnsToList` 改为先回 tree、再按一次回仓库列表；`tree_filter_test.go` 增加 fromPicker + 过滤下 Esc 清过滤优先的用例）。
- [outdated 模式下的 `q` 语义] → 保持现状（outdated 模式 `updateReattachKey` 目前不处理 `q`，会落入普通页按键），本 change 为不改变模态内行为，保留该模式消费所有键、`q` 无操作；后续可在键位重估中统一。
- [确认态取消键] → `handleConfirmKey` 在 confirm 模态仍消费包括 `Esc`/`q` 在内的所有键；`backStep` 不会在此之前触发。

## Migration Plan

按仓库既有单分支流程：apply 后跑 `gofmt -l .`、`go vet ./...`、`go vet -tags preview ./...`、`go test ./...`，归档并 squash 合入 master，重建二进制。
