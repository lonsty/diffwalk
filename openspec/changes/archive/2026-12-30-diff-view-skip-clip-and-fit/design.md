# Design

现状 `viewDiff` 代码行部分：

```go
if selected || hovered || d.foldedComment {
    line = fitWidth(line, w)
}
if !selected && !hovered && d.foldedComment {
    line = applyBg(line, m.theme.CommentLine)
} else {
    line = withHover(line, selected, hovered, m.theme)
}
view = append(view, clip(line, w))
```

- `fitWidth(line, w)` 返回宽度恰为 `w` 的行（若 `widthOf(line) > w` 则 `ansi.Truncate(line, w, "")`，宽度 ≤ w？`ansi.Truncate` 按宽字符截断可能停在 < w，此时 `fitWidth` 仍返回截断串（宽度可能 < w），而 `withHover`/`applyBg` 会对该串加重背景，不补 padding（`withHover` 内部 `applyBg` 不改列宽）。所以 `clipped := widthOf(line) <= w` 需要检查。优化：`fitWidth` 返回是否发生了截断？或 `fitWidth` 改名为返回 `(string, int)` 宽度？为避免影响调用者，可在 `viewDiff` 中：仅当 `selected||hovered||d.foldedComment` 时调用 `fitWidthWidth(line, w)` 返回 `(out, outW)`；`withHover` 后仍是 outW；若 `outW <= w` 且原 `vw(line) <= w` 则无需 `clip`。但 `fitWidth` 本身已测 `widthOf(line)`，可复用它返回的宽度。
- 新增内部 `fitWidthW(s string, width int) (string, int)`：`w := widthOf(s)`；若 `w == width` 返回 `(s, w)`；若 `w > width` 则 `t := ansi.Truncate(s, width, "")`，返回 `(t, widthOf(t))`；否则 `(s+spaces, width)`。`fitWidth` 变为包装。
- 未选中/hover/folded 行：无需 `fitWidth`，直接 `clip(line, w)`；普通行 `vw(line)` 扫描一次（与旧一致）。可进一步：`applyBg`/`withHover` 不影响宽度。
- `clip` 对 `widthOf`/`vw`: `clip` 使用 `vw(s) <= width`。我们保留。
- `empty` 预计算：`diffState` 增加 `diffHasContent bool`（在 `applyDiffLoaded` 计算：扫描 `diffPlain` 找非空白且不等于 `(no changes)` 的行）；`viewDiff` 若 `!m.diffLoading` 用 `m.diffHasContent`。但测试模型直接设置 `diffLines`（无 `applyDiffLoaded`）需保留回退：用 `diffPlain` 长度判断是否已计算（`len(m.diffPlain) > 0` 表示 applyDiffLoaded 走过；否则旧扫描）。注意 `applyDiffLoaded` 设置 `diffPlain` 时即使全空也会赋值非 nil 切片（len>0）；空文件 `diffLines` len 0 时走 `empty` 早退。需检查 `applyDiffLoaded` 实现。
- 验证：新增 `TestViewDiffMatchesReference` 对照旧逻辑（用 ref 函数复制当前 viewDiff 的代码行部分）在多种行宽/选中/hover/搜索/折叠下输出一致。
