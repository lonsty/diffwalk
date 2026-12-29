# Design

## Context

`diffBar`（`internal/ui/tree.go`）：
```go
if plus > 0 { b.WriteString(fg(m.theme.Added, strings.Repeat("+", plus))) }
if minus > 0 { b.WriteString(fg(m.theme.Deleted, strings.Repeat("-", minus))) }
bar := b.String()
if f.Reviewed || f.LowAttention { bar = faint(stripANSI(bar)) }
```
`fileStatusZone` 中：
```go
if stat, _ := statOf(f, m.theme); stat != "" {
    if f.Reviewed || f.LowAttention { stat = faint(stripANSI(stat)) }
    tokens = append(tokens, stat)
}
```
`statOf` 返回已着色串 `fg(Added, "+N")` 等。

## Goals / Non-Goals

**Goals:** 去掉 reviewed/low 行的 `stripANSI` 后重着色；输出字节完全一致（`faint(stripANSI(x))` 与直接 `faint(plain)` 因 SGR 内容和文本相同而等价）。

**Non-Goals:** 不改颜色、不改宽度、不改未 reviewed 行的输出。

## Decisions

- `diffBar`：当 `f.Reviewed || f.LowAttention` 时，直接用 `strings.Repeat("+", plus)` 与 `"-"` 拼纯文本后 `faint(...)`；否则保持原 `fg` 拼接。（注意原实现 `stripANSI(fg(Added,"+++")+fg(Deleted,"--"))` 得 `"+++--"`，直接拼相同。）
- `fileStatusZone`/`statOf`：新增 `statOfPlain(f) string`（或 `statOfParts`）返回纯文本（如 `"+57 -11"`、`"bin"`、`"A"`、`"D"`、`"?"`、空串），供 reviewed/low 分支用 `faint(plain)`；未 reviewed 分支继续用 `statOf` 着色输出（或也用 plain + fg 精确拼出等价的颜色组合：`fg(Added,"+57") + " " + fg(Deleted,"-11")`）。为最小改动：reviewed/low 用 plain+faint，其它保持 `statOf`。
- 严格检查 `statOf` 输出是否含多个颜色段：`"+57"` (Added) + `" "` + `"-11"` (Deleted) → plain 是 `"+57 -11"`，与 `stripANSI` 等价。

## Risks / Trade-offs

- [字节等价] 测试对照 reviewed/low 与非 reviewed 的 `fileStatusZone`/`diffBar` 输出在多个计数组合下与旧实现一致（参考实现保留旧 stripANSI 逻辑）。
