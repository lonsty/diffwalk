# Design

## Context

现状（见 proposal.md 的动机）：

- diff 页把内容拆成 `diffDisplay` 显示列表（`internal/ui/diff.go` 的 `rebuildDiffDisplay`）：每个代码行一个 `diffDisplay` 行，若该行有展开的评论，则在行组末尾插入 `commentCardRows` 行 `isComment` 卡片行（`cardRow`/`cardRows`）。
- 评论编辑器 `commentEditor`（`internal/ui/comment.go`）当前固定停靠在页面底部：`viewDiff` 调用 `splitForEditor()` 把主体高度拆成 diff 行数 + 编辑器行数，编辑器由 `viewEditor` 渲染，`editorHeight` 限制为 `min(12, bodyH/2)`；`diffVisibleRows()` 返回被压缩后的 diff 行数，`ensureDiffCursorVisible` 使用它。
- 评论背景与编辑器背景共用 `Theme.CommentBg`（dark 为 256 色 `236`，light 为 `255`），悬停卡片用 `HoverBg`，编辑器光标块用 `SelBg`+`Accent`。颜色辅助函数 `fg`/`bgc` 只接受 256 色索引，`render.go` 的 `sgrBgOpen` 也只识别十进制索引，非数字返回空串（不应用背景）。
- reference delta tui 0.23.0 的评论样式默认：暗色终端 GitHub 评论背景 `#161b22`，浅色终端 `#f6f8fa`（内置配置串 `normal #161b22` / `normal #f6f8fa`），评论框与编辑器共享 `comment-style`/`comment-editor-style`，装饰为 `box`。
- 折叠评论/已解决评论不占显示行（代码行用 `CommentLine` 高亮）；`EditorInputIsolation` 与打开编辑器时忽略鼠标事件的逻辑在 `model.go` 的 `tea.MouseMsg` 分支和 `pagespec.go` 的 `handleDiffMouse`；保存/取消后调用 `rebuildDiffDisplay` + `ensureDiffCursorVisible`。
- 当前编辑器打开时 `openCommentEditor` 设置 `m.editor.open=true` 并调用 `disableMouseCmd()`，关闭时 `enableMouseCmd()`。

## Goals / Non-Goals

**Goals:**
- 评论编辑器内联渲染在目标代码行下方（替换该行已有卡片），diff 视口不因编辑器收缩，框架总高度不变。
- 评论卡片与编辑器按主题使用 `#161b22`（dark）/`#f6f8fa`（light）true-color 背景，并配套调整边框、元信息、折叠标记、悬停与光标样式。
- 保持现有编辑键、保存/取消/丢弃确认、鼠标隔离、评论锚点与折叠逻辑不变。

**Non-Goals:**
- 不改动评论 anchors / 持久化格式 / 导出格式。
- 不改动 delta 渲染参数与行号解析。
- 不实现多条评论同时编辑或跨文件内联编辑器。
- 不为其他页面（picker/tree）引入 true-color 主题重构（只让评论相关字段与辅助函数支持 `#rrggbb`）。

## Decisions

### D1：内联编辑器作为 `diffDisplay` 的特殊行

- `diffDisplay` 增加 `isEditor bool`（与 `isComment` 并列），并复用 `codeIdx` 指向目标代码行、`cardRow`/`cardRows` 表示编辑器视觉行和总行数，或增加 `editorRow int`/`editorRows int`。`rebuildDiffDisplay` 在遍历每个代码行时：
  - 若 `m.editor.open && i == m.editorCodeIdx()`（被编辑行的代码行索引，见下），则不在该行后插入评论卡片，而是插入 `editorHeight` 行 `diffDisplay{codeIdx: i, isEditor: true, cardRow: r, cardRows: h}`；
  - 否则按现有规则在展开评论的 `groupEnd` 行后插入卡片行。
- 编辑器必须只插入一次并在折行行组最后一行之后：与评论卡片使用同一 `m.diffMeta[i].groupEnd` 判断，`m.editor.old/new` 定位到目标行；由于编辑器打开时 `m.diffCur` 已在目标行（`openCommentEditor` 用 `commentAtCursor` 检查），可用 `m.diffMeta[m.diffCur]` 的 old/new 或保存到 `commentEditor` 的 old/new 进行匹配。采用 `m.editor.old == mt.old && m.editor.new == mt.new`（与 `commentFor` 一致），并在 `groupEnd` 处插入。
- `viewDiff` 不再调用 `splitForEditor()`：`diffRows = bodyH`、`edRows = 0`；循环遇到 `d.isEditor` 时调用内联编辑器行渲染函数（按 `d.cardRow` 选择 top border / input row / bottom border），类似 `renderCommentCardRow(d, boxW, hovered)`，按当前宽度渲染并满足 `view` 不超出 `diffRows` 行。由于编辑器行在 `diffDisplay` 中，行数超出视口时按现有 `m.diffOff` 裁剪；视口滚动逻辑自然工作。
- `rebuildDiffDisplay` 需要在编辑器内容变化（`syncEditorScroll`、`viewport` 或高度变化）、打开、保存、取消、丢弃时重建。编辑器内容变化会改变 `editorHeight`；在 `updateCommentEditor` 每次按键处理后已有 `m.syncEditorScroll()` 和 `ensureDiffCursorVisible(m.diffVisibleRows())`，需在其前调用 `m.rebuildDiffDisplay()`（仅在行数变化时也重建，简单起见每次编辑键后重建；增量会重建整个显示列表 O(lines)，diff 列表通常较小，且现有 `x`/`z` 已调用 `rebuildDiffDisplay`，可接受；若性能顾虑可在高度变化时重建，但必须保证 `diffDisplay` 中编辑器行 `cardRows` 与 `editorHeight` 一致）。
- `editorHeight()` 的语义改为编辑器框的总行数：`top border + inputRows + bottom border`，上限改用 diff 视口高度（`bodyH` 的一多半或 `min(12, max(3, bodyH/2))` 保持现有上限；`splitForEditor` 可删除或改为返回 `(bodyH, 0)` / 仅保留 `diffVisibleRows = bodyHeight`）。`syncEditorScroll` 用 `editorHeight()-2` 作为可见输入行数，和现在相同。
- 视口可见性：`ensureDiffCursorVisible(rows)` 需保证目标代码行可见；编辑器行紧跟目标行之后，若目标行在视口底部则编辑器不可见。因此在编辑器打开时，新增 `ensureEditorVisible` 或修改 `ensureDiffCursorVisible` 让它把编辑器区域也纳入：目标代码行位置 `pos = m.diffCodePos[m.diffCur]`，编辑器占据 `pos+1 .. pos+edH`，在 `m.diffVisibleRows()`（= bodyH）内尽量调整 `m.diffOff` 使 `pos` 到 `pos+edH` 与光标所在编辑器行均可见（若空间不足，优先保证光标所在输入行与目标代码行可见）。简化规则：计算所需下界 `needBottom = pos + edH + 1`（目标行 + 编辑器总高），若 `needBottom - m.diffOff > rows` 则 `m.diffOff = needBottom - rows`，再 clamp >= 0，且若 `pos < m.diffOff` 则 `m.diffOff = pos`（目标行优先）。由于编辑器通常 3~12 行，终端 body 一般可容纳；极小终端下保证光标输入行在可见区域（用 `editor.off` 内部滚动处理）。
- 备选：把编辑器渲染在页面外层（固定于目标行下方但在 `scaffold` 之外）——会破坏 `diffDisplay` 的视口/鼠标/滚动模型，且需要重复实现行位置计算，不采纳。备选：保持底部停靠仅改颜色——不满足“跟随评论行”需求。

### D2：评论配色改用 true-color 按主题值

- `Theme` 中评论相关字段改为十六进制字符串（`#rrggbb`）或保留 256 色并新增字段：采用十六进制字符串以对齐 delta 的 `#161b22`/`#f6f8fa`。字段：
  - `CommentBg`: dark `#161b22`，light `#f6f8fa`（正文/编辑器内部背景）。
  - `CommentBorder`: dark `#388bfd`，light `#0550ae`（与 delta 0.24 `comment-decoration-style` 的 `box` 边框色一致，亮色边框让评论框在 diff 中醒目可见）。
  - `CommentMeta`: dark `#79c0ff`（GitHub 深色链接蓝），light `#0969da`（GitHub 浅色链接蓝）。
  - `CommentFold`: dark `#8b949e`，light `#6e7781`（中性灰）。
  - `CommentLine`: 折叠评论代码行背景保留现有 256 色（`60`/`153`），因为它不是评论框内部；不强制改 true-color，避免影响 diff 行底色。
  - 新增 `CommentHoverBg`: dark `#21262d`，light `#eaeef2`（同色系悬停，区别于普通底色）；评论卡片悬停时使用它而非通用 `HoverBg`。
  - 新增 `CommentCursorBg`: dark `#1f6feb` 或 `#388bfd`（GitHub 深色强调蓝），light `#0969da`；新增 `CommentCursorFg`: dark `#ffffff`，light `#ffffff`（光标块上的文字颜色）。或复用 `SelBg`/`Accent`？评论背景换成深色 `#161b22` 后，现有 `SelBg`（235）作为光标块对比弱，故新增评论专用光标色，保持清晰。为减少字段，可采用 `CommentCursorBg` + 现有 `Body` 做前景不行——在深蓝上白色需显式设置，故带 `CommentCursorFg`。
- 辅助函数：现有 `fg`/`bgc` 只接受 256 色十进制。扩展（或新增 `fgHex`/`bgHex`）让颜色值同时支持 `#rrggbb`：
  - 实现方式：统一解析函数 `sgrFg(c)` / `sgrBg(c)`：若 `c` 以 `#` 开头且长度为 7 十六进制，解析 r,g,b 输出 `\033[38;2;r;g;bm` / `\033[48;2;r;g;bm`，否则走 `38;5;c`。`fg(c,s)` 用 `sgrFg(c)+s+"\033[39m"`，`bgc(c,s)` 用 `sgrBg(c)+s+"\033[49m"`。`render.go` 的 `sgrBgOpen` 同样支持 `#rrggbb`（返回 `\033[48;2;r;g;bm`），以便 `applyBg` 对注释行高亮仍可用（若 `CommentLine` 仍是 256 色也能工作）。
  - `editorCursorRow` 当前手写 `\033[48;5;`，改为通过 `bgc`/`sgrBg` 或辅助函数输出（支持 hex），并在光标 cell 上设置 `CommentCursorBg` + `CommentCursorFg`，其余文字用 `CommentFg`（见下）。
  - 评论卡片正文前景：现有 `Body`（dark 252/light 236）在新底色上可读；为语义清晰可新增 `CommentFg`（dark `#e6edf3`，light `#1f2328`）或复用 `Body`。为满足“配套调整文字可读”，设计决定新增 `CommentFg` 并在卡片正文与编辑器输入文字使用。已解决评论正文仍用 `Dim`/现有灰；折叠摘要仍用 `CommentFold` 与 `Body`/`Dim`。
  - `CommentMeta` 用于边框标题中的 `✎ review comment` / `✎ comment` 以及树页评论计数颜色（`tree.go` 使用 `CommentMeta`），tree 页计数原本是 109/25，改成 hex 后 tree 也会变蓝（`#79c0ff`/`#0969da`）；需要检查是否合适：tree 的评论计数使用 `CommentMeta` 属于“评论元信息色”，改为 GitHub 链接蓝仍可读且主题一致，保留；若需更保守可只让评论卡片使用新字段而 tree 保留旧色，但增加字段。决定保留 `CommentMeta` 用于两者，颜色选择与旧 109（亮蓝）和 25（深蓝）相近。
- 主题字段注释更新；`style.go` 顶部注释说明颜色值可为 256 色索引或 `#rrggbb`。
- 备选：保留 256 色近似（如 234 对应 `#161b22`、255 对应 `#f6f8fa`）——256 色近似在部分终端不准且用户明确要求参考 delta 的 GitHub 底色，采用 true-color。

### D3：编辑器渲染复用卡片框逻辑

- 抽出共享的 box row 渲染函数（或让 `renderCommentCardRow` 与新增 `renderEditorRow(d diffDisplay, width int)` 共用 `commentBoxBodyRow(text, width, bg, fg, border)`、`commentBoxTopBorder(titleText, loc, width, ...)`、`commentBoxBottomBorder(width)`），保证卡片与编辑器边框、底色、宽度填充完全一致。编辑器行直接按 `d.cardRow` 和 `m.editor` 当前状态渲染；不再需要 `viewEditor(rows,width)` 和 `splitForEditor`。
- 编辑器标题行沿用既有 `╭─ ✎ comment  path · new 2 ────╮`；卡片标题行沿用 `╭─ ✎ review comment  · new 2 ────╮`。
- 编辑器光标单元格使用 `CommentCursorBg`/`CommentCursorFg`，其余输入文本用 `CommentFg`，内部底色 `CommentBg`；所有输入行背景填满到右边界（与卡片测试约束一致）。

## Risks / Trade-offs

- [每次编辑按键重建 `diffDisplay` 的性能] → diff 显示列表构建是 O(lines + cards)，文件行数通常几百到几千；现有每次折叠/解决/保存也重建，且编辑输入已同步调用 ensure/sync；若出现卡顿可在 `editorHeight` 未变时仅更新 editors rows 宽度/光标，不影响设计正确性。
- [true-color 与旧测试的 `\x1b[48;5;` 断言冲突] → 更新评论相关测试断言为 `\x1b[48;2;r;g;bm`（`#161b22` → `48;2;22;27;34`，`#f6f8fa` → `48;2;246;248;250`），并保留非评论主题测试。
- [极小终端下内联编辑器无法同时显示目标行和编辑器] → `editorHeight` 上限与视口 clamp 保证不越界；空间不足时优先当前输入行（编辑器内部 `e.off` 滚动）与目标代码行可见；框架高度不变。
- [tree 页评论计数颜色随 `CommentMeta` 变为 hex] → 视觉仍为蓝色，测试 `TestTree...` 若断言旧 256 色需同步更新；如不希望 tree 改变可单独为 tree 计数保留旧色，风险低。
- [悬停卡片使用 `CommentHoverBg` 后现有 `TestCursorHighlightAndHover` 等断言] → 只影响评论卡片悬停断言；diff 行悬停仍用 `HoverBg`。

## Migration Plan

无持久化迁移。实现顺序：颜色辅助函数 → 主题字段 → 卡片/编辑器渲染适配 → 内联显示列表与视口 → 测试与文档更新。回滚：还原 `diffDisplay`/`rebuildDiffDisplay`/`viewDiff` 与主题字段即可。
