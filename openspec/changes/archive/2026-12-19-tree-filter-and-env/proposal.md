# Proposal

## Why

文件树页是变更集最大的列表，却没有像 diff 页（`/`）或 ref picker 那样的过滤入口；几百个文件时找某个文件只能翻页。审阅动线上也缺少「跳到下一个未审阅文件」的快捷方式——`J/K` 在 diff 页按文件序跳，但回到树里仍需手动找未审阅项。环境兼容方面，`NO_COLOR` 未处理（设置后界面与 delta 仍输出 ANSI）；`lipgloss` 全项目只为一次 `HasDarkBackground()` 引入顶层依赖；`internal/ui` 与 `internal/git` 各自保留了一组与 Go 1.21+ 内置 `min`/`max` 重叠的包装函数。

## What Changes

- 文件树页新增 `/` 过滤：输入即按路径（不区分大小写）过滤可见文件与目录，`Backspace` 删除、`Enter` 保留过滤、`Esc` 清除过滤；过滤态徽章显示 `filter <query>`，无匹配时正文显示说明；页面切换或重载时过滤保持/清理规则明确。新增键位表条目（页脚/帮助/`--help`/README 单一来源自动带出）。
- 文件树页新增 `u` 跳到下一个未审阅文件：从当前光标循环查找下一个未审阅文件行并移动光标+滚动；全部已审阅时给出临时提示。新增键位表条目。
- `NO_COLOR`：环境变量非空时启用单色主题（所有颜色字段为空，`fg`/`bgc` 输出纯文本）并在 diff 渲染后剥离渲染器的 ANSI 输出，界面与 diff 均无颜色；`DIFFWALK_THEME` 显式指定仍以 `NO_COLOR` 为准（NO_COLOR 优先）。
- 移除 `lipgloss` 直接依赖：`terminalIsDark` 改用已传递依赖的 `termenv.HasDarkBackground()`（行为一致），`go.mod` 中移除 lipgloss 行。
- 删除 `internal/ui/render.go` 与 `internal/git/git.go` 中的 `min`/`max` 包装函数，改用 Go 内置函数。

## Capabilities

### New Capabilities

### Modified Capabilities

- `terminal-ui`: 修改「文件树页面」要求——新增 `/` 过滤与 `u` 跳转到下一个未审阅文件的交互；修改「渲染性能约束」无需（已在前序 change 覆盖）。
- `adaptive-theme`: 新增「NO_COLOR 单色模式」要求：`NO_COLOR` 非空时界面与 diff 渲染器 MUST 不输出颜色，且优先于 `DIFFWALK_THEME`。
- `git-change-list` / `comment-domain` 等无需求变化。

## Impact

- `internal/ui/tree.go`、`internal/ui/changeListState`（过滤态字段：`filterMode`、`filter`）、`internal/ui/model.go`（`rebuild()` 过滤）、`internal/ui/keymap.go`（新键位）
- `internal/ui/style.go`（NO_COLOR 主题、`Options`、`terminalIsDark` 依赖替换）、`internal/ui/diff.go`（NO_COLOR 下剥离 ANSI）、`cmd/diffwalk/main.go`（`--help` 环境变量说明）
- `go.mod` / `go.sum`
- 测试：`internal/ui/tree_filter_test.go`（新增）、`internal/ui/theme_test.go`（NO_COLOR 用例），README keymap 块随 `UPDATE_README=1` 更新。
