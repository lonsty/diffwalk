# Design

## 匹配区间

```go
func substringMatchSpans(s, query string) [][2]int // 全量非重叠子串
func fuzzyMatchSpans(s, query string) [][2]int    // fuzzyScore 顺序命中，连续合并
```

- 子串：`low := []rune(strings.ToLower(s))`，`q := []rune(strings.ToLower(query))`；若 `len(low) != len([]rune(s))` 返回 nil（避免大小写改变 rune 数导致高亮错位）。逐个 rune 滑窗找非重叠命中。
- 模糊：与 `fuzzyScore` 相同的顺序查找（区分大小写不敏感的 rune 序列），收集命中下标并合并相邻下标为区间。保证高亮位置与 `visibleBranches` 的匹配完全一致。
- 查询空、s 空或无命中返回 nil。

## 行内写入

`lineBuilder.writeMatchText(baseColor, matchColor, text string, spans [][2]int)`：
- `len(spans)==0`：直接 `l.addColored(baseColor, text)`，输出字节与旧代码一致。
- 有 spans：按 rune 游标切段，未命中段 `l.addColored(baseColor, seg)`，命中段 `l.addBoldColored(matchColor, seg)`。保持宽度累计走 `addColored`/`addBoldColored`（widthOfSimple），背景模式沿用 `writeText` 的 bg 剥离。

## 接入点

- `tree.go buildRow`：目录名与文件名在 clip 之后调用 `writeMatchText(..., m.theme.Accent, name, substringMatchSpans(name, m.filter))`；`m.filter == ""` 时 spans 为 nil，输出不变。颜色参数为原来的 `dirColor`/`nameColor`（`allReviewed` 时目录原有粗体效果由 `addColored` vs `addBoldColored` 保留：原来 `allReviewed` 不加粗，未完成目录原为 `addBoldColored(dirColor, dirName)` → 高亮函数对未命中段使用 `addBoldColored`？为保持字节一致，调用方在 `allReviewed` 用 `writeMatchText` 的 bold 参数变体 `writeMatchTextBold(base, baseBold, matchColor, text, spans)`，无 spans 时分别调用 `addColored`/`addBoldColored`；有 spans 时未命中用 `baseBold` 决定，命中用加粗强调色）。
- `repo_picker.go renderRepoRow`：仓库叶子名（ANSI 名称分支保持原逻辑不接入，避免解析转义）。
- `claude_sessions.go renderClaudeRow`：显示名（Accent 基础色）与 CWD（Faint 基础色）接入，查询 `strings.TrimSpace(m.claudePage.filter)`。
- `picker.go pickerBranchRow`：`picker.filter != ""` 时计算 `fuzzyMatchSpans(branch, filter)` 并交给 `writeBranchLabelSpans(&b, name, current, spans)`：远程前缀段内保持 `\033[3m` 斜体与 Faint/Body 配色，命中 rune 在斜体段内用加粗强调色、斜体段外同样；无 spans 时走现有 `writeBranchLabel` 路径，字节不变。

## 测试

`internal/ui/filter_match_highlight_test.go`：
- span 函数：大小写、Unicode、重叠子串非重叠、模糊连续合并/跳跃、空查询、无命中、rune 数变化回退。
- 各页面在过滤态渲染断言：命中片段含 `\033[1m` + Accent 前景，`stripANSI` 文本不变、宽度不变；清空过滤后与过滤前基线行一致（无残留 SGR）。
- 参考测试：`TestRenderRepoRowMatchesReference` 与 `TestPickerRowsMatchReference` 在非空过滤下改比较 `stripANSI` 文本；空过滤仍逐字节一致。
