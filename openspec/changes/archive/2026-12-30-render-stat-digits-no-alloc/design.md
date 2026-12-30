# Design

- `internal/ui/render.go`：
  - `statOf` 现有实现已用 `strings.Builder.Grow(64)`，但 `writeSeg` 接收 `digits string` 来自 `itoa(f.Added)`（`strconv.Itoa` 堆分配）。改为 `writeSeg(sign byte, n int, color string)`，内部 `b.WriteByte(sign)` + `var buf [20]byte; b.Write(strconv.AppendInt(buf[:0], int64(n), 10))` 并 `plain += 1 + len(digits)`（用 `numDigits(n)` 或 `len(strconv.AppendInt(buf[:0],...))` 计算，不分配）。在 `if f.Deleted > 0 && b.Len() > 0` 时写空格（注意旧实现 `b.Len() > 0` 包含 SGR；等价于 Added>0，保持逐字节一致——用 `wroteAdded` bool 更清晰且等价）。
  - `statOfPlain`：`var p strings.Builder` → 改用 `buf := make([]byte, 0, 24)` 或小 `strings.Builder`；直接 `p.WriteString("+"); p.Write(strconv.AppendInt(nil, ...))` 仍会分配一次 byte slice；更优：`var b [32]byte` 栈数组 + `out := strconv.AppendInt`... 但返回值是 string，至少需要 1 次分配（string(b) copy）。用 `var buf [32]byte; out := buf[:0]; ...; return string(out), len(out)` 恰好一次分配、无 builder。宽度 `len(out)` 即字节数（纯 ASCII）。
  - 新增 `numDigits(n int) int`（循环除 10，n>=0）或直接用 `len(strconv.AppendInt(buf[:0],...))` 避免额外函数。
- `internal/ui/tree.go`：
  - `appendStatusTokens` 的 dimmed 分支：`statOfPlain` 返回 plain（1 alloc）+ `faint(plain)`（1 alloc）。改为新 helper `statFaint(f *diff.FileEntry) (string, int)`：一次 `strings.Builder.Grow` 写 `\033[2m` + 数字 + `\033[22m`，用 `strconv.AppendInt` 栈缓冲写数字；仅在 `statKindOf` 为 counts/bin 等时构造。或者更简单：让 `statOfPlain` 保持，dimmed 分支用 `lineBuilder`? token 需要 string。采用 `statFaint`：内部用 `var b strings.Builder; b.Grow(24); b.WriteString("\033[2m"); ...` 一次分配返回；plain 宽度由 `statOfPlain` 的宽度逻辑复用（调用 `statOfPlain` 仍会分配 plain 字符串——改为写一个 `writePlain(buf []byte, f) []byte` 供两者共享：`statOfPlain` 返回 `string(buf), len(buf)`；`statFaint` 先写 `\033[2m` 再 append plain 数字到同一个 buf 再写 `\033[22m`，一次分配）。
  - 目录行计数：`label := itoa(n.Files)` 等，然后用 `fg(color,label)` + 可能 `bold(label)`，再 `vw(label)`、`b.rightAlign(label, countLimit)`。改为在本地 `var nbuf [32]byte` 用 `strconv.AppendInt` 构造 `N` 或 `N/M` 的 plain string（一次分配 `string(nbuf[:n])`），然后 `label = fg(color, label)`（又两次分配）。进一步：新增 `labelStyled`：用 `fg` 的 SGR open 缓存 + bold 包装一次 builder 构造最终 label（1 次分配替换 3 次），宽度直接 `len(plain)`（纯 ASCII + SGR 不占宽）。注意 `boldLabel` 时 `bold(fg(color,label))` 的字节序列是 `\033[1m` + fg + label + `\033[39m` + `\033[22m`；保持同样字节顺序。
- 测试：
  - `internal/ui/render_stat_digits_test.go`：
    - `TestStatOfMatchesReference`：多组 FileEntry（bin/A/D/?/counts/负?/0）对照旧参考实现（`fg(...)` + `itoa` 拼接）逐字节比较 text 与 width。
    - `TestStatOfPlainMatchesReference`：同上 plain。
    - `TestStatFaintMatchesReference`：`faint(plain)` 逐字节。
    - `TestDirCountLabelMatchesReference`：对若干 Files/Reviewed 组合与主题对照旧 `fg`/`bold` 输出。
    - `TestTreeRenderRowNoHelperRegressions`：跑现有 `TestViewTreeMatchesTrimmedScaffold` 覆盖即可；再补 `BenchmarkStatOf`/`BenchmarkRefStatOf`。

## Review 修正

- 目录计数标签抽为 `dirCountLabel(n *diff.TreeNode, th Theme) (string, int)`，与 `renderRow` 共用，测试直接比较该 helper 与 `fg`/`bold` 参考；不再在 `renderRow` 内内联 SGR 字节。
- `bold`/`faint` 的 SGR 前缀/复位抽为常量 `sgrBold`/`sgrUnbold`/`sgrFaint`/`sgrUnfaint`，`statFaint` 复用并按其实际追加的数字字节数计算宽度（不再用固定长度相减）；`statFaint` 的固定词表分支直接调用 `faint(...)`。
- `tree.go` 的 `strconv` 放入标准库 import 分组。
- 测试：`TestStatFaintMatchesReference` 去掉无意义的主题循环；`TestAppendStatusTokensMatchesReference` 精确断言最后一个 token 等于旧构造（文本、宽度、simple）；`TestDirCountLabelMatchesReference` 直接断言 `dirCountLabel` 与参考输出。
