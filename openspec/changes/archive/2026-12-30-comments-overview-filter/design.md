# Design: comments-overview-filter

## Decisions

1. `internal/ui/comments_page.go`：
   - 新类型 `commentsStateFilter int`：`commentsFilterAll/Open/Resolved/Outdated/Unresolved`，`next(dir int)` 与 `label()`；`commentsState` 增加 `stateFilter commentsStateFilter`。
   - `commentsVisible()`：先按状态过滤（`commentRowStatus(row)`；`unresolved` 接受 `open` 与 `outdated`），再按 `/` 子串过滤。
   - 新方法 `commentsStateFilterKey(k string)`：`S` 反向、`s` 正向循环。
   - `clearCommentsFilter()`：清 `/` 查询；新 `clearCommentsStateFilter()` 复位 stateFilter。
   - `back.go` pageComments 分支：若 `/` 查询或输入态存在先清 `/`（保留 stateFilter），否则若有 stateFilter 清除它并留在页面，否则返回树页。
   - `pagespec.go` commentsPage：标题 `detail` 在状态非 all 时追加 ` · <label> only`；`Badge` 返回当前 `/` 过滤与 `state: <label>`（合并为 ` · ` 连接）；`Hint` 保持现有顺序不变（不加 `comments-state-filter`，避免窄终端截断末尾键帽）；状态过滤由徽标、标题、无匹配提示与帮助页体现。跳转时 `commentsOpenSelected` 重建 `commentsState` MUST 保留 `stateFilter`。
   - `viewComments()` 无匹配提示：有状态过滤时消息改为 `no comments match (state: <label>)`（存在查询时 `no comments match "<q>" (state: <label>)`）。
2. `internal/ui/keymap.go`：新增条目
   `{ID: "comments-state-filter", HelpSec: secComments, ReadmeSec: rmComments, Keys: "s S", ReadmeKeys: "`s` / `S`", Long: "cycle comment state filter: all / open / resolved / outdated / unresolved (S cycles backwards)", Usage: true, Ctx: ctxComments, Bindings: []keyBinding{bindKey(model.commentsStateFilterKey, "s", "S")}}`。
3. README keymap 块用 `UPDATE_README=1 go test ./internal/ui -run TestReadmeKeymapUpToDate` 重新生成；`## Comments overview` 正文补充状态过滤说明。
4. 测试：`internal/ui/comments_page_test.go` 新增覆盖。
