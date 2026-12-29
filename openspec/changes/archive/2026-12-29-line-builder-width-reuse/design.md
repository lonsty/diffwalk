# Design

## Context

`lineBuilder.add` 每次追加时 `l.w += widthOf(s)`，因此 `b.Width()` 就是 `b.String()` 在 `widthOf` 语义下的显示宽度（所有 `add`/`addColored`/`padTo` 都维护 `l.w`，`addColored` 的 SGR 前缀不占列）。`renderRow`（`internal/ui/tree.go`）当前在目录分支 `avail := countLimit - vw(b.String()) - 1`、文件分支 `avail := zoneLimit - vw(b.String()) - vw(zoneFull) - 1`、`fitTokens(..., zoneLimit-vw(b.String())-vw(name)-1)` 和 `avail := zoneLimit - vw(b.String()) - 1` 中四次重新扫描已构造字符串。

## Goals / Non-Goals

**Goals:**

- 用 `b.Width()` 替换 `renderRow` 中的 `vw(b.String())`，并只读一次宽度变量复用。
- 渲染结果字节与宽度完全不变。

**Non-Goals:**

- 不改 `vw`/`widthOf`/`fitTokens` 的语义与其它页面渲染。

## Decisions

- 直接在目录/文件分支各取 `bw := b.Width()`，后续预算用 `bw`。
- 等价性依据：`b.String()` 是已追加片段按顺序拼接，`widthOf` 对合法拼接可加（切片内所有片段均由 `add`/`addColored` 产生，`addColored` 只加不占列的 CSI 前缀与 reset）。测试对照替换前 `vw(b.String())` 相同。
- 备选：让 `lineBuilder` 暴露 `String()` 时缓存宽度——无必要，`Width()` 已有。

## Risks / Trade-offs

- [等价性细节] 若某处直接写 `sb` 而未维护 `w` 会漂移；当前无此类调用。测试用全宽/窄宽/含 PUA 图标与 CJK 的树行对照 `vw(row)` 与旧布局。
