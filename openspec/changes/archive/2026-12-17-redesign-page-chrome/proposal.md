# Proposal

## Why

当前各页面的 header、footer 与信息层次只达到“可用”：标题栏以 `diffwalk` 品牌开头并堆叠统计、快捷预设与 refs，footer 是全量键位平铺（80 列即被截断，`?` 提示反而不可见），状态提示滥用青色强调色，ref picker 缺少位置读数，仓库选择页与 Claude 会话页在正文首行重复标题/路径。这些都是成熟终端应用（lazygit、btop、k9s、fzf、vim/less）已经给出更清晰做法的展示信息。

## What Changes

- **Header 信息层次**：标题去掉 `diffwalk ›` 品牌前缀，改为页面优先的上下文段（`tree › 3 files · 1 reviewed · 1 hidden › [2-dot]`）；统计与模式使用中性/暗色，模式以 `[2-dot]`/`[3-dot]` 徽标呈现；树页在低关注文件被隐藏时始终显示隐藏数量，`a` 展开后显示低关注数量。
- **Ref chips**：右侧块改为带快捷键键帽的可交互选择器 `s ‹main› → t ‹working tree›`（参考 fzf/lazygit 在交互点标键位）；chip 名称改用主体色（减少青色滥用），保留 `‹…›` 与下划线语义；点击 `s`/`t` 键帽与点击 chip 等效，命中区与键帽+chip 的渲染列一致。
- **Claude 会话页右块**：不再显示与当前页无关的 ref chips，改为显示当前仓库目录概要（`~/path/repo`），并支持帮助覆盖层继承。
- **Tree 正文细节**：已审阅文件行增加固定的 `✓` 标记列（GitHub PR Viewed 复选框的终端等价），仍保留暗色；所有列表行宽度稳定。
- **Footer 键帽样式与主提示**：键位提示统一为 btop 式键帽（键名加粗主体色，说明暗色），仅保留各页 4–7 个主按键，其余指向 `?`；header 输入态（`3` 输入 n）由框架显示上下文提示 `type n  ⏎ apply  Esc cancel`；diff 搜索/评论编辑器保留各自上下文提示。
- **状态栏 notice 中性化**：临时提示改用主体色而非青色强调色；错误/加载颜色不变，优先级不变。
- **Ref picker**：右侧 tail 补上当前位置 `cursor/total`；列头在 `/` 过滤时显示匹配计数 `matched/total`；footer 增加 `s/t side` 提示。
- **正文去重**：仓库选择页去掉与 header 路径重复的正文扫描根行（空状态说明仍提扫描根）；Claude 会话页去掉与标题重复的 `running Claude sessions` 正文首行；两处视口前缀相应归零，鼠标行映射同步。
- **Help**：footer 提示与键帽样式同步；帮助正文暂不新增过滤（留待后续）。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `terminal-ui`: 统一页面框架的 header 信息层次、chips 键帽、模式徽标、隐藏计数、footer 键帽与上下文提示、状态栏临时提示中性色、无重复正文首行，以及 ref picker 位置/过滤计数与仓库/Claude 页正文去重。
- `ref-quick-picks`: 顶部区块 header 标题去品牌前缀、chips 前显示 `s`/`t` 键帽且 chip 名称使用中性主体色。
- `claude-session-send`: 会话选择器页面去掉重复标题首行，右块显示当前仓库目录概要且不显示 ref chips。
- `page-spec`: 明确页面提示为声明式可含格式化的键帽文本，框架不再统一包裹暗色；状态栏优先级与声明驱动不变（场景补充）。

## Impact

- `internal/ui/layout.go`：`pageTitle` 去品牌、新增模式/统计段样式；`scaffold` 直接输出各页已格式化 hint；`statusBarText` notice 颜色改 Body；`headerChips`/`refChip`/`refChipZones` 增加 `s`/`t` 键帽并调整命中区；chips 名称色改 Body。
- `internal/ui/pagespec.go`：各页 `Hint` 改为键帽格式（新增键帽辅助函数），tree 标题增加 hidden/low-attention 统计与模式徽标，claude 页 `Right`/`Chips` 改为仓库目录且无 chips，ref picker 增加 `Tail`。
- `internal/ui/tree.go`：已审阅文件行 `✓` 标记列；`viewTree` 标题统计辅助。
- `internal/ui/repo_picker.go` / `internal/ui/claude_sessions.go`：去掉重复正文首行与对应视口前缀。
- `internal/ui/picker.go`：列头过滤计数与位置 tail 数据。
- `internal/ui/quickpick.go`：chips 渲染与命中区、header 输入态提示。
- 测试：相关 chrome 断言更新（`pagespec_test.go`、`ui_test.go`、`status_test.go`、`hover_test.go`、`repo_picker_test.go`、`quickpick_test.go`、`comment_export_test.go` 等），新增 header hidden 计数、chips 键帽命中、picker 位置/过滤计数、正文去重后鼠标映射测试；README 截图/键位说明同步。
