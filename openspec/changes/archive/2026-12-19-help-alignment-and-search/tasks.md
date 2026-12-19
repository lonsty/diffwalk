# Tasks

## 1. 文案与帮助页对齐

- [x] 1.1 `internal/ui/keymap.go`：`editor-newline` 的 Long 改为说明 `Ctrl+J` 是终端无法上报 `Shift+Enter` 时的换行回退；将 `editor-save-fallback` 重命名为 `editor-save-alt`（帮助页、`--help`、README 同源）并把 Long 改为与 `Enter` 等价的保存键；`comment_editor.go` 顶部按键说明注释同步修正。
- [x] 1.2 更新 README 叙述段落（Inline comments 小节）中关于 `Ctrl+J`/`Ctrl+S` 回退的说明，使其与键位表一致。
- [x] 1.3 `internal/ui/help.go` 与 `internal/ui/keymap.go`：引入共享键列宽常量（15），`repoStatusLegend` 使用 `fill(k, helpKeyCol)`，与 `helpKeymapLines` 对齐；所有帮助行说明列起点一致。

## 2. 统一文本输入与键位扩展（仓库过滤、帮助搜索）

- [x] 2.1 `internal/ui/textinput.go`：`textInputKind` 新增 `inputRepoFilter` 与 `inputHelpSearch`；`textInputKind()` 在 `pageRepo && rps.filterMode`、`showHelp && helpSearching`（优先于底层页面输入）时返回对应类型；`blurTextInput` 处理两者（退出输入态保留查询）；`applyTextInput` 与 `applyRepoFilterKey`/`applyHelpSearchKey` 实现统一字符追加、`Backspace`、`Enter` 保留退出、`Esc` 清空退出。
- [x] 2.2 `internal/ui/modal.go`、`internal/ui/model.go`：`activeModal()` 保持 `showHelp` 为 `modalHelp`；`handleKey` 的 `modalHelp` 分支在 `helpSearching` 时转交 `applyTextInput`，否则走 `updateHelp`；`textInputActive()` 在帮助搜索与仓库过滤输入态下为 true；`?` 打开帮助时重置帮助搜索状态。
- [x] 2.3 `internal/ui/back.go`：`backStep` 的帮助分支先清已保留查询再关闭帮助；仓库选择页分支先清过滤并 `refreshRows` 再决定退出；仓库过滤/帮助搜索输入态由统一文本输入消费 `Esc`/`q`。
- [x] 2.4 `internal/ui/keymap.go`：新增 `repo-filter`（`/`，`ctxRepo` → `repoStartFilter`）与帮助分区 `secHelp`/`rmHelp` 的 `help-search`、`help-open` 条目，复用/补齐 `help-scroll`、`help-close` 的 `Keys`/`Long` 文案；更新 `repo-quit`/`back`/`tree-filter`/`diff-search`/`picker-search` 等文案提及仓库过滤与帮助搜索；确保帮助分区顺序、`--help` 分区与 README 键位表小节包含 help。

## 3. 仓库选择页过滤

- [x] 3.1 `internal/ui/repo_picker.go`：`repoPickerState` 增加 `filterMode`、`filter`；`refreshRows()` 在过滤时按 `Rel` 不区分大小写子串匹配仓库并保留祖先目录、按过滤态展开构建 `repoRow`（不改写节点 `Expanded`），过滤变更重置 `cursor`/`offset`；`repoStartFilter` 进入输入态；`openRepo`/`backToRepoPicker` 清除过滤；`updateRepoPicker` 薄分发不变（输入态由统一文本输入优先处理）。
- [x] 3.2 `internal/ui/repo_picker.go` 视图与 `pagespec.go`：过滤态 `viewRepoPicker` 无匹配时显示 `no repositories match "<query>"` 与清除/编辑提示；repo picker `Badge` 在输入态显示 `filter`/`filter <query>`，`Hint` 输入态使用 `filter-*` 键帽、空闲加入 `/` 过滤提示；`syncAfter` 继续按 `rows` 同步视口。
- [x] 3.3 `internal/ui/mouse.go`：输入态鼠标点击失焦保留查询对仓库过滤与帮助搜索生效；帮助覆盖层滚轮按过滤后行数滚动，点击不关闭帮助（已有规则保持）。

## 4. 帮助页搜索

- [x] 4.1 `internal/ui/model.go`（或帮助状态单元）：`frameState` 增加 `helpSearching`、`helpQuery`（同步 `feature_units_test.go` 字段白名单）；`helpLines()` 按 `helpQuery` 过滤键位表条目（键名/Long/Notes/Short）与 repo status 行，保留命中条目与分区标题，无命中返回说明行；空查询显示完整且对齐的键位表。
- [x] 4.2 `internal/ui/help.go`、`internal/ui/keymap.go`、`internal/ui/pagespec.go`：`helpKeymapLines()` 支持过滤（供 `helpLines` 复用），帮助页 `/` 进入搜索（清查询、`helpOff=0`）；`updateHelp` 非输入态处理 `/`、Esc/q 先清查询再关闭、`?` 关闭并重置；`helpPageSpec` 的 `Badge`/`Hint`/`Tail` 在搜索输入态与已保留查询下显示 `search` 徽章、`search-*` 键帽与 `/query` 读数；滚动/总数按过滤后行数计算。

## 5. 文档与测试

- [x] 5.1 重新生成 README 键位表（`UPDATE_README=1 go test ./internal/ui/ -run TestReadmeKeymapUpToDate`），并补充 README 中仓库选择页过滤与帮助页搜索的说明。
- [x] 5.2 新增 `internal/ui/help_search_test.go`：repo status 对齐（剥离 ANSI 断言说明列起点一致）、帮助搜索过滤/无匹配/特殊字符输入/Esc 两段/关闭重置、仓库过滤（子树保留、徽章、Enter/Esc、特殊字符、点击失焦、进入仓库清过滤、返回阶梯优先清过滤）；更新受影响测试（`keymap_single_source_test.go` 帮助分区与文案、`modal_precedence_test.go`、`textinput_test.go`、`back_navigation_test.go`、`feature_units_test.go`、`repo_picker_test.go`）。
- [x] 5.3 运行 `gofmt -l .`、`go vet ./...`、`go vet -tags preview ./...`、`go test ./...` 全部通过。
