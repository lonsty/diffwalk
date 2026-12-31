# Proposal: 新增评论总览页（树页 c 打开，列出当前范围全部评论并可跳转/操作）

## Why

TUI 现在只能在文件树和具体文件的 diff 里逐条发现评论：`} / {` 只在当前文件内移动，要找到"整个范围里还有哪些 open 评论、它们在哪些文件"必须逐文件打开或在树里用 `U` 切到 commented 过滤再逐个进入。成熟评审工具（GitHub PR 的 Conversation/Checks 页、Gerrit 的 Comments 列表、lazygit 的列表页模式）都提供一个聚合视图：一屏列出所有评论线程（文件、行号、状态、作者、摘要），选中后跳转到对应 diff 行，并能在列表上直接处理状态。

`diffwalk comment list` 已经有同样的数据模型（三类型状态、作者、正文前缀、按 path/line 排序），TUI 侧缺少对应的只读聚合页。

## What Changes

- 新增页面 `pageComments`（评论总览）及 `commentsState`：`openCommentsFromTree` 由树页新键 `C` 打开（`c` 已被 compare 占用）（`tree-comments` 键位，`ctxTree`），按 path/line/created 排序当前范围全部评论（含 open/resolved/outdated，状态按现有三类型规则推导）；空状态居中显示 `no comments`；`Esc`/`q` 返回树页（先清过滤）。
- 行渲染：`path:line  [status]  author: summary  (N messages)`，状态着色与现有树/diff 状态色一致（open 正文色、resolved 绿色、outdated 黄色），过长按宽度裁切；选中/悬停背景走既有 `highlightBg` + `lineBuilder` 单次构建；过滤时对 path 与 summary 用 `substringMatchSpans` 高亮匹配字符（复用轮 194 的 `writeMatchText`）。
- 键位（`ctxComments`，全部接入单一来源 keymap）：`↑↓/jk` 移动、`Ctrl+D/PgDn`、`Ctrl+U/PgUp` 半页、`g/G` 首尾、`/` 过滤（path/摘要/作者，大小写不敏感子串，Enter 保留、Esc 清空、树/仓库/Claude 过滤器同样的行内编辑键）、`Enter` 跳转到该评论所在文件的 diff 并定位到锚定行（通过 `openDiff` 后设置目标行号与待定位标记，`applyDiffLoaded` 落地时 `scrollToLine` 定位并展开折叠评论）、`x` 直接切换 resolved/reopened（复用 `toggleResolveCommentByID`）、`d` 删除（二次确认 `confirmDeleteComment`，复用 `deleteCommentByID`）、`y` 导出、`Y` 发到 Claude 会话、`?` 帮助。
- 页面框架接入：`underlyingPageSpec` 增加 `activePage` 兜底逻辑时保持 `pageSpec` 零分配预构建（`commentsPage`）；`backStep` 处理过滤清空与返回；`textInput.go` 增加 `inputCommentsFilter` 与 `applyCommentsFilterKey`；`modal.go` `pointerModal`/`activeModal` 复用现有；`syncAfter`/`clampViewports`/`WindowSizeMsg` 维护视口；鼠标：滚轮滚动、单击选中、双击跳转、悬停高亮。
- 键位单一来源：`keymap.go` 增加 `comments-move/half-down/half-up/goto/open/filter/resolve/delete/export/send/cancel` 等条目（`HelpSec` 新增 `comments` 段，README 新增总览键位表），`keymap_dispatch_test.go` 增加 `ctxComments` 键集，README 与 `commentUsage`/help 文案同步。

## Assumptions

- 总览页只展示当前范围（`rangeKey()` 对应 scope）的评论，不跨 scope；修改立即通过现有多进程安全 store 路径写库并刷新本页行（`rereadComments` 参与 `x`/`d` 与 `Enter` 跳转前）。
- 跳转定位：目标行由评论锚点（new 优先，否则 old）解析到 diff 渲染行；若该文件已不在变更集中给出 notice 并留在总览页；若锚点行在 diff 中不可见（例如纯上下文外）落到文件首行并提示。
