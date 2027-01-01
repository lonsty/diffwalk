# Proposal: 评论概览 `e` 内联编辑根消息

## 目标

comments overview 页增加 `e` 键：对光标选中的线程打开内联编辑器（comment 模式，预填根消息正文，复用 diff 页 `i` 的编辑器：撤销/重做、Ctrl+O 外部编辑器、空文本删除、二次 Esc 确认放弃），保存时原地替换该线程根消息（保留 id、回复、解析状态），同时支持跨文件路径（概览行不一定在 diff 页当前文件）。`Enter` 保存后光标留在该线程并刷新计数。

## 背景

第 262 轮给概览加了 `a` 回复，diff 页已有 `i` 编辑根消息，但概览里要编辑根消息仍需先跳转 diff 页。列表内直接编辑是成熟 review 工具的常见能力，与回复/解决/删除闭环。

## 范围

- keymap 增加 `comments-edit`（`e`，ctxComments），README keymap 与帮助同步。
- `commentsEdit` 打开编辑器（mode editorComment，replyTo=comment id，path=row.path，预填根正文）。
- 保存路径：`saveEditor` 在概览页时按 `editor.path`/`replyTo` 调 `applyEditRootIn(path, c, body)`（从现有 `applyEditRoot` 泛化路径参数）；空文本走 `deleteCommentByID(path, id)`；线程已被外部删除时提示并不复活。
- 测试覆盖保存、清空删除、取消（未修改/已修改）、按键隔离、存储同步与跨文件编辑。
