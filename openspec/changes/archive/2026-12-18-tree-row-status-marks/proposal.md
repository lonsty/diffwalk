# Proposal

## Why

文件树为已审阅文件增加了左侧固定的 `✓ ` 标记列，但该列对目录与所有未审阅文件也输出两个空格，导致每个树节点（尤其目录行）在分支线之后多出两列空白，tree 结构不紧凑；而文件状态字母（`A`/`M`/`D`）、低关注、已审阅、评论数量等状态分散在行首、行中与行尾，缺少统一的位置与样式约定。

## What Changes

- **移除左侧标记列**：去掉 `renderRow` 中所有行共享的 `✓ `/空格前缀列，树行紧跟分支线与对齐的节点图标；已审阅不再占用行首列。
- **统一状态区（右侧元数据）**：文件行右侧改为“状态徽标 + 差异统计”的固定顺序与对齐方式，统一承载：已审阅标记（`✓`）、未解决/全部评论数量（如评论图标 + 数字或 `N` 计数）、低关注（`a` 显示时暗色行文本已有区分，可选择保留暗色与 `low` 标记）、变更状态字母与增删统计；同类状态用统一格式（符号 + 数字、统一颜色语义：已审阅 `Reviewed`、评论 `CommentMeta`/`CommentFold`、低关注 `LowAttention`），避免新增多个分散列。
- **目录行**：目录行右侧保持 `reviewed/total` 计数，不显示文件级状态徽标；目录与文件的行首结构一致（无额外空列），整棵树更紧凑。
- **行宽与鼠标映射**：每行仍固定宽度、选中/悬停背景仍铺满；移除前缀列后鼠标行映射、视口、树宽度测试同步更新。
- **文档/测试**：更新 README 的已审阅说明与相关测试（`chrome_test.go` 等），新增状态区格式与对齐测试。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `terminal-ui`: 文件树页面移除左侧固定 `✓` 标记列，节点紧贴分支线；已审阅、评论数量等文件状态统一到行尾右侧状态区并与差异统计对齐，行宽与鼠标映射保持稳定。

## Impact

- `internal/ui/tree.go`：`renderRow` 去掉 `✓ `/空格前缀列；新增右侧状态区渲染（已审阅 `✓`、评论数、状态统计的统一格式化与对齐）。
- `internal/ui/model.go` / `internal/ui/comment.go`：按文件统计评论数（未解决/总数）供树行使用；主题 token 复用 `Reviewed`、`CommentMeta`/`CommentFold`、`LowAttention`。
- `internal/ui/chrome_test.go`、`internal/ui/hover_test.go`、`internal/ui/viewport_test.go` 等：更新标记列/行宽/鼠标映射相关断言；新增状态区测试。
- `README.md`：已审阅与状态区说明更新。
- OpenSpec delta：`terminal-ui`。
