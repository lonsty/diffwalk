# Proposal: 评论概览的对齐与刷新（r 重读 + 过滤覆盖回复）

## 目标

补齐评论概览页与 CLIs 之间仍存在的三处体验差距，合并为一项改动：

1. **概览 `r` 刷新**：概览页目前没有任何刷新键，外部（CLI/agent）在范围、基线或文件变化后写入的评论、outdated 状态与基线推进只能靠离开再进入或 `C` 重开才能看到。增加 `r` 键：像树页的 `r` 一样重新执行完整的变更列表 reload（重新计算 files、评论、outdated、quick picks 与基线），保留概览的文本过滤、状态过滤、排序与选中行（按路径与 id 重定位，行不存在时钳制光标），并展示 reload 的结果/负载状态（footer 显示 `reloading…`，兼容已有的 `r` 语义）。在过滤输入、编辑器打开、删除确认、帮助浮层时 `r` 不触发 reload。
2. **概览文本过滤覆盖回复**：概览 `/` 过滤目前只匹配路径、根消息摘要与根作者。CLI 的 `--text` 与导出均匹配线程内所有消息（根与回复）。把概览过滤扩展为匹配路径、根消息、任意回复正文与任意消息作者，使 `/` 能按回复内容或回复者过滤线程，与 CLI `--text`/`--author` 语义一致；匹配高亮沿用现有字段高亮；空/空白查询仍匹配全部。
3. **概览 `r` 提示与键位文档**：keymap 新增 `comments-reload`（`r`，ctxComments，提示 `r`/`reload`），概述、帮助与 README keymap 同步；README 的 Comments overview 段落说明 `r` 与扩展后的过滤范围；completion 不变（无 CLI 标志变化）。

## 背景

成熟 review 工具（GitHub PR 文件视图、GitLab 讨论列表）允许在讨论列表上直接按回复内容搜索并刷新最新状态，而不必离开列表。diffwalk 的概览页有 `/` 过滤与 `s`/`o` 排序，但没有刷新键，且过滤只看根消息；外部 `diffwalk comment reply` 写入的回复文本在概览里无法被 `/` 搜到。

## 范围

- `internal/ui/keymap.go`：新增 `comments-reload`（Keys `r`，Ctx `ctxComments`，HintKey `r`，Short `reload`，Long 描述重读评论与范围），`comments-filter` 的 Long 改为提到回复。
- `internal/ui/comments_page.go`：
  - `commentsReload`：重置 transient，调用 `reloadCmd()`（与树页 `r` 相同的异步 reload 路径）；reload 结果落在 `reloadMsg` 处理里，概览页需要保持过滤/状态过滤/排序并把光标按路径+id 重定位；`commentsViewport`/`syncAfter` 在 `pageComments` 下按新的可见集合钳制光标并滚动。
  - `commentRowMatchesTerms`：在路径、根消息摘要、根作者之外，检查每条消息的正文与作者（不区分大小写，全部词 AND），避免把已折叠的重复字段计算遗漏；空查询原样返回 true。
  - `commentRowMatches` 保持签名，新增按消息匹配的 helper（供过滤与测试使用）。
  - `pagespec.go`：`commentsPage.Status` 在 `m.reloading` 时返回 `reloading…`（与树页一致），`Badge`/`Hint` 不变；`Hint` 中在合适位置加入 `r reload`（`comments-reload` hint）。
  - `reloadMsg` 处理中 `pageComments` 路径：重定位光标到之前的选中行（路径+id），保留文本/状态过滤与排序；若上一次选中的行已消失，钳制到新可见集合的末尾；`applyReloadOutdated` 之后保持概览选中稳定（通过已有的 `setCommentsViewportAfterReply` 语义或新 helper）。
- 文档：README `## Comments overview` 补充 `r` 与 `/` 匹配回复的说明；通过 `UPDATE_README=1` 刷新 keymap 块；`claude-plugin/README.md` 如提到概览键位则同步。
- 测试：新增 `internal/ui/comments_overview_reload_test.go`（`r` 触发 reload、保留过滤/排序/光标、`reloading…` 显示、过滤输入与确认/帮助时 `r` 不触发、过滤命中回复正文与回复作者、键位表/README 一致性），并更新受影响的现有测试文案。

## 非目标

- 不改 CLI 的过滤/排序/导出行为。
- 不新增概览页的其它键（`a`/`e`/`x`/`d` 行为保持不变）。
- 不改概览缓存失效模型（reload 已通过 `invalidateCommentsCache` 覆盖）。
- 不改 `r` 在树页/差异页/选择器页的既有语义。
