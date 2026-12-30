# Proposal: 仓库选择器与 Claude 会话行复用 lineBuilder 内联高亮

## Why

上一轮为文件树实现了 `lineBuilder.highlighted(bg)` 内联高亮（选中/悬停背景在构造行时写入，避免再经 `applyBg` 二次扫描整行），但仓库选择器（`renderRepoRow`）与 Claude 会话选择器（`renderClaudeRow`）仍走 `line := b.StringPadded(width); return withHover(line, ...)`，每次移动光标都要对选中/悬停行再做一次 `applyBg` 分配。两个页面行数可能很多（多仓库扫描、几十个会话），滚动/移动时同样落在 GC 上。

同时 `renderRepoRow` 目录计数的 `fg(m.theme.Guide, cnt)` 与 `renderClaudeRow` 等仍用 `fg()` 拼接中间字符串；仓库行在带 ANSI 的名称分支用了 `b.add(" " + bold(...) + ...)` 拼接。

## What Changes

- `internal/ui/repo_picker.go` `renderRepoRow`：按 `renderRow` 同款方式，选中/悬停且背景可表示（`highlightBg` 返回非空）时先 `b.highlighted(bg)` 再一次性构造行（`highlighted` 须在首次写入前调用），返回 `b.StringPadded(width)`；`highlightBg` 为空（mono/无选中悬停）时不调用 `highlighted`，自然得到无背景行，不再调用 `withHover`。目录计数 `fg(Guide, cnt)` 改为 `coloredSmall(m.theme.Guide, cnt)`（`[32]byte` 栈缓冲按 `sgrFgOpen` 前缀构造，与 `fg` 字节一致）。
- `internal/ui/claude_sessions.go` `renderClaudeRow`：同样改为内联 `highlighted(bg)` 构造，去掉末尾 `withHover`。
- 两处继续用 `prealloc`；输出 MUST 与旧实现逐字节一致（dark/light/mono × 选中/悬停/普通；含目录、仓库状态段、不可发送会话、带 ANSI 路径的后备分支）。
- 测试 `internal/ui/picker_inline_highlight_test.go`：用无高亮主题构建的 plain 行经 `withHover` 得到旧两遍参考输出，对比两行函数在三种主题、三种状态、多种宽度下逐字节一致；`TestColoredSmallMatchesFg` 校验栈缓冲实现与 `fg` 字节一致；`BenchmarkRenderRepoRowSelected` / `BenchmarkRenderClaudeRowSelected` 记录选中行分配数（Claude 行选中 1 alloc/op，仓库行含状态段 16 allocs/op）。

## Assumptions

- 仅做构建层分配优化，输出逐字节不变；参考测试锁定字节一致，不改变布局或配色。
