# Proposal: ref/repo picker 与 Claude 会话列表行渲染统一走 lineBuilder

## Why

ref picker（`picker.go`）、repository picker（`repo_picker.go`）与 Claude 会话选择列表页（`claude_sessions.go`）的行渲染仍使用多层 `+`/`fg`/`fill`/`clip` 拼接，而树页已统一使用 `lineBuilder` 增量宽度、前置缓存 SGR、单次 `StringPadded`。这些列表页在按键/滚动时同样每帧重绘，改造成本低且可复用已有固定宽度与快速扫描测试基建。

## What Changes

- `renderRepoRow`：目录行 `" " + bold(fg(Dir, name)) + fg(Dim, "/")` 与仓库行 `" " + fg(Body, name)`、`"  " + repoBranchLabel`、`"  " + repoStatusSegments` 改为 `lineBuilder` 写前缀、图标、分支/状态段；宽度计算复用 `addColoredKnown`/`addBoldColored` 与已知宽度常量，输出逐字节一致。
- `renderClaudeRow`：会话名、状态、工作目录等分段改为 `lineBuilder` 写入；保留现有裁剪与 hover 背景。
- `picker.go` 行渲染（分支列/提交列）：能安全迁移的文本行拼接改为 `lineBuilder` 辅助写入（不改动 `padColumn` 与列宽计算）；若列行含多处 `fill`/`clip` 计算则只替换可行前缀/后缀拼接，输出逐字节一致。
- 参考测试：以旧拼接实现为参考，对 `renderRepoRow`、`renderClaudeRow` 覆盖图标开关、主题（dark/light/mono/自定义）、宽度、选中/悬停、长名、中文/emoji、分支/分离/空仓库状态，逐字节比较；benchmark `BenchmarkRenderRepoRow`/`BenchmarkRenderClaudeRow` 对比参考实现。

## Assumptions

- 仅替换字符串构造与宽度累计，不改布局/裁剪/颜色语义；`repoStatusSegments` 与 `treeStatusSegments` 共用输出语义（保持各自颜色不变）。
- picker 双列行只在确认不改变列内填充/对齐的前提下迁移，否则保留原实现。
