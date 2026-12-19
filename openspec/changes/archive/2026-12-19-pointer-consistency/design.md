# Design

## Context

现有双击检测（全部复制同一模式：`field == last && lastAt > 0 && now-lastAt < doubleClickMs`）：

- `pagespec.go` `handleTreeMouse`：`m.clickRow`/`m.lastClick`，命中行即双击打开 diff/折叠目录。
- `pagespec.go` `handlePickerMouse`：左列 `clickRow`+`clickCol==0`，右列 `clickRow`+`clickCol==1`。
- `pagespec.go` `handleDiffMouse`：`m.clickRow`/`m.lastClick`，命中行双击打开编辑器/切评论折叠；使用显示行 idx。
- `comment_outdated.go` `handleReattachMouse`：`m.clickCode`/`m.lastClick`，以 `d.codeIdx` 为 key。
- `repo_picker.go` `handleRepoMouse`：`p.clickRow`/`p.lastClk`。
- `claude_sessions.go` `handleClaudeMouse`：`s.clickRow`/`s.lastClk`。
- `quickpick.go` `handleQuickMouse`：`m.quickClickKey`/`m.quickClickAt`。
- 重置点：`resetTransient` 清 `quickClickKey/At`、`clickCode`；各页打开/关闭时清 `clickRow/lastClick`；`finishOutdatedAction`、`updateReattachKey` 清 `clickRow/lastClick/clickCode`。

## Goals / Non-Goals

**Goals:**
- 一处实现双击判定：`clickTracker`。
- 各页面的点击状态并入 tracker 字段，行为等价。
- 帮助文案与行为一致。

**Non-Goals:**
- 不改双击时间窗（400ms）或单击/双击各自动作。
- 不改滚轮、悬停、header chips 点击逻辑。
- 不改 help 覆盖层鼠标规则（仅滚轮）。

## Decisions

### 1. clickTracker
```go
type clickTracker struct {
	key int
	at  int64 // unix milliseconds; 0 = none
}

// hit reports whether key repeats within the double-click window and resets
// the tracker in that case; otherwise records key/now and returns false.
func (t *clickTracker) hit(key int, now int64) bool {
	if t.at > 0 && t.key == key && now-t.at < doubleClickMs {
		t.key, t.at = 0, 0
		return true
	}
	t.key, t.at = key, now
	return false
}

func (t *clickTracker) reset() { t.key, t.at = 0, 0 }
```
`now` 由调用方传入（测试可注入；生产用 `time.Now().UnixMilli()`）。使用 `< doubleClickMs` 与现有 `< doubleClickMs*time.Millisecond` 等价（ms 整数）。

### 2. 状态归属
- `inputState`：`clickRow int`/`clickCol int`/`lastClick int64` → 合并为 `listClick clickTracker`；picker 需要区分列，key 用 `row*2+col`（`row` 非负，`-1` 表示无行）；`quickClickKey`/`quickClickAt` → `quickClick clickTracker`。
- `diffState.clickCode` 保留（它是跨 rebuild 的稳定 key，用于 outdated 模式双击目标），但配一个 `codeClick clickTracker` 替代 `clickRow/lastClick` 在该路径的使用？实际上 outdated/diff 共用 `listClick`（`clickRow` 对应显示行 idx），而 `clickCode` 仅作为 `handleReattachMouse` 的 key；让 `handleReattachMouse` 也直接用 `listClick` 以 `d.codeIdx` 为 key 会与 diff 路径的行 idx key 冲突——但同一时刻只处于一种路径（outdated 模态拦截），且进入 outdated 时重置。采用 `listClick` 以 `d.codeIdx` 作为 key 并删除 `clickCode` 字段。

  注意：现有 `handleReattachMouse` 用 `clickCode == d.codeIdx`，双击后把 `clickCode=-1, clickRow=-1, lastClick=0`；改用 `listClick.hit(d.codeIdx, now)` 等价，且 `resetTransient` 里一次 `listClick.reset()` 即清零，`reattach_mouse_test.go` 对 `clickRow/lastClick/clickCode` 的断言改为对 tracker 的断言。

- `pickerState`：删除 `clickRow`（picker 的点击跟踪用 `m.listClick` 以 `row*2+col` 为 key，picker 与 tree/diff 不同页同时不会活跃；打开 picker 时 `resetTransient` 已清）。
- `repoPickerState`：删除 `clickRow`/`lastClk`，用 `m.listClick` 以 `row` 为 key。
- `claudeState`：删除 `clickRow`/`lastClk`，用 `m.listClick` 以 `row` 为 key。

### 3. 页面切换/模态重置
- `resetTransient` 清 `listClick` 与 `quickClick`。
- `openDiff`/`closeDiff`/`openPicker`/`openClaudePicker`/`openRepo` 等已有 resetTransient 或显式清零的调用改由 `resetTransient` 统一（检查现状后补齐）。

### 4. 文案
`keymap.go` `mouse-click` Long：`select a row; click it again to open the diff or fold the directory` → `select a row; double-click it to open the diff or fold the directory`（与帮助/README 同步，重新生成 README）。

## Risks / Trade-offs

- [测试直接读写 `clickRow`/`lastClick`/`clickCode`] → 更新 `editor_test.go`、`reattach_mouse_test.go`、`feature_units_test.go` 断言；`TestModelIsThinShell` 的 `inputState` 字段列表同步。
- [picker 用 `row*2+col` 编码] → row 0..n，col 0/1，无碰撞；`row<0` 不进入 hit。

## Migration Plan

apply 后全量测试/vet；`UPDATE_README=1` 重生成 README；归档并 squash 合入 master。
