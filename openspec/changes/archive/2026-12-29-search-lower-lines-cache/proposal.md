# Proposal: 差异搜索复用预计算小写行

## Why

`refreshSearch`（`internal/ui/diff.go`）每次查询变化都对全部差异行执行 `strings.ToLower(pl)` 并 `strings.Contains`，再把每行转为 `[]rune` 做 span 匹配。搜索输入每敲一个字符都会遍历整个文件的纯文本行并线性分配小写字符串与 rune 切片；成熟工具（如 fzf、ripgrep 的 interactive 搜索引擎）会预先把可搜索文本规范化并在查询变化时只做匹配。

## What Changes

- 在差异加载（`applyDiffLoaded`）时一次性计算每行的小写 rune 表示并缓存（随 `diffPlain` 一起失效/清空）。
- `refreshSearch` 复用缓存的小写 rune 行做子串匹配与 span 计算，不再每查询每行 `ToLower` 和 `[]rune` 转换；命中集合与 span 结果与旧实现一致。
- 缓存缺失（测试直接构造 `diffPlain`）时按需构建并回填。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `diff-viewer`: 差异搜索复用逐行小写 rune 缓存，查询变化时不再重复转换整文件行，结果语义不变。
