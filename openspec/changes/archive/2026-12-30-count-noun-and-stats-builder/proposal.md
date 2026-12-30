# Proposal: 计数文案与文件树页标题统计单 Builder 构造

## Why

`BenchmarkTreeView` 每帧 `countNoun` 用 `strconv.Itoa(n)+" "+singular+"s"` 与 `fmt.Sprintf(" · %d reviewed", reviewed)`、`pagespec.go` 中树页标题统计多次 `+`/`Sprintf` 拼接，`BenchmarkViewDiff` 中 `countNoun` 占主要分配之一。这些文案内容固定，可改为单个预分配 builder 写入，减少分配且输出逐字节一致。

## What Changes

- `countNoun`：改为单 builder 写入 `itoa(n)`、空格、`singular` 与 `s`（n==1 不加 s）。
- `formatCommentCounts`/`comment.FormatCounts`：同样用单 builder 构造 `"<n> <noun> (<parts>)"` 文本，保持领域函数签名与输出不变。
- 树页 `TitleSegs` 统计段（`pagespec.go`）与 diff 页 `Tail`（`pagespec.go`）：用单 builder 拼接 `files/reviewed/comments/low-attention/filter` 统计与尾部 `stat/comments/search/position`，避免 `fmt.Sprintf` 与多次 `+`；输出（含 `countNoun` 单复数、`formatCommentCounts` 三类型文案、`/q i/n` 搜索尾部、`n/N` 位置）与旧实现逐字节一致。`--json` 与其他页面不变。
- 新增对照测试：`TestCountNounMatchesReference`、`TestTreeTitleStatsMatchReference`、`TestDiffTailMatchesReference`（覆盖 0/1/多、三类型评论数、过滤/低关注组合、搜索无匹配/有匹配、窄宽与常见宽度），并记录 `BenchmarkTreeView`/`BenchmarkViewDiff` 分配变化。

## Assumptions

- 只优化字符串构造，不改语义与布局；现有 `footer_layout_test.go`、`chrome_test.go`、`pagespec_test.go` 与新参考测试验证。
