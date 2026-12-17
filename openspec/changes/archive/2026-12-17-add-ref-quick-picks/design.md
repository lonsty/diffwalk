# Design

## Context

动机见 proposal.md。现状与约束：

- 页面框架在 `internal/ui/layout.go` 的 `scaffold`：目前为标题栏 + 分隔线 + 主体 + 分隔线 + 页脚，`hdrH=2`。`bodyHeight()` = `height - hdrH - footH`。`viewport.go` 的 `bodyLineAt` 用 `y-2` 将屏幕行映射到正文行；`listIndexAt` 基于页面前缀行数映射列表行，渲染与鼠标命中必须一致。
- 各页面用 `scaffold` 组装：`tree.go` 的 `viewTree`（前缀为项目根及状态/提示行，`treePrefixLines()`）、`diff.go` 的 `viewDiff`、`picker.go` 的 `viewPicker`（前缀 1 列表头）、`repo_picker.go` 的 `viewRepoPicker`（`repoPrefixLines()`）、`help.go` 的 `viewHelp`。
- 标题栏右侧 ref chip 命中由 `refChipZones()` 计算；`handleMouse` 在 `mouse.go` 中先处理标题行 chip 再分派到各页。
- 源端/目标端由 `model.source`/`model.target`（`git.Ref`）表示，`reload()`/`reloadCmd()` 重新读取变更列表；`Resolved(repo)` 填充短 hash 与落后分支 tip 的距离。零值 `git.Ref{}` 为 working tree。
- 默认基线识别在 `git.Repository.AutoBase()`：`origin/main`、`origin/master`、`origin/HEAD`、当前分支 upstream、本地 `main`/`master`。
- 键位路由：`handleKey` 先处理 help/搜索输入态，再按页面分派；数字键未被既有页面占用；`handleMouse` 处理 chip 后分派。

## Goals / Non-Goals

**Goals:**
- 所有单仓库页面共享标题栏 + 快捷栏两行顶部区块；仓库选择页同位置显示扫描摘要；切页不跳动。
- 快捷栏三项固定键位：默认基线到 working tree、`HEAD~1` 到 working tree、最近 `n` 个提交（可输入 n，默认 1）。
- btop 风格的低调快捷键视觉：上标键帽亮/标签暗、固定间隔、激活下划线、悬停提亮、无背景块；窄终端裁剪不换行。
- 文件树页键盘/鼠标触发、激活态、可用性与去重规则、正确 ref chip 显示。

**Non-Goals:**
- 不修改 ref picker 双列选择器本身与比较模式、忽略规则、审阅状态存储。
- 不做用户自定义快捷项或持久化 `lastN`。
- 不增加其他常用 ref 项（用户明确先不加）。

## Decisions

### 1. 快捷项与固定键位

`internal/ui/quickpick.go` 定义 `quickPick{key int; label string; source, target git.Ref; active, editing bool}` 与 `computeQuickPicks(repo, lastN)`：

| 键 | 标签 | 源端 | 目标端 |
|---|---|---|---|
| `1` | 基线名（`AutoBase()`） | 默认基线 | working tree |
| `2` | `HEAD~1→wt` | `HEAD~1` 解析为当前分支+提交 | working tree |
| `3` | `last <n>`（默认 `last 1`） | `HEAD~n` 解析为当前分支+提交 | `HEAD` 解析为当前分支+提交（无 `~N`） |

- 键位固定为 1/2/3，不随前置项隐藏而重编号；`quickEntry(key)` 按键查找。
- 可用性：`rev-list --count HEAD` 判断历史，`HEAD~n` 需 `count > n`；`AutoBase()` 为空则无基线项。请求的 `lastN` 不可用时 `3` 仍显示为输入入口（不携带源端），以便用户输入其他 n。
- 去重按 `rev-parse` 解析后的两端 commit 比较，保留先出现者；被去重的 `3` 保留输入入口。
- `active` 由 `refreshQuickPicks()` 比较当前两端解析后的 rev；`New` 与 `reload`/`reloadCmd` 完成后重算。
- `lastN` 默认 1，输入成功后更新并重算；不持久化。

### 2. 公共顶部区块

- `layout.go` 的 `scaffold` 保持单行 header + 分隔线：`hdrH = 2`（不再有第二行）。header 由 `quickpick.go` 的 `computeHeader(title)` 布局为三块：左 title、中 quick 块、右 ref chips（仓库选择页为扫描根）；quick 块与 chips 之间用 ` │ ` 分隔。
- 快捷按钮块只属于 `pageTree`（且非 help 覆盖）；其他页面 `segs` 为空，header 只显示 title + ref chips（repo picker 为扫描根）。通用“每页声明自己的 header/footer/快捷键”的设计作为后续独立 change。
- 窄屏回退：`avail = width - 1 - vw(right) - vw(sep) - vw(title) - 1`，从右到左截断 quick 按钮段直到装得下（`shown` 个），`shown==0` 时整块隐藏；之后左 title 由 `clip(title, width-rbw-2)` 截断（保底 1 列）。ref chips 始终完整。
- `quickZones()` 由 `computeHeader` 同步给出当前可见按钮的列区间；`renderHeaderWithTitle` 与 `quickZones` 共用 `computeHeader`，鼠标命中与渲染一致。
- `bodyHeight()` 不再额外减行；`viewport.bodyLineAt` 回到 `y-2`；`treePrefixLines()` 为 1（仅项目根）。

### 3. 视觉与命中布局

- 上标键帽映射 `⁰¹²³⁴⁵⁶⁷⁸⁹`；渲染：键 `Body`+bold（中性白），标签 `Dim`，每按钮 `键 + " " + 标签`，按钮间固定 3 空格。激活项标签仅 `Body`+bold（无下划线、无背景）；悬停标签 `Body`；不使用主题强调色、背景块或边框。
- `quickZones()` 与 `computeHeader` 共用 `quickBarSegments()`：宽度统一由 `vw()` 实测上标等字符宽度，不假设 1 列。
- 悬停/点击在 `model.update` 的 `tea.MouseMsg` 分支最前面由 `handleQuickMouse` 处理（所有单仓库页面，Y=1）；帮助页只做悬停不触发；仓库选择页无按钮；picker 搜索态点击忽略。鼠标事件随后才进入各页逻辑。

### 3b. 输入态与 tree 页触发（header 行）

- `quickEdit/quickN` 表示 `3` 的输入态；`model.handleKey` 在 help/搜索分流之前拦截为 `quickNInput`：只收数字（最多 3 位）、`backspace` 删除、`Enter`（空输入按 1）校验 `n < count` 后 `refreshQuickPicks` 并应用 `last n`、`Esc` 取消。越界或非法时写 `notice`，不重载。
- 输入态下 `3` 的标签渲染为 `last <输入值或 1>▏`，渲染与命中区间同步用同一段函数。
- 数字键仅在 `pageTree` 通过 `tryQuickKey` 处理（`3` 打开输入态，`1/2` 立即设两端并 `reloadCmd`）；diff、ref picker、help、repo picker 不响应快捷项。`handleQuickMouse` 与 `quickButtonAt` 同样限定 `pageTree`。
- 触发后 `notice = "quick pick: <label>"` 作为反馈。

### 5. 文档与测试

- `help.go` 的 tree 段、`cmd/diffwalk/main.go` usage、`README.md` 描述共享顶部区块、`¹²³` 键与 `³` 的 n 输入。
- 测试覆盖：三项集合/键位/标签、历史不足与基线缺失隐藏、去重、`last n` 输入（默认/取消/越界）、上标宽度与 `quickZones` 渲染一致、激活与悬停样式、只有 tree 页显示并响应快捷按钮、其他页面 header 高度恒定且不响应、窄屏回退顺序、仓库选择页摘要；同步更新既有鼠标行号测试（hover/viewport/model）。

## Risks / Trade-offs

- [上标字符在不同字体宽度不一致导致命中偏移] → 全部用 `vw()` 实测宽度，测试断言渲染区间与 `quickZones` 一致。
- [header 信息拥挤] → 快捷块在窄屏按从右到左逐级让位，title 最后截断；高度固定，切页不跳动。
- [其他页面数字键语义] → 快捷按钮只在 tree 页显示和响应，其他页面保持原有数字键行为。
- [显示完整顶部区块会增加公共框架复杂度] → 统一在 `scaffold` 一处绘制，页面不再各自处理。
