# Design

## 状态

```go
type commentRow struct {
    path string
    c    Comment
}

type commentsState struct {
    cursor, offset int
    filterMode     bool
    filter         string
    filterCursor   int
    hoverRow       int
    click          clickTracker
    // jumpPath/jumpLine carry the target of an Enter jump until the diff load lands.
    jumpPath string
    jumpLine int
    jumpSet  bool
}
```

- `commentsVisible()`：按 `filter`（path、root 正文、作者，大小写不敏感子串）过滤 `commentRows()` 的有序列表。
- `commentRows()`：遍历 `m.comments` 按 path 字典序、new/old 行号、created 时间、id 排序（与 CLI list 的 `cliSortKey` path 顺序一致；复用 `comment.LocationShort` 生成行号文本）。
- 状态分类复用 `commentStatusType` 的 UI 等价：`outdated`（`m.isOutdated`）> `resolved` > `open`。

## 键位与页面接入

- `keymap.go`：新增 `secComments = "comments"`、`rmComments = "Comments"` 与 `ctxComments`；条目全部设 `Ctx: ctxComments, Bindings: bindKey(model.commentsXxx, ...)`。`backStep` 增加 `case pageComments:`（过滤保留时清过滤，否则返回 `pageTree`）。`dispatchContext` 自动通过 `keyDispatch[ctxComments]`。
- `pagespec.go`：`var commentsPage pageSpec`（`TitleSegs` 显示 `comments · N comment(s)`，过滤时附 `X of Y`；`Right` 复用 `headerChips`，`Chips: true`；`Badge` 显示 `filter ...`；`Hint` 显示默认或过滤输入态提示；`Tail` 显示 `cursor/total · rows a-b`；`View` 调 `viewComments()`；`Keys` 调 `updateComments(k)`；`Hover`/`Mouse` 调 `hoverCommentsAt`/`handleCommentsMouse`）。
- `model.go`：`page` 枚举追加 `pageComments`；`model` 字段 `commentsPage commentsState`；`underlyingPageSpec` 增 `case pageComments: return commentsPage`；`syncAfter`/`clampViewports`/`WindowSizeMsg` 调用 `syncCommentsViewport()`；`Update` 里 `diffLoadedMsg` 后若 `m.commentsPage.jumpSet && jumpPath == msg.path` 则 `scrollToLine` 定位并把 `jumpSet=false`。
- `textinput.go`：`inputCommentsFilter` 加入 `textInputKind`、`activeLineInput`、`setPageLineInput`、`applyTextInput` 分派；`applyCommentsFilterKey`（esc 清过滤、enter 关输入保留查询、其余行内编辑）。
- 跳转：`openCommentsJump(row)`：`m.rereadComments()` 后找到 `m.fileAt(path)`；若 nil → notice `<path> is no longer in the change set`；否则 `m.commentsPage.jumpPath/jumpLine/jumpSet` 记录，调用 `m.openDiff(node)`（树中对应节点：从 `m.tree` 按路径查；找不到时用 `m.rows` 里同 path 的文件节点，仍找不到构造临时 `&diff.TreeNode{Path:path, File:m.fileAt(path)}`），返回 `pageComments → pageDiff`；`applyDiffLoaded` 尾部（或 `diffLoadedMsg` 分支）在 `jumpSet` 且匹配 path 时以 `lineAnchorIndex(mt, row)` 找到第一个匹配锚点的非 continuation 行索引调用 `scrollToLine(idx)`，展开该评论折叠（`unfoldCommentAt`），并清除 `jumpSet`。
- 操作：`x` → `toggleResolveCommentByID(row.path, row.c.ID)` + notice（resolved/reopened；失败或不支持时既有 `no comment on this line` 不触发，改为 `comment not found`）；`d` → `pendingConfirm = confirmDeleteComment` 并在 `handleConfirmKey` 的 `confirmDeleteComment` 分支根据 `m.cur == pageComments` 调用 `deleteCommentByID(commentsState.pendingPath, id)`（新增 `pendingPath/pendingID` 字段保存目标，避免依赖游标在确认期间被移动），随后刷新本页行与 notice；`y` → `m.exportComments()`（已有跨页逻辑使用 `exportableComments`）；`Y` → `m.openClaudePicker()`（`prevPage` 已是 `pageComments`）。
- 渲染：`renderCommentRow(row, selected, hovered, width)` 使用 `lineBuilder` 单次构建 + `highlightBg`，格式：
  ` path:line  status  author: summary  (N messages)`，其中 `path` 用 `m.theme.Body`，行号与作者 `Dim`，摘要按词裁切到剩余宽度，状态色：open `m.theme.Body`、resolved `m.theme.Reviewed`、outdated `m.theme.Modified`（与树一致），过滤高亮用 `writeMatchText` + `substringMatchSpans`。
- `viewComments()`：空列表 → 居中 `no comments` / 过滤无匹配 `no comments match "<q>"`；否则从 `top` 渲染可见行并补空行到 `bodyH`，`scaffoldLinesBounded`。

## 测试

- `internal/ui/comments_page_test.go`：打开/空态/排序/过滤（含匹配高亮不破坏字节宽度）、移动/半页/首尾、Enter 跳转（真实 reload/applyDiffLoaded 后 `diffPath` 与 `diffCur` 位于锚定行、折叠评论展开）、x 切换 resolved、d 二次确认删除、Esc 返回与过滤清空、鼠标点击/双击/滚轮/悬停、键位表/文档一致性（现有 keymap_single_source / hint_builder / keymap_dispatch 测试更新 ctxComments）。
