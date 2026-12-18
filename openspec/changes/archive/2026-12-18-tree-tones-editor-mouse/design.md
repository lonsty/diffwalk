# Design

## Context

当前实现要点：

- `internal/ui/tree.go:150` 的文件树根行为 `bold(fg(m.theme.Accent, m.projectName()+"/"))`，是 tree 正文里唯一使用主题强调色（深色主题 51 亮青）的地方；前序 change 已把 ref chips 与快捷按钮改为中性色。
- `internal/ui/tree.go:427-458` 目录行右侧计数：未开始 `Guide`（237，与树线同色）、部分已审阅 `Accent`（51 亮青）、全部已审阅 `Reviewed`（242），并右对齐到 `width-1`。文件行右侧为：状态区右对齐到 `zoneLimit`（`width-1-barW-1` 或 `width-1`），其右为固定宽度 `barW` 的改动量条轨道（`diffBarWidthFor(width)`，宽行 16 列、窄行 `width/5`）。因此两者右边缘差一个条形轨道宽度，且窄屏无条时文件状态区回到 `width-1`。
- `cmd/diffwalk/main.go:190` 以 `tea.WithMouseAllMotion()` 开启鼠标上报；`internal/ui/model.go` 在评论编辑器打开时（`m.cur == pageDiff && m.editor.open`）忽略所有鼠标事件，但终端仍处于 1003/1006 上报模式，用户无法直接拖选/复制文本。
- 编辑器打开/关闭路径：`diff.go openCommentEditor()`（`updateDiff` 的 `i` 与 `handleDiffMouse` 双击）、`diff.go saveEditor()`、`comment.go updateCommentEditor()` 的两个取消分支（确认丢弃与 `cancelled`）；`closeDiff()`/`openDiff()` 也会重置编辑器，但编辑器打开期间键盘已被 `dispatchKey` 独占，`Ctrl+C` 退出时 bubbletea 的 `restoreTerminalState` 会调用 `p.disableMouse()` 恢复终端。

## Goals / Non-Goals

**Goals:**
- tree 正文不再使用主题强调色：根行、目录计数全部改为中性递进。
- 目录计数右边缘与文件状态区右边缘共线（有改动量条轨道时为其左侧列，否则行尾）。
- 评论编辑器打开期间让出终端鼠标上报，关闭时恢复；已有编辑器内鼠标事件防护保留。

**Non-Goals:**
- 不新增全局鼠标开关（如 `DIFFWALK_MOUSE=0`）或应用内自绘文本选择。
- 不改变改动量条轨道宽度、比例算法与文件状态区 token 顺序/裁剪优先级。
- 不改变窄屏/深缩进下文件行“先裁名、再丢条、再丢左侧 token”的既有裁剪顺序。

## Decisions

### D1：根行与目录计数中性配色

- 根行改为 `" " + bold(fg(m.theme.Body, m.projectName())) + fg(m.theme.Dim, "/")`：名称用页面标题首段同款加粗主体色，`/` 与目录行尾部斜杠同款暗色。测试 `quickpick_test.go:311` 断言行内包含 `projectName()+"/"`，仍成立（按去 ANSI 后文本判断）。
- 目录计数颜色改为三态中性递进，不再引用 `m.theme.Accent`：
  - 未开始 `N`：`m.theme.Dim`（深色 245 / 浅色 244；比原 `Guide` 237 更可读，但弱于主体色），
  - 部分已审阅 `r/N`：`bold(fg(m.theme.Body, ...))`（靠明度与加粗突出，不使用色相），
  - 全部已审阅 `N/N`：`m.theme.Reviewed`（与已变暗的目录名一致）。
- 备选：新增独立主题字段（如 `TreeCount`）——会扩大 `Theme` 结构且两套主题都要维护；复用已有的 `Dim`/`Body`/`Reviewed` 已能表达三态，故不新增字段。

### D2：目录计数与文件状态区右对齐

- 抽出共享右边缘计算：给定 `width` 与行前缀宽度 `prefixW`，得到 `(zoneLimit, barW, includeBar)`：
  - `barW = diffBarWidthFor(width)`；
  - 当 `width-1-barW > prefixW+2` 时 `includeBar=true`、`zoneLimit = width-1-barW-1`；否则 `includeBar=false`、`zoneLimit = width-1`。
- 文件行继续沿用 `zoneFull != "" && width-1-barW > b.Width()+2` 作为画条条件（保持现有：无状态 token 的行不画条），但右边缘计算与条列放置共用同一结果。
- 目录行用同一规则判断是否存在条形轨道：`includeBar` 为真时计数 `rightAlign(label, width-1-barW-1)`，否则回退 `rightAlign(label, width-1)`。目录行本身不画改动量条，只在最右端留出与文件行同宽的条形槽空白，使同屏的目录计数右边缘与文件状态区右边缘共线。
- 备选：让目录计数也画条或把条移到状态区左侧——会改变文件行既有几何与 `TestDiffBarColumnConsistentAcrossRows` 断言的条起点（`w-1-barW`）；仅调整目录计数右边缘改动最小，且不改动条比例与对齐。
- 风险点：在恰好处在阈值宽度附近时，浅缩进行可能保留条形槽而深缩进文件行已丢弃，此时目录计数仍对齐到条形槽左侧。可接受（与文件行自身缩进导致条列丢弃的既有行为一致）；测试覆盖 40/60/100 列常规宽度。

### D3：评论编辑器打开期间让出鼠标

- 打开：`openCommentEditor()` 改为返回 `tea.Cmd`：成功打开时返回 `tea.DisableMouse()`；不可评论行给出提示并返回 nil。调用点同步改为返回该命令：`updateDiff` 的 `case "i"` → `return m, m.openCommentEditor()`；`handleDiffMouse` 双击 → `return m, m.openCommentEditor()`。
- 关闭：编辑器真正关闭的所有路径返回 `tea.EnableMouseAllMotion()`：
  - `saveEditor()` 返回该命令（`updateCommentEditor` 保存分支透传）；
  - `updateCommentEditor` 的确认丢弃分支与 `cancelled` 分支各返回该命令；
  - `Ctrl+C` 保持 `tea.Quit`（bubbletea 退出时 `restoreTerminalState` 调用 `disableMouse()`，无需额外处理）。
- 编辑器打开期间 `model.update` 中原有 `if m.cur == pageDiff && m.editor.open { return m, nil }` 保留：正常情况终端已不发鼠标事件，但输入缓冲区里可能已有排队事件到达，仍需防止清空确认态或触发页面操作（对应 spec 的鼠标隔离场景）。
- 编辑器打开时 `openDiff`/`closeDiff` 重置编辑器的路径在键盘被编辑器独占期间不可达（关闭 diff 的 `esc` 先被编辑器消费），因此不需要在这些路径补发恢复命令；`closeDiff` 前若编辑器意外处于打开状态，则其调用方本来就在同一事件内切页，`tea.EnableMouseAllMotion()` 可由 D3 调用点保证。
- 备选：新增全局配置/开关键——缺失时用户完全失去鼠标；按页切换——编辑器以外的拖选仍受限；本决策只覆盖编辑器模态这一高频复制场景，零新增键位与状态。

### D4：帮助与 README

- `internal/ui/help.go` mouse 段追加一行说明：评论编辑器打开期间鼠标上报关闭、终端原生拖选可用；原有 `shift+drag` 行保留（编辑器外仍可用）。
- `README.md` Mouse 小节补充同义说明；tree 示意与说明更新为目录计数中性色/与状态区对齐、根行中性色。

## Risks / Trade-offs

- [编辑器打开/关闭时序中命令异步执行，极快连续开关可能导致 `EnableMouseAllMotion` 晚于下一次 `DisableMouse` 到达] → bubbletea 命令在单 goroutine 事件循环里按返回顺序发送；每次打开/关闭各只发一个命令，实际用户按键节奏远大于事件循环延迟。测试验证打开返回 disable 命令、保存/取消/丢弃各返回 enable 命令。
- [窄屏边界下目录与文件条列判定差异导致 1 列不齐] → 使用同一 `diffBarWidthFor` 与同一阈值公式；常规宽度（40/60/100/150）测试断言共线。
- [帮助文档与终端 tmux 行为差异] → 说明文字写明“终端支持时”；tmux 是否透传 1003 关闭序列需人工在真实 tmux 中确认（见 Open Questions）。

## Migration Plan

无数据迁移；纯界面样式与鼠标上报开关变化。

## Open Questions

- 在 tmux（`set -g mouse on`）下 `DisableMouse` 发出的 `ESC[?1003l`/`ESC[?1006l` 是否能立即让 tmux 交还拖选给终端本地选择，需在真实 tmux 环境验证；若不能，考虑在 README 说明在 tmux 中仍需绕过键。不影响本 change 的实现与规格。
