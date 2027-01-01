# Design: 概览回复编辑器

- 复用 `m.editor` 与 `editorReply` 模式，新增字段 `backTo page`（或使用 `m.cur` 判断）以让 `saveEditor` 知道当前页；`saveEditor` 的 `m.rebuildDiffDisplay`/`ensureDiffCursorVisible` 仅在 `m.cur == pageDiff` 时调用。
- `addReply` 目前按 `m.diffPath` 查线程；改为新 helper `addReplyIn(path, id, body)`，`addReply` 委托给 `addReplyIn(m.diffPath, ...)`，概览用 `addReplyIn(row.path, row.c.ID, body)`。
- 模态：`diffEditorOpen()` 改为 `m.editor.open` 且当前页是 diff 或 comments（`editorOpenOnPage()`），影响 `activeModal`、`dispatchKey`、mouse。
- 渲染：`viewComments` 在正文行末尾/下方追加编辑器盒体：复用 `editorBoxLayout`（它只依赖 `m.editor` 与宽度，不依赖 diff 数据），新增 `renderEditorRows(width, lay)` 直接产出边框/历史/输入行，diff 页原 `renderEditorRowLayout` 保持不动。
- 概览保存后 `addReplyIn` 已 `rereadComments` + 缓存失效；`saveEditor` 之后调用 `syncCommentsViewport` 保持光标。
