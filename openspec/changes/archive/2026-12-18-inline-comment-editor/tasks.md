# Tasks

## 1. 主题评论配色与 true-color 支持

- [x] 1.1 `internal/ui/style.go`：`Theme` 评论字段改为/新增十六进制颜色：`CommentBg` dark `#161b22` / light `#f6f8fa`，`CommentBorder` dark `#388bfd` / light `#0550ae`（对齐 delta 0.24 `comment-decoration-style` box 边框色），`CommentMeta` dark `#79c0ff` / light `#0969da`，`CommentFold` dark `#8b949e` / light `#6e7781`，新增 `CommentFg`（dark `#e6edf3` / light `#1f2328`）、`CommentHoverBg`（dark `#21262d` / light `#eaeef2`）、`CommentCursorBg`（dark `#1f6feb` / light `#0969da`）、`CommentCursorFg`（`#ffffff`）；扩展 `fg`/`bgc` 支持 `#rrggbb`（输出 `38;2`/`48;2`），更新注释；验证 `go test ./internal/ui -run TestTheme` 通过。
- [x] 1.2 `internal/ui/render.go`：`sgrBgOpen` 支持 `#rrggbb` 背景（输出 `48;2;r;g;bm`），保持 256 色索引行为不变；补测试验证 hex 背景在 `applyBg` 生效且非法值仍返回空。验证 `go test ./internal/ui -run TestApplyBg` 通过。
- [x] 1.3 测试（`internal/ui/theme_test.go` / `editor_test.go`）：断言 dark 评论卡片正文与编辑器输入行包含 `\x1b[48;2;22;27;34m` 且填满到右边界，light 主题包含 `\x1b[48;2;246;248;250m`；验证 `go test ./internal/ui -run 'TestTheme|TestCommentCard|TestEditorBox'` 通过。

## 2. 评论卡片与编辑器使用新配色

- [x] 2.1 `internal/ui/diff.go`：`renderCommentCardRow` 与编辑器行渲染改用 `CommentFg`/`CommentBg`/`CommentBorder`/`CommentMeta`/`CommentFold`，悬停卡片使用 `CommentHoverBg`（不再用通用 `HoverBg`），编辑器光标单元格使用 `CommentCursorBg`+`CommentCursorFg`；避免手写 `48;5;` 硬编码；验证 `go test ./internal/ui -run TestCommentCard` 通过。
- [x] 2.2 `internal/ui/diff.go`：抽出卡片/编辑器共用的框线行渲染辅助（顶部标题行、正文行、底部边框、宽度填充到 `width`），确保标题行和正文行在深/浅主题下颜色一致且不因 hex 改变宽度计算；验证 `go test ./internal/ui -run TestBoxesAlign` 通过。
- [x] 2.3 测试（`internal/ui/editor_test.go`）：更新评论背景断言为 true-color 序列；新增悬停卡片使用 `CommentHoverBg` 而非 `HoverBg`、编辑器光标块使用 `CommentCursorBg`/`CommentCursorFg` 的断言；验证 `go test ./internal/ui -run TestCommentCard` 通过。

## 3. 编辑器内联显示在目标代码行下方

- [x] 3.1 `internal/ui/diff.go`：`diffDisplay` 增加内联编辑器行（`isEditor` / `cardRow` / `cardRows`）；`rebuildDiffDisplay` 在 `m.editor.open` 且代码行匹配编辑器锚点（old/new）的 `groupEnd` 行后插入 `editorHeight` 行并跳过该行评论卡片；新增 `renderEditorRow(d, width)` 按 `cardRow` 渲染 top/input/bottom 行（输入行用编辑器当前可见视觉行、块光标）；验证 `go test ./internal/ui -run TestEditorRendering` 通过。
- [x] 3.2 `internal/ui/diff.go` / `comment.go`：`viewDiff` 移除 `splitForEditor` 与底部 `viewEditor` 调用，`diffVisibleRows` 返回完整 `bodyHeight()`；`editorHeight` 改为内联框总行数上限基于 body 高度；`syncEditorScroll` 用 `editorHeight()-2`；编辑器打开/保存/取消/丢弃与每次编辑键后调用 `rebuildDiffDisplay` 并保证目标行与编辑器可见（新增/更新 `ensureEditorVisible` 或扩展 `ensureDiffCursorVisible`）；验证 `go test ./internal/ui -run TestEditor` 通过。
- [x] 3.3 测试（`internal/ui/editor_test.go` / `comment_store_test.go`）：新建评论时编辑器在目标行下方且非页面底部、已有评论编辑时替换卡片不重复显示、取消/二次确认丢弃后恢复卡片、长内容增高且框架高度不变、折行代码行编辑器只在组最后一行后出现一次、光标/目标行可见性；更新依赖底部停靠的旧断言（`TestEditorBoxCompleteBordersNoInternalHint`、`TestBoxesAlignWithPageEdges`、`TestEditorGrowsWithTextAndKeepsFrameHeight` 等）；验证 `go test ./internal/ui` 通过。
- [x] 3.4 文档与提示：`README.md`、`internal/ui/help.go` 等说明评论编辑器内联跟随目标代码行并提及按主题的评论底色；验证 `go test ./internal/ui -run TestHelp` 通过。

## 4. 集成验证

- [x] 4.1 运行 `gofmt -l .`（无输出）、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...` 全部通过。
- [x] 4.2 用 `go run -tags preview .` 在样例仓库渲染 diff：打开评论编辑器确认内联在目标行下方、评论卡片与编辑器背景为对应主题评论底色（`DW_RAW=1` 查看 ANSI），`openspec validate inline-comment-editor --strict` 通过。
