# Design

## Context

`lineBuilder` 目前是 `var b lineBuilder`，`sb strings.Builder` 零值无容量。行渲染器写入：树轨（每级 3 列）、图标+状态+名称、右对齐状态区、改动条、尾空格，整体输出列数约等于 `width`（行宽），但含 SGR 前缀（每段增加约 10-20 字节）。

## Goals / Non-Goals

**Goals:** 为行渲染器预分配约 `width + 2*rows segments` 字节（简单取 `width*2 + 64`），使常见行一次分配完成（或至多一次扩容）。

**Non-Goals:** 不改变 lineBuilder 的 `add`/`addColored`/`padTo`/`rightAlign` 语义，不改输出。

## Decisions

- 新增方法 `func (l *lineBuilder) prealloc(width int) { if width > 0 { l.sb.Grow(width*2 + 64) } }`。三处 `var b lineBuilder` 后调用 `b.prealloc(width)`。
- 不使用返回 `lineBuilder` 值构造函数：`strings.Builder` 在 `Grow` 后按值复制会触发 `illegal use of non-zero Builder copied by value` panic，返回值的写法在调用处按值赋值不安全；方法直接在目标变量上操作。
- 输出字节与宽度不受 Grow 影响。

## Risks / Trade-offs

- [内存] 每行多分配一些容量，但减少扩容次数；对于短行（width 小）开销可忽略。测试对照输出一致并记录 benchmark。
