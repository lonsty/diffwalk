# Proposal: 列表过滤/搜索时高亮行内匹配字符

## Why

树路径过滤、仓库选择器过滤、Claude 会话过滤和 ref picker 分支搜索都会缩小列表，但结果行本身不显示查询命中在哪个片段，用户需要自己找。成熟工具（fzf、yazi、lazygit、telescope）在过滤结果中把命中的字符用强调色加粗标出。四个列表页的过滤语义各不相同（三个大小写不敏感子串、ref picker 为模糊有序匹配），匹配位置需要分别按各自语义计算，但高亮呈现统一。

## What Changes

- 新增 `internal/ui/filter_highlight.go`：`substringMatchSpans(s, query)` 计算大小写不敏感子串的全部非重叠 rune 区间；`fuzzyMatchSpans(s, query)` 按 `fuzzyScore` 的顺序匹配返回命中的 rune 区间（连续命中的合并为一段）；查询为空或无命中返回 nil。小写转换改变 rune 数量（罕见 Unicode）时回退不匹配，避免错位。
- `lineBuilder` 增加 `writeMatchText(baseColor, matchColor, text, spans)`：无 spans 时与原 `addColored` 字节一致；有 spans 时命中片段用 `matchColor` 加粗，其余保持 `baseColor`。
- 四个列表行渲染接入：文件树 `buildRow`（目录名与文件名，查询为 `m.filter`）、仓库选择器 `renderRepoRow`（仓库名，查询为 `m.rps.filter`）、Claude 会话 `renderClaudeRow`（显示名与缩短后的 CWD，查询为裁剪后的 `m.claudePage.filter`）、ref picker `pickerBranchRow`（分支名按模糊匹配位置，远程前缀的斜体/淡色保持，命中片段强调色加粗）。
- 高亮不改变任何可见文本与列宽：`stripANSI` 后与未高亮完全一致；参考字节测试在过滤态改为比较剥离 ANSI 的文本，过滤为空时保持逐字节一致。README 的过滤/搜索说明与 `terminal-ui` spec 同步。

## Assumptions

- 只高亮当前显示的行内文本（文件名/目录名/仓库名/会话名与 CWD/分支名），不对未显示的路径片段做额外渲染。
- 使用主题 `Accent` 加粗作为命中色，与选中/悬停背景的 `lineBuilder` 背景剥离机制兼容，不影响 mono 主题（无颜色时仍加粗）。
