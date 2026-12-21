# Proposal

## Why

空屏提示词（空状态说明）分散在各页面，呈现方式不一致：

- 仓库选择页、Claude 会话页的说明块固定在正文首行左对齐开始，只做水平居中，不做垂直居中，且注释明确要求“从正文第 0 行开始”。
- ref picker 的两个空列提示带前导空格、靠顶部左对齐显示（`no branches`、`no commits`、`no match`）。
- 帮助页键位搜索无匹配说明固定在顶部左对齐。
- diff 页居中块使用 `diffWidth()`（最小 40 列）而不是终端实际宽度；窄终端下按 40 列计算的缩进会被 `scaffold` 裁掉，视觉上不居中。
- 文件树空状态在根行下方的剩余区域垂直居中，和其它页面的规则不统一。

成熟终端应用（如 lazygit、btop）的空状态提示通常在内容区域居中展示。统一后视觉更整洁，也避免窄终端错位。

## What Changes

- 新增统一空状态居中规则：各页空状态说明块在所属正文区域（ref picker 为所属列区域）内水平与垂直居中展示。
- 涉及页面与状态：
  - 文件树：无变更、仅低关注文件、路径过滤无匹配（在仓库根行下方剩余正文区域居中）。
  - diff：本文件无变更；diff 加载失败（错误块同样居中，宽度改用终端可见宽度）。
  - ref picker：分支列无匹配/无分支、提交列无提交（在各自列内居中，去掉前导空格）。
  - 仓库选择页：无仓库、过滤无匹配（正文区域居中）。
  - Claude 会话页：无运行中会话（正文区域居中）。
  - 帮助页：键位搜索无匹配说明（正文区域居中）。
- 更新受影响的规格和测试断言（原先“空态位于正文首行”的约束改为“居中”）。
- 不改变任何键位、文案内容、滚动或交互行为。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `terminal-ui`: 新增“空状态说明统一居中展示”要求；调整“正文不重复 header 信息”中空态位置描述。
- `claude-session-send`: 调整会话选择器页面空态说明位置描述（居中显示）。

## Impact

- `internal/ui/layout.go`: 复用/扩展 `centerBlock` 作为统一居中 helper。
- `internal/ui/tree.go`、`diff.go`、`picker.go`、`repo_picker.go`、`claude_sessions.go`、`help.go`: 空态渲染改用统一居中逻辑，diff 使用 `m.width` 计算居中宽度。
- 测试：更新 `internal/ui/chrome_test.go` 中空态首行断言，新增跨页面居中回归测试。
- README 如有必要补充一句统一居中说明。
