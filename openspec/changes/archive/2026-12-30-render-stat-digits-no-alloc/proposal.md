# Proposal: 树行状态区统计数字不再堆分配（itoa/statOf）

## Why

`BenchmarkViewTree`（2000 文件、200 行可见）每次渲染仍有约 114 次分配；pprof `alloc_objects` 显示约 33% 的对象来自 `appendStatusTokens` → `statOf`（每个文件行构造彩色 `+N -M` 字符串，通过 `strconv.Itoa` 分配数字字符串再拼入 `strings.Builder`）。同样地 `statOfPlain` 用 `strings.Builder + itoa`，以及目录行的 `fmt.Sprintf("%d/%d")` 也在每帧为每个可见目录行分配。这些只是把整数写进 `strings.Builder`，`strconv.Itoa` 本身返回新字符串导致每次多一次堆分配；成熟 Go 渲染代码（如 lipgloss 的表格、`strconv.AppendInt` 惯例）用 `strconv.AppendInt`/`strconv.Itoa` 之外的栈缓冲直接写数字，避免临时 string。`lineBuilder` 已有 `addColoredKnown`，可以零分配写入 ASCII 数字。

## What Changes

- `internal/ui/render.go`：新增 `appendInt(dst []byte, n int) []byte`（`strconv.AppendInt(dst, int64(n), 10)` 的薄封装）与 `intBuf [20]byte` 栈缓冲用法；`statOf` 改为把 `+`/`-`/数字直接写入 `strings.Builder`（`WriteByte('+')` + `b.Write(strconv.AppendInt(buf[:0], int64(f.Added), 10))`），避免 `itoa` 临时字符串；`statOfPlain` 同样用 `strings.Builder.Write(strconv.AppendInt...)` 替代 `itoa`，输出逐字节一致。
- `internal/ui/tree.go`：
  - 新增 `statusToken` 的零分配写入路径：`appendStatusTokens` 中非 dimmed 的 diff stat token 仍由 `statOf` 生成（保持返回 string 契约给测试），但 `statOf` 本身不再经过 `itoa` 二次分配（一次 builder 分配即可）；dimmed 行的 `faint(plain)` 用单块 builder 构造 `\033[2m` + 数字 + `\033[22m`（避免 `plain` + `faint` 两次分配）。
  - 目录行计数标签 `fmt.Sprintf("%d/%d", ...)` 改为 `strconv.Itoa(a) + "/" + strconv.Itoa(b)`? 不——改为单次写入 `lineBuilder` 的 `addBoldColored`/`addColored`：`label` 用栈缓冲 `strconv.AppendInt` 拼成一次 string（1 次分配替代 fmt.Sprintf 的多次分配）；保持 `rightAlign` 的调用方式与输出不变。
- 不改变任何可见输出、颜色、布局；新增回归测试比较新旧实现在多组 Added/Deleted/目录计数下的逐字节输出，并新增 benchmark `BenchmarkStatOf`/`BenchmarkRefStatOf` 与 `BenchmarkAppendStatusTokens`。

## Assumptions

- `strconv.AppendInt` 对非负 int 输出与 `strconv.Itoa` 完全一致；Added/Deleted/Files/Reviewed 均为非负（负值不会出现在 diff.FileEntry）。
- 保持 `statOf`/`statOfPlain` 的返回签名不变（测试与其它调用者依赖 `(string, int)`）。
