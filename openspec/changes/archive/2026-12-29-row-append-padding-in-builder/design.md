# Design

## Context

`lineBuilder` 维护 `sb strings.Builder` 与增量宽度 `w`。三处行渲染尾部的补空格逻辑相同：`line := b.String(); if pad := width - b.Width(); pad > 0 { line += strings.Repeat(" ", pad) }`。`String()` 已把 builder 内容拷贝成 string，之后再 `+=` 生成第二个 string 并拷贝前段。

## Goals / Non-Goals

**Goals:** 把尾部空格在 `String()` 前写入 builder，一次分配得到最终行；三处行渲染器替换。

**Non-Goals:** 不改 `padTo`/`rightAlign` 语义，不改行布局和宽度计算。

## Decisions

- `StringPadded(width int) string { if pad := width - l.w; pad > 0 { l.sb.WriteString(strings.Repeat(" ", pad)) }; return l.sb.String() }`——在实现上写入 builder 后 `String()` 只分配一次最终串（Go 1.20+ Builder.String 是不拷贝的 unsafe 转换，注意：`String()` 之后 builder 不可再写，这里就是最后一步，符合约束）。仍需 `strings.Repeat` 一次分配空格，可改为循环写入或 `strings.Repeat`；为简化先用 `strings.Repeat`（分配被省掉一次 concat 拷贝）。也可用 `WriteString("      ")` 小缓冲避免大分配——宽度通常 <= 120，直接 Repeat 足够。
- 备选：`l.padTo(width); return l.sb.String()`，复用已有 `padTo`。选这个：`padTo` 已经维护 `w`，语义一致。

## Risks / Trade-offs

- [builder 复用] `String()` 之后不再写，`StringPadded` 是最后一步；无其它调用方在 String() 后继续写。
- [等价性] 输出与旧路径逐字节相同；测试对照。
