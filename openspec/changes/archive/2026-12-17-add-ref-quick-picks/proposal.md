# Proposal

## Why

审阅时最常比较的几组范围（最近若干提交、相对默认主干的未提交改动）每次都要打开 ref picker 逐列点选，重复且慢。用户需要一键（键盘或鼠标）直接切换到这些常用比较范围；快捷按钮并入文件树页的 header，其他页面保持相同 header 高度与 ref chips 不跳动。

## What Changes

- **并入 header 的三块布局**：header 单行分三块（页面信息、快捷按钮块、ref chips）；快捷按钮块只在文件树页显示，其他兼容 header 高度与 ref chips；仓库选择页右侧显示扫描摘要。
- **快捷栏三项**：固定键位与固定顺序，使用上标数字键帽（`¹ ² ³`）：
  - `¹` 默认基线（按现有自动识别顺序确定）到 working tree；基线不存在时隐藏。
  - `²` `HEAD~1` 到 working tree；历史不足时隐藏。
  - `³` 最近 `n` 个提交（`HEAD~n..HEAD`），`n` 默认 1，按 `³` 或点击后在该栏进入输入态，只收数字，`Enter` 应用，`Esc` 取消。
- **btop 风格快捷键视觉**：上标键帽为中性白色加粗，标签暗色；按钮之间固定间隔、不加背景块；激活项标签加粗白色不加下划线；悬停提亮标签；窄终端从右到左裁剪不换行。
- **tree 页触发**：数字键与点击只在文件树页生效并应用快捷项；其他页面不显示也不响应快捷项（通用的按页面声明 header/footer/快捷键设计留作独立 change）。
- **chip 语义保持**：设定具体提交的源端显示 `分支@短hash ~N`，目标端 `HEAD` 显示 `分支@短hash`（无 `~N`）；working tree 显示 `working tree`。
- **文档与帮助**：帮助页、`--help`、README 更新快捷栏与数字键说明。

## Capabilities

### New Capabilities

- `ref-quick-picks`: 文件树页 header 快捷按钮的按钮集合（3 项固定键位）、可用性与去重规则、`n` 输入态、tree 页触发与激活/悬停样式，以及设定后两端 ref 的解析语义。

### Modified Capabilities

- `terminal-ui`: 统一页面框架的 header 改为单行三块（页面信息、快捷按钮块、ref chips），快捷按钮块只在文件树页显示，其他页面与仓库选择页保持相同 header 高度。

## Impact

- 代码：`internal/ui/quickpick.go`（快捷项、输入态、渲染与命中区间）、`internal/ui/layout.go`（顶部区块与公共快捷栏）、`internal/ui/model.go`（路由、状态字段、前缀行数）、`internal/ui/mouse.go`（顶层快捷栏悬停/点击）、`internal/ui/viewport.go`（正文坐标偏移）、`internal/ui/tree.go` / `diff.go` / `picker.go` / `repo_picker.go`（共享框架）、`internal/ui/help.go`、`cmd/diffwalk/main.go`（usage）、`README.md`。
- 不新增外部依赖；不改变 ref picker 的双列选择器本身与比较模式语义。
- 测试：3 项快捷项集合/隐藏/去重、上标宽度与点击区间一致、`n` 输入态（默认/取消/越界）、tree 页触发与其他页面不响应、激活/悬停样式、窄屏回退顺序、树页与其他页面行号断言同步更新。
