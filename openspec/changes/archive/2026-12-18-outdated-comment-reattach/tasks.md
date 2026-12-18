# Tasks

## 1. 评论 ID、完整行原文与存储

- [x] 1.1 `internal/ui/comment.go`：`Comment` 增加 `ID string`（`json:"id"`）；`internal/ui/store.go` 评论存储改为 `rangeKey -> path -> id -> Comment` 并于 `storeFile` 增加 `NextCommentID int`（`json:"nextCommentId,omitempty"`）；`NewReviewStore` 读取时只保留 key 与 `Comment.ID` 匹配且形如 `c<数字>` 的条目，忽略丢弃旧格式；`NextCommentID` 为 0 时按已加载最大数字 ID+1 推导；`SaveComments` 保存前校验 ID 非空并持久化 `NextCommentID`。验证：`go test ./internal/ui -run 'TestComment.*Store|TestStore'` 通过，且旧格式 state.json 加载后评论为空、不崩溃。
- [x] 1.2 `internal/ui/comment.go`：新增 `newCommentID()`（分配 `c<NextCommentID>` 并递增，经 store 持久化）；`setComment` 按锚点查找当前文件已有评论，存在则保留其 ID 与 `Resolved` 并更新文本，不存在则分配新 ID；查找/删除/解决/折叠改用 ID 主键（`foldedComments` 键改为 `path::id`）；`m.comments` 改为 `map[path]map[id]Comment` 并更新全部调用点。验证：`go test ./internal/ui -run 'TestCommentAnchor|TestEditorInput|TestCommentCardFold'` 通过，新增/编辑评论 ID 稳定。
- [x] 1.3 `internal/ui/comment_meta.go`：新增 `parseRawDiffLineTexts(raw string) map[string]string` 解析原始 unified diff 的 `+`/`-`/上下文行，得到 `anchorKey -> 完整原始行文本`（去掉 diff 前缀与行尾 `\r`，保留 tab 与尾部空白）；`applyDiffLoaded` 构建并保存到 model（新增 `diffLineText` 字段，打开/关闭文件时清空），评论创建与重新挂载优先用它作为 `Quote`，回退 `diffMeta.quote`。验证：新增单测覆盖统一/并排/raw 输入下长行的完整原文不被截断，`go test ./internal/ui -run TestParseRawDiffLineTexts` 通过。

## 2. active/outdated 派生状态与读取

- [x] 2.1 `internal/git/git.go`：新增按 rev 读取单文件全部行的方法（如 `FileLines(rev, path string) ([]string, bool)`，rev 为空读 worktree），批量/带缓存读取源侧与目标侧；验证：`go test ./internal/git` 通过并覆盖 worktree 与 ref 两种读取。
- [x] 2.2 `internal/ui/comment.go`：新增派生状态集合 `outdatedComments map[path]map[id]bool` 与判定函数 `computeOutdated(repo, source, target, files, comments)`：文件不在当前 `m.files` → outdated；`New>0` 比较目标侧第 `New` 行与 `Quote`；`Old>0`（删除行）比较源侧第 `Old` 行；读失败/越界/不匹配 → outdated；精确比较（去行尾 `\r`）。`reload()`、`reloadCmd()`（`reloadMsg` 增加 `outdated` 字段）、diff 加载/刷新（`diffLoadedMsg` 增加 `outdated` 字段）带回归算结果；`m.comments` 缺失或测试构造时集合为空表示全部 active。验证：新增单测覆盖内容不变 active、改写/删除/移出 diff/文件缺失 outdated、内容恢复后重新加载恢复 active。
- [x] 2.3 `internal/ui/comment.go`：提供 `isOutdated(path, id)`、`outdatedUnresolvedCount()`、`fileOutdatedCount(path)`、`activeUnresolvedCount()`；`unresolvedCommentCount` 明确为 active 未解决并更新导出/发送/页脚/树页调用点；`commentOnLine`/`rebuildDiffDisplay`/`jumpComment`/`toggleCommentResolved`/`deleteCommentAtCursor`/`openCommentEditor` 只作用于 active 评论，outdated 不渲染卡片与折叠高亮。验证：`go test ./internal/ui -run 'TestComment'` 通过且新增断言 outdated 不显示卡片、不响应 `x`/`d`/`i`。

## 3. 发现与展示：树页 `!N`、页脚、状态栏提示

- [x] 3.1 `internal/ui/tree.go` / `internal/ui/comment.go`：文件树状态区在评论计数后以警告色（`theme.Modified`）追加 `!N`（`fileOutdatedCount`，仅未解决 outdated），并随评论 token 参与既有裁剪，不破坏顺序、对齐与行宽；无 outdated 时不显示。验证：`go test ./internal/ui -run TestTree` 新增断言含 active+outdated 文件显示 `!1`、无 outdated 不显示。
- [x] 3.2 `internal/ui/pagespec.go`：diff 页页脚在评论总数后显示未解决与 outdated 数量（如 `3 comments (2 unresolved, 1 outdated)`，仅有一项时只显示该项），无 outdated 与已解决时保持现有格式；`reload`/刷新前后比较派生状态，新增 active→outdated 时状态栏提示 `N comment(s) outdated · m reattach`。验证：`go test ./internal/ui -run 'TestCommentRowsAndFooterCount|TestReload'` 通过并断言页脚与提示文案。

## 4. `m` 重新挂载与 `r` 刷新

- [x] 4.1 `internal/ui/diff.go` / `internal/ui/model.go`：model 增加 `reattachID string`；diff 页 `m` 选择当前文件数字 ID 最小（最早创建）的未解决 outdated 评论进入重新挂载模式，状态栏/提示行显示评论 ID、摘要与操作提示；无 outdated 时提示且不进入；`Esc` 退出且不改变状态；切换文件/关闭 diff/打开编辑器等清零该状态。验证：新增单测断言进入条件、提示内容、`Esc` 保持不变。
- [x] 4.2 `internal/ui/diff.go`：重新挂载模式键路由拦截在 `updateDiff` 最前，只放行光标移动与 `enter`/`esc`，其他快捷键消费不触发页面操作/编辑器；`Enter` 要求当前行为可评论行，目标行已有其他评论（按锚点，含 outdated）时拒绝并留在模式，否则更新该评论 `Old/New`、`Quote` 为当前完整行原文、清除 outdated 标记、保留 ID/`Resolved`、持久化并退出模式，提示 `reattached cN to new M`（或 `old M`）。验证：新增单测覆盖成功重挂、目标行冲突、不可评论行、模式内 `i`/`x`/`d`/`y`/`Y`/`z` 隔离、`Esc`。
- [x] 4.3 `internal/ui/diff.go` / `internal/ui/pagespec.go`：diff 页新增 `r` 键调用现有 `loadCmd(m.diffPath)` 重新加载当前文件并重新判定评论状态（携带回 `outdated`），清理重挂/搜索/悬停瞬态；与编辑器/搜索输入态保持隔离。验证：`go test ./internal/ui -run TestDiffReload` 通过并断言 `r` 后内容与 outdated 状态更新。
- [x] 4.4 `internal/ui/help.go`：diff 节新增 `m`（reattach outdated comment）与 `r`（reload current file），说明 `!N` 与页脚 outdated 计数。验证：`go test ./internal/ui -run TestHelp` 通过。

## 5. 导出与发送只含 active 评论

- [x] 5.1 `internal/ui/comment.go`：`exportText` / `formatComments` 只输出 active 未解决评论并把评论 ID 写入标题，格式为 `### [c1] new:42 old:40`（缺一侧省略）；导出/发送提示说明跳过的 `resolved` 与 `outdated` 数量；无 active 未解决时若有 outdated 提示 `no active comments (K outdated)`，否则沿用 `no comments to export/send`，不写剪贴板/副本/连接会话；`openClaudePicker`/`sendToSelected` 复用同一过滤与计数。验证：更新并新增 `go test ./internal/ui -run 'TestFormatComments|TestExport|TestClaude'` 覆盖格式、跳过计数、仅 outdated 不发。
- [x] 5.2 `internal/ui/comment_export_test.go` / `comment_store_test.go`：更新现有导出、发送、页脚、树页、折叠/解决/删除相关测试夹具为按 ID 存储结构；补充完整行原文（含长行/并排）、outdated 不显示卡片与不参与 `x`/`d`/`i`、`!N`/页脚/状态栏提示、重新挂载全流程、`r` 刷新与 ID 稳定的测试。验证：`go test ./internal/ui` 全部通过。

## 6. 文档与集成验证

- [x] 6.1 `README.md`：更新评论锚点与 outdated 行为说明、`m` 重新挂载与 `r` 刷新键位、树页 `!N` 与页脚计数、导出示例（含 `### [c1] ...`）与跳过统计说明。验证：文档中的键位/格式与实际帮助页和导出输出一致。
- [x] 6.2 运行 `gofmt -l .`（无输出）、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...` 全部通过；用 `go run -tags preview .` 在样例仓库验证 active/outdated 展示、`m` 重新挂载、`r` 刷新与导出文本。验证：全部命令通过且预览行为符合 specs。
