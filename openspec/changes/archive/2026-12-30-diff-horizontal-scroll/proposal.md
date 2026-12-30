# Proposal: diff 页长行水平滚动

## Why

diff 页的行由 `clip(line, w)` 在右侧硬裁到终端宽度，被裁掉的后半段（长参数列表、长字符串、被截断的注释）永远看不到，除非把终端拉宽或缩小字号。less、meld、k9s 的日志视图、lazygit 的 diff 面板都支持水平滚动。这对“读 agent 改了什么”尤其重要——agent 常写出超过屏宽的单行。

## What Changes

- `internal/ui`（`diffState`）：新增 `diffHOff int`（水平滚动列偏移，按可见列计，0 为不滚动）与 `diffWide bool`（当前文件是否存在超过视口宽度的行，加载/重渲染后计算）。打开文件、整文件/hunk 切换、重新加载、切换布局、切换忽略空白、切换文件时归零；同一文件内移动光标保留偏移。
- `internal/ui/diff.go`：渲染时对被裁剪的代码行先做水平偏移再裁剪：`renderWithOffset(line, hoff, w)`（基于已有 `fitWidthW` 与 ANSI 感知的切片；空行、注释卡片、编辑器与预挂载卡片不滚动；hunk 头与折叠提示也不滚动）。新增 `diffScrollLeft` / `diffScrollRight` 按键处理（按 `shift+←`/`shift+→`，每次 8 列，夹紧到 `max(0, maxLineWidth-w)`，渲染不超宽）。页脚尾部在 `diffHOff > 0` 时附加 `←N` 偏移指示（如 `+8`），并显示 `⇥` 提示？——最小方案：仅当 `diffHOff > 0` 时在 tail 追加 `  col N`；标题 badge 不新增。
- `internal/ui/keymap.go`：新增 `diff-scroll-left`（`shift+left`）与 `diff-scroll-right`（`shift+right`）条目（Ctx ctxDiff，Usage true，README/help 自动生成）；当 `m.diffHOff == 0` 时按 `shift+left` 为 no-op，按 `shift+right` 若 `!diffWide` 为 no-op 并在状态栏提示 `no long lines to scroll`（仅一次）。
- README：diff 页说明段落补充水平滚动与按键表自动生成；`--help` 由 keymap 生成。
- 测试：`internal/ui/diff_hscroll_test.go` 覆盖长行（>w）滚动后可见后半段、偏移夹紧、短行文件 no-op + 提示、切换文件/重新加载/切换布局后偏移归零、注释卡片/编辑器/预挂载不受水平偏移影响、tail 显示偏移、`shift+left/right` 键解码（CSI-u 和 xterm modifyOtherKeys 形式通过现有 keyFromCSI 已映射为 `KeyShiftLeft`/`KeyShiftRight`——验证 `\x1b[1;2C` 为 shift+right 并触发滚动）。

## Assumptions

- 用户不可达，自行决定键位为 `Shift+←`/`Shift+→`（常见终端水平滚动/选择习惯；树页 `←`/`→` 已占用，diff 页 `←`/`→` 未绑定，但避免与“返回树”的 `←` 混淆，因此用 Shift 修饰；bubbletea 已把 `\x1b[1;2D/C` 解码为 KeyShiftLeft/Right，kitty CSI-u `57417;2u` 也已由 `keyFromCSI` 映射给 Shift）。
- 滚动步长为 8 列并夹紧最大偏移，不做平滑动画；被滚动裁掉的行在左侧不显示省略标记（保持简单，尾部 `col N` 指示）。
