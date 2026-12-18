# Proposal

## Why

当前 diff 页评论编辑器固定在页面底部并压缩 diff 视口，编辑时选中的代码行容易被滚动到编辑区外，视线需要在行与底部输入框之间来回移动；评论卡片与编辑器使用的暗色 `CommentBg`（256 色中性深灰）与 delta tui 的 GitHub 评论底色相比缺少层次，在深色终端下难以和正文区分，在浅色终端下也与卡片框线不够统一。

## What Changes

- **评论编辑器内联跟随评论行**：编辑器不再停靠底部、不再压缩 diff 视口，而是作为内联框插入在目标代码行（折行行组最后一行）下方，与展开的评论卡片位置一致；打开已有评论编辑时编辑器替换该行的评论卡片，保存或取消后恢复卡片。编辑器随内容软换行自动增高（仍有上限），滚动时保证光标所在代码行与编辑器都可见。diff 页框架高度保持不变。
- **评论卡片与编辑器改用 delta 风格的按主题评论底色**：参考 delta tui 的 GitHub 评论配色，深色主题使用 `#161b22` 评论背景、浅色主题使用 `#f6f8fa` 评论背景，并配套调整评论边框、标题元信息、折叠标记、悬停底色与编辑器光标块配色（使用 24-bit true-color 序列）；评论卡片与编辑器共用同一套评论配色，折叠评论的代码行高亮保持不变。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `review-comments`: 评论编辑器从底部停靠改为内联显示在目标代码行下方；评论卡片与编辑器采用参考 delta 的按主题评论底色（深色 `#161b22` / 浅色 `#f6f8fa`）与配套边框/元信息/光标样式。
- `terminal-ui`: 打开评论编辑器的行为场景由“底部评论编辑器打开”改为“目标代码行下方的内联评论编辑器打开”，diff 视口不因编辑器收缩。

## Impact

- 代码：`internal/ui/diff.go`（`diffDisplay` 增加编辑器内联行；`rebuildDiffDisplay` 在目标行插入编辑器行并替换卡片；移除底部 `viewEditor`/`splitForEditor`，新增按行渲染的编辑器行渲染函数；评论卡片与编辑器改用主题评论色；`diffVisibleRows` 不再扣减编辑器高度）、`internal/ui/comment.go`（`editorHeight` 与内联编辑器的可见性/滚动联动；打开/取消/丢弃后重建显示列表）、`internal/ui/style.go`（`Theme` 评论配色改为十六进制 true-color 值并新增评论悬停/光标字段；`fg`/`bgc` 支持 `#rrggbb`）、`internal/ui/render.go`（`sgrBgOpen` 支持 true-color 背景）、`internal/ui/pagespec.go`（diff 页鼠标/悬停保持不变，编辑器打开时仍忽略鼠标事件）、`internal/ui/editor_test.go`、`internal/ui/comment_store_test.go`、`README.md`、`internal/ui/help.go`。
- 兼容性：无持久化格式变化；评论与编辑器外观随主题变化，不新增环境变量。
- 测试：内联编辑器在目标行下方渲染且替换已有卡片、随内容增长且框架高度不变、取消/保存后恢复卡片、滚动可见性、深/浅主题下评论卡片与编辑器背景分别使用 `#161b22`/`#f6f8fa` true-color 序列。
