# Design

## Context

`pageSpec`（见 `openspec/specs/page-spec/spec.md`）已让各页声明 Title/Right/Quick/Hint/Tail/Status/View/Keys/Hover/Mouse，框架 `layout.go` 的 `scaffold()` 负责组装 header、分隔线、正文与 footer。当前视觉与信息层级问题集中在声明内容与少量共享渲染：

- `pageTitle` 固定以 `" " + bold(fg(Accent, "diffwalk"))` 开头，之后用 ` › ` 连接各段（所有段 `Body` 色）。
- `treePageSpec.Title` 输出 `tree › N files · M reviewed`，低关注隐藏数仅在全部文件被过滤时显示；`compareLabel` 作为普通段。
- `headerChips()` 渲染 `‹src› → ‹dst›`，`refChip` 名称用 `theme.Chip`（即 Accent 青色）；`refChipZones` 只计算 chip 本身区间。
- 状态栏 `scaffold()` 对 `Hint` 统一包 `fg(theme.Dim, " "+hint)`；`statusBarText()` 的 notice 用 `theme.Accent`。
- `repoPickerPageSpec` 正文首行是扫描根路径（`viewRepoPicker` 写死 `rootLine`），header 右侧 `summaryRight` 也是同一路径；`claudePageSpec.Right` 在 `m.repo != nil` 时显示 chips，而该页与 ref 无关；`viewClaudePicker` 正文首行写死 `running Claude sessions`。
- `pickerPageSpec.Tail` 返回 `""`；列头仅显示 ` branches /filter`，不显示匹配数。
- `tree.go renderRow` 对已审阅文件仅用暗色，未加显式标记。

约束：`pageSpec` 模型与框架高度稳定（header 1 行 + 分隔线 + 固定 body + 分隔线 + footer 1 行）不变；`pageSpec` 的 `TestHeaderNarrowFallbackOrder` 等对 header 三块与回退顺序的契约不变；不更改任何键位绑定（键位一致性作为后续独立 change）。

## Goals / Non-Goals

**Goals:**
- header 信息层次：页面上下文优先、无品牌前缀、统计/模式弱化并用 `[2-dot]` 徽标、隐藏/低关注计数始终可见、chips 前带 `s`/`t` 键帽且名称中性色。
- footer：btop 键帽样式（声明提供已格式化文本）、每页只列主按键、上下文输入提示、notice 中性色。
- 各页正文去重（repo/claude）、tree 已阅 `✓` 标记、ref picker 位置与过滤计数。
- 全部改动保持现有高度、命中一致、无键位语义变化；临时提示仍 3 秒消失、错误优先级不变。

**Non-Goals:**
- 不改按键行为与键位表（`n/N` 语义、`i` 收敛到菜单、`d` 确认、`y/Y` 改名等属后续 `keymap-consistency` change）。
- 不改 diff 正文渲染、评论卡片、编辑器外观。
- 不引入边框面板 / 命令面板 / 双行 footer（lazygit 式大改不在本次范围）。
- 不新增 help 过滤。

## Decisions

### D1：标题去品牌并区分信息层级

- `pageTitle(segs ...string)` 去掉 `diffwalk` 前缀，直接以第一段作为主标题（`Body` 色加粗）？——保留现状 `pageTitle` 由调用方传段：改为 `pageTitle` 不自动加 `diffwalk`，首段 `bold(Body)`，后续段 `Dim`（原 `Body`）。各页 `Title` 现有调用 `m.pageTitle("tree", stats, m.compareLabel())` 改为把模式段单独传格式化后的 `[2-dot]` 徽标（如 `segmentBadge("[2-dot]")`：`Faint` 方块括号 + `Dim` 文本）。为了让窄屏回退仍按顺序截断左侧，标题仍是一段字符串。
- 统计（`N files · M reviewed`、`N hidden`、`N repos`、`N sessions`）用 `Dim`；主标题（`tree`/`diff`/`refs`/`repos`/`claude`/`help`）用 `bold(Body)`；细节（diff 文件名/模式）维持 `Body`。
- 兼容测试：`pagespec_test.go` 断言 `title` 含 `"tree"` 与 `"files ·"`（保留）；`quickpick_test` 断言 header 含 `"diffwalk"`（更新为含 `"tree"`）；`compare_test` 断言含 `"2-dot"`（保留 `[2-dot]` 中含该子串）。

### D2：树页隐藏与低关注计数

- `counts()` 已有 `files, reviewed, lowAttention`（`files` 在 `showAll=false` 时不含低关注文件）。`treePageSpec.Title`：
  - `!m.showAll && lowAttention > 0`：追加 `· N hidden`（`Dim`）。
  - `m.showAll && lowAttention > 0`：追加 `· N low-attention`。
- `footer` 的 `a` 提示根据 `showAll` 或隐藏数变化？保持简洁：`a show hidden` / `a hide hidden` 动态文本（让用户知道当前动作），不影响主提示结构。

### D3：ref chips 带键帽与命中区

- 渲染：`headerChips()` 从 `‹src› → ‹dst›` 改为 `sKey + " " + src + " → " + tKey + " " + dst`，其中 `sKey`/`tKey` 用与 quick 键帽一致样式 `bold(fg(theme.Body, "s"))`（但 `s`/`t` 不是上标；用 `s`/`t` 普通字母键帽，或方括号？成熟应用（lazygit 面板头）用 `s` `t` 直标；这里用 `bold(Body)` + 后接空格）。箭头及括号用 `Faint`，chip 名称用 `Body`（非 `Chip`/Accent），`@hash` 保留 `Hash` 色、` ~N` 保留 `Dim`，外框 `‹›` 保持 `Faint` + `underline`。
- 命中区 `refChipZones()` 返回的源/目标区间必须覆盖键帽+chip 整体（点击键帽或 chip 都打开 picker）：`start = width - 1 - vw(chips)`，`srcLo=start`，`srcHi=start+vw(sKey+" "+src)`，`dstLo=srcHi+vw(arrow)`，`dstHi=dstLo+vw(tKey+" "+dst)`。`refChipZones` 的现有测试 `TestChipZonesMatchRenderedColumns` 基于 `stripANSI` 中 `‹`/`›` 位置计算，会随渲染变化更新为匹配新布局（或保留 `‹` 位置逻辑并验证 zones 覆盖键帽）。
- hover 高亮 `refChipStyled` 仍对 chip 本体（含键帽？）应用 `HoverBg`：对整体 `sKey+" "+chip` 包背景，保持宽度稳定。
- 仓库选择页 `Chips=false`，`Right` 仍为 `summaryRight`（`Dim`）；Claude 页：改为 `Chips: false`，`Right` 用 `m.repoDirSummary()`（显示当前仓库目录，`shortHome(m.repo.Dir)`；`m.repo == nil` 时显示 `summaryRight`）。`helpPageSpec` 通过 `underlyingPageSpec()` 自动继承。

### D4：footer 键帽与状态栏样式

- 新增共享渲染辅助（如 `keyHint(keys, desc string) string`）：`bold(fg(theme.Body, keys)) + " " + fg(theme.Dim, desc)`；或更紧凑 `bold(Body, key) + fg(Dim, " "+desc)`；多组用两个空格分隔。各页 `Hint` 返回已格式化字符串（使用 keyHint），不再由 `scaffold` 套 `fg(Dim)`。`scaffold` 在 status 为空时直接用 `" "+hint`（若 hint 空则空）。
- `statusBarText()` notice 颜色从 `theme.Accent` 改为 `theme.Body`。
- header 输入态提示：`treePageSpec.Hint`（或框架统一）在 `m.hdr == headerEditing` 时返回 `keyHint("type n","⏎ apply  Esc cancel")` 形式——实现放在 `treePageSpec.Hint` 最前判断 `m.headerEditing()`，返回对应上下文提示；也可在 `scaffold` 中若 `spec.Hint` 已能读到 `m` 状态则不需要框架改动（`Hint` 已接收 `model`，直接判断即可）。因此框架不需要额外上下文 API；`Hint` 返回值已格式化。
- 各页主提示（只列主按键，其余 `?`）：
  - tree: `↑↓ move  ⏎ open  Space reviewed  a show hidden  c compare  s/t ref  ? help`（超过 7 项时按宽度裁剪是本页既有行为——`bar()` 只裁剪右侧 tail，不会裁剪 hint 左侧；保持简短）。
  - diff: `↑↓ move  / search  [ ] hunk  J/K file  m comment  ? help`（`y export`/`Y send` 是否保留？现有测试 `TestDiffFooterShowsHintAndCount` 断言 `m comment`/`y export`/`Y send`；为满足 spec 中“diff 页页脚 MUST 提示 m 评论、y 导出与 Y 发送”需保留这三项；则主提示可 `↑↓ move  m comment  y export  Y send  ? help` 或 6 项含 `/ search`）。为不破坏既有 spec（评论与导出键位要求 diff 页页脚提示 `m`/`y`/`Y`），保留 `m comment  y export  Y send` 及 `? help`，其余减少。
  - picker: `↑↓ move  Tab column  / search  ⏎ pick  s/t side  Esc cancel`
  - repo: `↑↓ move  ⏎ open  Tab fold  r rescan  ? help  q quit`
  - claude: `↑↓ move  ⏎ send  r rescan  Esc cancel`
  - help: `↑↓ scroll  Esc close`
- 检测既有测试断言字符串（`TestHelp...` 无 footer 断言；`TestStatusBarDiff...` 断言 `m comment` 存在；`TestNoticeAutoExpires` 断言 footer 含 `move`）。

### D5：ref picker tail 与过滤计数

- `pickerPageSpec.Tail`：根据聚焦列计算 `cursor/total`（`col 0` 用 `bcursor+1/len(visibleBranches())`，`col 1` 用 `ccursor+1/len(commits)`，空列表 `0/0`），格式 ` %d/%d `（与 diff 尾部风格一致，右侧 `bar` 显示）。`pagespec_test` 中 picker `Tail != ""` 断言更新。
- `viewPicker` 列头：当 `p.filter != ""` 时分支列头追加 ` %d/%d`（匹配数/总数；`len(vis)` 是已过滤后的可见分支数，`p.branches` 总数）。`p.searching` 时保留 `/filter_` 输入显示，计数同样显示。
- 视口前缀仍为 1（列头一行），不改变鼠标映射。

### D6：正文去重与视口映射

- `repoPickerPageSpec`/`viewRepoPicker`：删除 `rootLine` 写入；空状态说明保留（`no repositories found` 与 `scanned <root> up to two group levels deep` 已含 root）。`repoPrefixLines()` 从 1 改为 0；`repoViewport` 随之 `listRows` 增加一行。所有依赖 Y 偏移的测试（`TestRepoPickerHoverUsesHoverBg` 注释/行号、`hover_test` 的 Y=4 等）更新为新的 body 首行（Y=2）。
- `claude_sessions`：删除 `root := ... running Claude sessions` 行；`claudeViewport()` 前缀从 `1`/`2` 改为 `0`（空会话/错误说明通过 `CenterBlock` 和状态栏承载；`err` 现在显示在状态栏而非正文，可保持前缀 0）；空会话时 `CenterBlock` 仍从 body 第 0 行开始。`hoveClaudeAt` 与 `handleClaudeMouse` 使用 `claudeViewport()` 自动适配。
- `TestStatusBarShowsErrorsInFooterNotBody` 断言 `bodyFirstLine` 不变——repo 页空状态时 body 第一行现在是 `no repositories found`（原先是 rootLine），该测试对 repo 只断言 footer 包含 scan failed 且 body 不含；`repoPickerModel` 空目录测试需检查 `no repositories found` 仍在 view（中心块，在首行之后）。确保 body 第一行不为空（空列表时 `CenterBlock` 从首行开始）。
- `tree.go` 已阅标记：在 `renderRow` 文件行走廊加固定标记列：在 icon 后或 status 前加 `✓`/空格（宽 2 列 `✓ ` 或 ` ✓`）。为保持列对齐，所有非目录文件行都输出同一宽度标记（已阅 `✓`，未阅 ` `）。颜色用 `m.theme.Reviewed`。行宽仍由 `lineBuilder` 加总；`b.Width()` 增加标记宽度，`fill` 不超宽。测试 `ui_test`/`hover_test` 的宽度一致性测试需通过（使用统一宽度标记即可）。状态列 `M/A/D` 保持不变。

### D7：换行/裁剪与宽度

- 新 `s`/`t` 键帽和 `✓` 标记都参与 `vw()` 宽度累加；`computeHeader`/`refChipZones`/`quickZones` 保持同源计算，测试断言命中一致。

## Risks / Trade-offs

- [改动 footer 提示文本导致现有测试大量断言失败] → 已逐文件列出受影响断言（`status_test.go`、`comment_export_test.go`、`pagespec_test.go`、`quickpick_test.go`、`ui_test.go`、`hover_test.go`、`repo_picker_test.go`），实现时同步更新并保持语义；新增上下文提示与 hidden 计数测试。
- [chips 键帽加宽导致窄屏下 chips 保留到最后的契约更难满足] → `computeHeader` 已有回退顺序；键帽与 chips 一起作为右侧块，宽度增加 4 列（`s ` + `t `），在 `TestHeaderNarrowFallbackOrder` 中更新阈值并确保持续保留直到最后。
- [repo/claude 正文前缀归零后鼠标行映射偏移] → 复用 `viewport.prefix` 统一计算，改完跑 `viewport_test.go`/`hover_test.go`/`picker_focus_mouse_test.go` 并新增针对 repo/claude 的点击/悬停行号断言。
- [`✓` 标记让文件行宽度变化，可能破坏 `TestRowsWidthStable` 类测试] → 标记列所有文件行宽度一致（未阅用空格）；运行全部宽度相关测试验证。
- [notice 改 Body 色可能与普通文本区分不明显] → notice 仍有 3 秒优先显示与优先级替换，颜色仅去强调色滥用；如需要可后续用 Dim 之外的 `Bold`。

## Migration Plan

纯 UI 展示调整，无数据/持久化/CLI 变化，回滚即还原代码。
