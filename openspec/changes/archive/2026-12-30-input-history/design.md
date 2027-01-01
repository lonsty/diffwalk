# Design: 输入历史

## 决策

- `internal/ui/history.go`：`histBrowse{entries []string; idx int; draft string}`，`idx == len(entries)` 表示未回溯。`up(cur)`：若正在回溯且 `cur == entries[idx]` 则 `idx--`；否则当作新回溯（`draft=cur`，`idx=len(entries)-1`）。`down(cur)`：`idx++`，到末尾返回 `draft` 并结束回溯。`push(s)`：trim 后为空或与末条相同则不追加；超过 `histLimit=50` 丢弃最旧；push 后退出回溯。
- `model` 增加 `hist map[textInputKind]*histBrowse`（懒初始化）。`historyKind(kind)` 排除 `inputDiffJump`/`inputNone`。
- `applyTextInput(k)` 开头处理 `up`/`down`：取 `activeLineInput()` 调 hist.up/down，文本变化时 `li.set(next)`（光标移到末尾）并 `setPageLineInput(li, true)` 复用页面刷新；`enter` 时先 `push(li.text)` 再分发（各页 Enter 语义不变：diff 搜索保留 query、过滤输入聚焦离开等）。`esc` 不记录。
- 测试：直接测 `histBrowse` 单元；模型级用 `testModel`/`diffModelWithLines`/`overviewFilterModel` 验证：diff 搜索 Enter 提交后 Esc 清空、再次 `/` 按 Up 恢复上次查询并刷新 searchHits；连续两次查询 Up/Up、Down 回草稿；树过滤与评论过滤同样回溯并更新 rows/visible；`:` 行号输入先 Up 不改变输入；重复提交相同查询不产生重复项；第 51 条截断最旧；编辑后 Up 从编辑后的文本开新草稿。
