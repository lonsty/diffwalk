# Design

- `commentsEdit(k)`: 取选中行 → `rereadComments()` → `commentByID(row.path,row.c.ID)`；缺失则提示并 `syncCommentsViewport`；否则安装 `editor{open:true, mode:editorComment, replyTo:c.ID, path:row.path, old:c.Old, new:c.New, quote:c.Quote}`，`setText(c.RootText())`，`syncCommentsViewport()`，`disableMouseCmd()`。
- `saveEditor`: 当 `m.cur == pageComments` 时：
  - `mode == editorReply`：已有 `addReplyIn(path, replyTo, body)`。
  - `mode == editorComment`：`body == ""` 则 `deleteCommentByID(path, replyTo)`；否则 `applyEditRootIn(path, id, body)`（`rereadComments` → lookup → store.UpdateRoot → 内存更新 → 失效缓存，保留 Resolved 等字段）；成功提示 `edited <id>`；线程不存在提示 `comment not found` 且不复活。
  - 关闭编辑器、`setCommentsViewportAfterReply(path, replyTo)`。
- `applyEditRoot`（diff 页）委托 `applyEditRootIn(m.diffPath, prev.ID, body)`；保持 diff 行为不变（含旧 `prev` 逻辑：更新字段取 store 返回值或保留原值）。
- `m.editorBoxLayout` 与 `renderEditorRows` 已支持 comment 模式（无历史）。
- 标题段与提示已随 `m.editor.open` 切换（执行者/编辑徽标、编辑器提示）。
