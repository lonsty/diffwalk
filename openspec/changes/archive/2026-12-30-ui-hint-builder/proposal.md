# Proposal: 页脚键帽提示与分组用单一 builder 直接拼接

## Why

页脚提示每帧都要渲染：`Hint` 生成器对每个提示调用 `hintFor` → `keyHint`（每次都新建一个 `strings.Builder` 并 `Grow`），再用 `hintGroup(...)` 把若干提示字符串 `strings.Join(..., "  ")` 成中间切片，随后 `footerLineMode` 又要 `vw`/`clip`/`widthOfSimple` 重新测量这些已带 ANSI 的字符串。`BenchmarkTreeView` 与 `BenchmarkViewDiff` 的内存剖析显示 `keyHint`/`hintFor`/`hintDescFor`/`hintGroup` 合计约占每次 View 分配对象的 ~18%（约 15 个对象/帧），而提示文案本身在 `keymap` 表里是静态的，只有颜色来自主题。

## What Changes

- 新增 `lineBuilder` 级别的提示写入原语（`internal/ui/layout.go`）：
  - `addKeyHint(l *lineBuilder, theme Theme, keys, desc string)`：把 keycap（bold body）+ 空格 + dim 描述直接写入 builder，字节与 `bold(fg(Body, keys)) + " " + fg(Dim, desc)` 完全一致，并维护宽度（key 与 desc 的宽度都通过 `widthOfSimple` 累计）；
  - `keyHintInto(l *lineBuilder, ...)`/`hintGroupInto(l *lineBuilder, groups []hint)` 或等价形式：`pageSpec.Hint` 签名保持返回 `string`（大量页面/测试依赖），但新增 `hintWriter` 结构：`pageSpec.HintLines`?——**更小改动**：保留 `Hint func(m model) string`，新增 `m.hintGroupFor(ids ...string) string`（单一 builder 直接写所有提示，省去每提示的临时字符串与 `strings.Join` 切片），把 pagespec 与 model.go 中 `hintGroup(m.hintFor(...), ...)` 的调用点改用它（tree/diff/picker/repo/claude/help 各页与 modal/diff 状态提示）。
  - `hintGroupFor` 对每个 id 写两空格分隔 + keycap + desc；状态变体（`hintDescFor`）用 `hintGroupForDesc(pair{id, desc}...)`。
- 保留旧 `keyHint`/`hintGroup`/`hintFor` 供测试参考对比；新增 `hint_builder_test.go` 参考实现逐字节比对所有页面 `Hint` 输出与旧实现一致（覆盖 dark/light/mono 主题、窄宽度、各状态：tree/diff/搜索/outdated/编辑器/帮助/仓库选择/ref picker/Claude 会话）。
- 基准 `BenchmarkHintGroup` / `BenchmarkRefHintGroup`（参考：多次 `hintFor`+`Join`）对比分配对象。

## Assumptions

- 输出字节不变是硬约束：页面 hint 文本与 `cli`/帮助无关联；只替换拼接路径。
