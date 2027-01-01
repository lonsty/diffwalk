# Design: 评论概览刷新与过滤覆盖回复

## 决策

- **`r` 触发完整 reload**：`commentsReload` 直接返回 `m.reloadCmd()`，与树页 `treeReload` 走同一异步路径（`reloadMsg` -> `applyReloadResult` + `applyReloadOutdated`）。由此概览页的 `r` 会重读文件列表、评论、outdated、quick picks 与基线，并维护 `reloading`（`pagespec` 的 `commentsPage.Status` 返回 `reloading…`，与树页一致）。
- **概览状态保留**：`reloadMsg` 处理里（`applyReloadOutdated` 之后）对 `m.cur == pageComments` 调用 `m.syncCommentsViewportKeepSelection(path, id)`：在 reload 前记录 `(path, id)`（在 `applyReloadResult` 之前快照），reload 完成后在 `commentsVisibleCached()` 中按 `path`+`id` 重定位光标，找不到时钳制到 `[0, len-1]`，并 `syncCommentsViewport()`；文本过滤、状态过滤与排序字段在 `commentsPage` 上不受 `applyReloadResult` 影响，自动保留。
- **过滤输入/确认/帮助隔离**：`applyCommentsFilterKey` 已有自己的分派（`dispatchContext` 只在非 filterMode 下走页面 key），而 `handleKey` 的模态优先级（confirm/help/editor）已拦截其它键；编辑器打开时 `dispatchKey` 走 editor 分支。`r` 的绑定只在 `ctxComments` 且非模态时可达，因此无需额外守卫；测试覆盖这些场景。
- **过滤匹配回复**：`commentRowMatchesTerms` 保持 AND 语义，每个词命中任一字段即可：路径、根消息摘要（`commentRowSummary`）、根作者，及 `row.c.Messages` 中每条消息的 `Body` 与 `Author`（全部 `strings.ToLower` 后 `strings.Contains`）。与 `RootText()` 一致，根消息已包含在 `Messages[0]`，摘要字段保留为兼容展示的高亮来源；空查询直接返回 true。过滤结果仍走 `commentsVisibleCached` 缓存，键（`visFilter`/`visState`/`visSort`/`visRev`）不新增字段，因为匹配函数是纯函数且 `m.comments` 变化会 bump rev。
- **高亮**：行渲染继续按路径/摘要/作者高亮现有字段；回复正文命中不额外渲染（概览行只显示根摘要），与现有显示预算一致。
- **提示**：`commentsPage.Hint` 在 `comments-move` 之后加入 `hint("comments-reload")`；badge 不变。`comments-reload` 的 `Long` 说明 `r` 重读评论与范围且保留过滤/排序/光标。
- **文档**：README `## Comments overview` 段落与 keymap 生成块同步（`UPDATE_README=1`）；`comments-filter` 的 `Long` 文案改为 path、text（root or replies）或 author；usage 无需改（无新 CLI 标志）。
- **测试**：新增 `internal/ui/comments_overview_reload_test.go`：
  - `r` 发出非 nil cmd 且 `m.reloading` 为 true，footer/Status 显示 `reloading…`；
  - 用真实 store 在 `r` 前外部写入评论/回复/解决，`runCmd` 后可见行反映外部变更、文本/状态过滤与排序保留、光标留在原路径+id（行仍在时），行被删时钳制；
  - `r` 在 filterMode 输入时作为普通字符进入过滤文本；`pendingConfirm` 或 `showHelp` 或编辑器打开时 `r` 不触发 reload；
  - `/` 能命中回复正文与回复作者（与 CLI `--text`/`--author` 一致），空白查询匹配全部，多词 AND 跨字段；
  - keymap `comments-reload` 存在且 README 块最新（`TestReadmeKeymapUpToDate` 由现有测试保障）。
