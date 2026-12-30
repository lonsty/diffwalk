# Proposal: 树页根行与页脚状态栏单 Builder 拼接

## Why

`BenchmarkTreeView` 每帧仍为树页根行（`treeRootLine` 多层 `+` 拼接、`fill`/`trimWidth` 再扫）与状态栏（`footerLineMode` 逐段 `fg`/`clip`/`fill`/`strings.Repeat` 再拼接）分配大量临时串。状态栏左侧徽章、中间提示与右侧尾部宽度都已知，适合在一个预分配 builder 中直接写入并按列宽截断/填充。

## What Changes

- `treeRootLine`：用一个预分配 `strings.Builder` 依次写项目名（bold body）、`/`（dim）、`repoBranchLabel`、`treeStatusSegments`，最后按 `width` 截断并补足空格；内容与旧实现逐字节一致，保留非 simple 宽度的 `vw` 截断路径与状态未知时的早退。
- `footerLineMode`：用一个 builder 写入徽章片段（含 `footerBadge` 前缀/标签/后缀与两侧空格）、中间段与右侧尾部，按与旧实现相同的宽度预算规则裁剪各段与填充；hover 模式的 `trimWidth` 与普通模式 `clip` 语义、徽章在窄屏先于尾部裁剪的顺序保持不变。
- 新增对照测试：以旧实现为参考，在多种宽度（1..200）、空/中/长提示与尾部、有无徽章、hover 开关、mono/深/浅主题下逐字节比较 `treeRootLine` 与 `footerLineMode`；并保留/新增 `BenchmarkTreeView` 与 `BenchmarkFooterLine` 对比。

## Assumptions

- 仅优化字符串构造，不改变任何布局、颜色或裁剪结果；现有 `footer_layout_test.go`、`chrome_test.go`、`empty_states_center_test.go` 与新参考测试验证。
