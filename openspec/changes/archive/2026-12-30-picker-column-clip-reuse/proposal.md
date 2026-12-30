# Proposal: ref picker 列行裁剪复用宽度扫描（避免 clip+fill 重复测量）

## Why

`viewPicker` 对每个左/右列行依次执行 `fill(clip(line, leftW), leftW)`（`padColumn` 同样 `fill(clip(ln, width), width)`）：`clip` 先 `vw` 扫描整行，若超宽走 `ansi.Truncate` 再以 `"…"` 拼接；`fill` 又 `vw` 扫描裁剪后的整行再 `strings.Repeat` 拼接。每行两次完整 grapheme 宽度扫描 + 多次分配。成熟渲染器（如 bubbletea/lipgloss 的行/宽度缓存）只在测一次宽度后决定截断或补齐；可新增 `padToWidth`/`fitClipFill` 助手：一次 `widthOfSimple`/`vw` 测宽，超宽时 `ansi.Truncate(s,width,"…")` 后按实际宽度补齐，过窄时补空格，输出与 `fill(clip(s,w),w)` 逐字节一致。

## What Changes

- `internal/ui/style.go` 新增 `fillClip(s string, width int) string`（= `fill(clip(s,width),width)` 的单次测量版本，输出字节一致；`width<=0` 时 `clip` 返回空，`fill` 空串补 width? 旧 `fill("",0)` 返回 ""; width<0 返回补负？仅处理 width>=0，负宽按旧行为返回 ""）；在 `picker.go` 的所有 `line = fill(clip(line, W), W)`、`padColumn`、列头 `fill(lc,leftW)`/`fill(rc,rightW)` 处使用（列头先 `pickerLeftHeader` 已 clip，后 `fill` 只需补空格，可用单测宽度；直接复用 `fillClip` 对未裁剪的 `rc`）。
- 逐字节一致由参考测试保证：`TestFillClipMatchesReference` 覆盖短/等长/超宽/空/宽字符/emoji/组合字符/被截断后的宽字符边界；`TestViewPickerMatchesReference` 对若干 picker 状态与宽度比较完整 `viewPicker` 旧实现（保留参考 render）。

## Assumptions

- `fillClip` 仅替代 `fill(clip(s,w),w)` 调用点，不改变 `clip`/`fill` 本身语义；`padColumn` 的其它调用者无。
