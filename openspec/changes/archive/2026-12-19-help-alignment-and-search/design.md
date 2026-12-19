# Design

## Context

- 键位文案由 `internal/ui/keymap.go` 单一键位表派生到页脚、帮助页、`--help` 与 README 键位表；评论编辑器的实际按键处理在 `internal/ui/comment_editor.go`（`Enter` 保存、`Shift+Enter`/`Ctrl+J` 换行、`Ctrl+S` 保存）。
- help 页正文由 `helpKeymapLines()`（键列 `fill(k, 15)`）与 `repoStatusLegend()`（键列 `fill(k, 8)`）拼接，后者对超过 8 列的键不补齐。
- 统一文本输入在 `internal/ui/textinput.go`：`textInputKind`（tree 过滤、diff 搜索、picker 搜索）、`applyTextInput`、`blurTextInput`；模态优先级在 `internal/ui/modal.go` 的 `activeModal()`（help 高于文本输入）；返回阶梯在 `internal/ui/back.go` 的 `backStep`（只处理非输入态）。
- 仓库选择页（`internal/ui/repo_picker.go`）使用 `repoPickerState{tree, rows, cursor, offset}`，`refreshRows()` 调 `visibleRepoRows`；帮助覆盖层（`internal/ui/help.go`）状态为 `showHelp`/`helpOff`/`helpTotal`，按键模态为 `modalHelp`（`updateHelp`）。

## Goals / Non-Goals

**Goals:**
- 键位文案只改键位表一处，帮助页/`--help`/README 由表派生一致。
- help 页所有分区的键位列同宽对齐。
- 仓库选择页 `/` 过滤与帮助页 `/` 搜索沿用统一文本输入规则（Unicode、粘贴、Backspace、Enter 保留、Esc 清空退出、输入态 `?`/`q`/数字为字符、点击失焦保留查询、滚轮照常）。
- 帮助搜索在 help 模态内部处理，不破坏 help 优先级与 `?` 打开/关闭语义；仓库过滤先于退出，纳入返回阶梯。

**Non-Goals:**
- 不改树/diff/ref picker 既有输入行为。
- 不为 Claude 会话页增加搜索（已确认不做）。
- 不修改评论编辑器实际按键处理（仅修正文案与注释）。

## Decisions

### 1. 键位文案修正
- `editor-newline` Long 改为说明 `Ctrl+J` 是终端无法上报 `Shift+Enter` 时的换行回退。
- 原 `editor-save-fallback` 重命名为 `editor-save-alt`（ID 与旧语义脱钩），Long 为与 `Enter` 等价的保存键，不再提 `Shift+Enter`。
- 同步 `comment_editor.go` 顶部按键说明注释与 README 叙述段落；键位表自动生成部分由 `UPDATE_README=1` 刷新。
- 规格中评论编辑器键位说明的「`Ctrl+S`/`Ctrl+J` 为回退」改为准确语义（`Ctrl+J` 换行回退、`Ctrl+S` 保存同义键）。

### 2. help 页「repo status」对齐
- 定义共享键列宽常量 `helpKeyCol = 15`，`helpKeymapLines` 与 `repoStatusLegend`（以及过滤后的帮助行）都用 `fill(k, helpKeyCol)`，说明列固定从第 `3 + helpKeyCol` 列开始。
- `⇡`/`⇣` 在 `vw` 的 arrows 区间按 1 列计算，与终端显示一致。
- 增加测试剥离 ANSI 后断言 repo status 每行说明列起始列相同。

### 3. 仓库选择页过滤（`inputRepoFilter`）
- 状态：`repoPickerState` 增加 `filterMode bool`、`filter string`，命名与 tree 过滤一致。
- 匹配规则：按仓库叶子的相对路径 `Rel` 不区分大小写子串匹配；目录节点在任一后代仓库命中时保留并展开显示（过滤期间不改写节点 `Expanded`，渲染按过滤态视为展开）。
- 行构建：`refreshRows()` 在 `filter != ""` 时递归构建过滤后的 `repoRow`（保留 `Depth/More/Last` 引导线）；过滤变更时重置 `cursor`/`offset` 为 0。
- 统一文本输入：新增 `inputRepoFilter`，`textInputKind()` 在 `pageRepo && rps.filterMode` 时返回；`applyRepoFilterKey` 与 `applyTreeFilterKey` 规则一致；`blurTextInput` 退出过滤态保留过滤。
- 键位表新增 `repo-filter`（`/`，`ctxRepo` 绑定 `model.repoStartFilter`），页脚空闲提示加入 `/ filter`，输入态徽章 `filter`/`filter <query>`、上下文提示复用 `filter-*` 键帽。
- 返回阶梯：`backStep` 在 `pageRepo` 先清过滤（保留在仓库页），无过滤才退出程序；`repo-quit` 文案同步。
- 无匹配：正文显示 `no repositories match "<query>"` 与清除/编辑提示；空仓库列表仍显示原 `no repositories found`。
- 成功进入仓库后清除过滤状态（复制的 `rps` 过滤清空并 `refreshRows`），返回列表时恢复完整列表与折叠状态。

### 4. 帮助页搜索（help 模态内文本输入）
- 状态：`frameState` 增加 `helpSearching bool`、`helpQuery string`（`helpOff`/`helpTotal` 沿用），并在 `feature_units_test.go` 白名单同步。
- 模态优先级：`activeModal()` 仍把 `showHelp` 判为 `modalHelp`（help 高于页面文本输入）；`handleKey` 的 `modalHelp` 分支在 `helpSearching` 时转交 `applyTextInput`，否则走 `updateHelp`。`textInputKind()` 在 `showHelp && helpSearching` 时返回 `inputHelpSearch`（供 `textInputActive()`/`blurTextInput()` 使用）。
- 过滤：`helpLines()` 对键位表条目（键名、`Long`、`Notes`、`Short` 任一不区分大小写包含查询）与 repo status 行（键名或说明包含查询）过滤，仅保留有命中条目的分区标题；无命中时返回说明行而不是空白。查询为空时行为与现状一致（含对齐修复）。
- 输入键：`/` 进入搜索（清空查询、`helpOff=0`）；输入态下可打印字符追加、Backspace 删末 rune、Enter 退出输入保留过滤、Esc 清空并退出输入（不关闭帮助）；`?`/`q`/数字在输入态为字符。非输入态 Esc/q：有保留查询时先清查询并留在帮助，否则关闭帮助；`?` 直接关闭帮助。关闭帮助/打开帮助时重置搜索状态。
- 页脚：help 声明 `Badge` 在 `helpSearching` 返回 `search`（否则继承底层页面）；`Hint` 在搜索输入态显示 `search-*` 键帽，空闲显示 `/ search`、滚动与关闭提示；`Tail` 在有查询时显示 `/<query>` 再加范围读数。
- 鼠标：帮助覆盖层仍只响应滚轮；左键点击在搜索输入态失焦但保留查询，不关闭帮助。滚轮按过滤后行数滚动。
- 键位表新增 help 分区（`secHelp = "help"` / `rmHelp = "help"`）：`help-search`（`/`）、`help-open`（`?`），复用 `help-scroll`/`help-close` 并补齐 `Keys`/`Long`，加入帮助页分区顺序、`--help` 分区与 README 键位表的小节。

## Risks / Trade-offs

- 帮助页过滤是整表扫描（约百条）每次按键重算，可接受；不新增缓存以保持简单。
- 帮助搜索在 `modalHelp` 内处理而非新增模态层级，`textInputKind()` 需先判 `showHelp`，避免底层页面输入态干扰；测试覆盖 `?`/`q` 输入与 Esc 两段语义。
- 仓库过滤在过滤态展开所有命中分支，折叠状态不改写，清过滤后恢复；若用户期望过滤时折叠，可按 `Tab` 后清过滤仍保留原折叠，行为可预测。
- 重命名 `editor-save-fallback` 仅影响内部 ID，无外部兼容承诺。

## Open Questions

无。
