# Design

## Context

见 `proposal.md` 的 Why。`rebuildEditorDisplay` 当前顺序为 `rebuildDiffDisplay` → `syncEditorScroll` → `rebuildDiffDisplay` → `ensureDiffCursorVisible`。`syncEditorScroll` 通过 `editorBoxLayout` 读取编辑内容与宽度并更新 `m.editor.off`，不读取 `diffDisplay`；`rebuildDiffDisplay` 只依赖 `editorHeight()`（由文本和宽度决定的盒高，与 `off` 无关）与显示行数据。

## Goals / Non-Goals

**Goals:**

- 编辑器每次按键只重建一次 diff 显示列表，布局/滚动结果与之前一致。

**Non-Goals:**

- 不改编辑器的文本编辑、键位与渲染逻辑。
- 不优化其他调用 `rebuildDiffDisplay` 的路径。

## Decisions

- 决定：`rebuildEditorDisplay` 改为 `syncEditorScroll()` → `rebuildDiffDisplay()` → `ensureDiffCursorVisible(...)`。`syncEditorScroll` 不依赖显示列表，提前执行即可。
- 为回归测试在 `diffState` 增加 `diffDisplayRebuilds` 计数，`rebuildDiffDisplay` 开头自增；该字段不影响渲染。

## Risks / Trade-offs

- [未来布局函数引入对 diffDisplay 的依赖] → 当前经核对无依赖；测试覆盖编辑器高度、行数与滚动。

## Open Questions

（无）
