# Design

## Context

见 proposal.md - Why。`diffState` 的 18 个字段与 `searchState` 的 4 个字段目前直接声明在 `model` 上；diff 页模态条件 `m.cur == pageDiff && m.reattachID != "" && !m.showHelp` 在 `model.go` 出现 3 次，编辑器条件 `m.cur == pageDiff && m.editor.open` 出现 2 次，`pagespec.go` 的 Hint/Tail 又各自重排了 editor/search/outdated 的优先级。

## Goals / Non-Goals

**Goals:**
- diff 与 search 状态归属内嵌状态单元；模态优先级判断集中在一处（名称清晰的小函数）。
- 零行为变化、零测试改写（字段提升保持 `m.diffPath` 等选择器）。

**Non-Goals:**
- 不把 modal 抽象成接口或栈（后续 `thin-model-shell` 再决定是否页面声明化）。
- 不改动移动端/仓库选择器等非 diff 页面状态。

## Decisions

### 1. 嵌入 `diffState` 与 `searchState`

与 `commentState` 同样的字段提升方式。`clickCode` 参与 diff 双击判定，归入 `diffState`。

### 2. 统一模态判断助手

在 `pagespec.go` 或新文件 `modal.go` 定义：

```go
func (m model) diffEditorOpen() bool { return m.cur == pageDiff && m.editor.open }
func (m model) diffOutdatedActive() bool { return m.cur == pageDiff && m.reattachID != "" && !m.showHelp }
func (m model) diffSearching() bool { return m.cur == pageDiff && m.searchMode }
```

`dispatchKey`/`update(MouseMsg)`/`handleKey`/`statusBarText`/`diffPageSpec` 都通过这些助手判断，作为后续模态状态机的基础。

### 3. 反射约束测试

`TestModelDiffStateGrouped`：断言上述 diff/search 字段不在 `model` 直接字段中，而在 `diffState`/`searchState` 中。

## Risks / Trade-offs

- [字段提升后通过反射看不到顶层字段] → 测试按 `model` 的直接字段表检查，避免误判嵌入字段。
- [命名冲突] → 助手名带 `diff` 前缀避免与已有函数冲突。

## Migration Plan

1. 定义并嵌入 `diffState`/`searchState`，删除原字段；
2. 引入模态助手并替换重复条件；
3. 增加约束测试，跑全量检查；
4. 单 commit，可整体回滚。
