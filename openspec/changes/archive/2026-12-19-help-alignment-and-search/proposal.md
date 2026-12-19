# Proposal

## Why

三处已确认的界面缺陷与缺口：
1. `Ctrl+S` 的键位文案把终端兼容性原因归到了错误的键上（`Shift+Enter` 是换行，无法上报 `Shift+Enter` 时换行的回退是 `Ctrl+J`；`Ctrl+S` 只是与 `Enter` 等价的保存键），帮助页、`--help` 与 README 都沿用了这句错误说明。
2. help 页「repo status」块的键名列用 8 列填充，`(no commits)`（11 列）与 `A ? M D R`（9 列）溢出，说明列向右错位。
3. 统一文本输入已经覆盖 tree 路径过滤、diff 搜索与 ref picker 分支搜索，但仓库选择页与帮助页没有搜索：仓库列表可能很长却只能逐行移动；帮助页在键位表变长后也只能逐行滚动。

## What Changes

- 修正评论编辑器的键位文案：`Ctrl+S` 说明为与 `Enter` 等价的保存键；`Shift+Enter` 说明终端无法区分时可用 `Ctrl+J` 换行；同步 README 叙述与代码注释，`--help`/README 键位表由键位表重新生成。
- 对齐 help 页「repo status」块：键名列改用与键位表分区一致的固定列宽，所有说明列起点一致；`⇡`/`⇣` 按 1 列宽计算。
- 仓库选择页增加 `/` 过滤输入态：按仓库名或相对路径不区分大小写子串过滤，保留命中仓库的祖先分组目录并展开，无匹配时正文显示说明；纳入统一文本输入（可打印 Unicode、粘贴、Backspace、Enter 保留过滤、Esc 清空并退出），页脚左侧徽章显示 `filter <query>`、上下文键帽提示与 tree 过滤一致；返回键先清过滤再退出程序；鼠标点击列表区失焦保留过滤。
- help 覆盖层增加 `/` 搜索输入态：按键名或说明不区分大小写子串过滤键位表行，命中时保留命中的条目及其分区标题，并保留「repo status」块；纳入统一文本输入与 `activeModal()` 优先级（help 模态内的文本输入仍由 help 层级拥有，输入态下 `?`/`q` 等为字符）；页脚徽章显示 `search <query>`，无匹配时显示说明；关闭帮助或 `Esc` 清空搜索并退出输入；滚动按过滤后行数计算。
- 同步更新键位表文案、README 与相关规格（`terminal-ui`、`repo-picker`、`review-comments`）；不保留旧的键位文案兼容。

## Capabilities

### New Capabilities

### Modified Capabilities

- `terminal-ui`: help 页对齐与 help 内 `/` 搜索（含统一文本输入与模态优先级扩展）、仓库选择页 `/` 过滤与统一文本输入扩展、返回导航与键帽提示同步。
- `repo-picker`: 仓库选择页过滤输入行为与无匹配说明。
- `review-comments`: 评论编辑器键位说明（`Ctrl+S` 与 `Ctrl+J` 的准确语义）。

## Impact

- 代码：`internal/ui/keymap.go`、`internal/ui/help.go`、`internal/ui/textinput.go`、`internal/ui/modal.go`、`internal/ui/back.go`、`internal/ui/model.go`、`internal/ui/pagespec.go`、`internal/ui/mouse.go`、`internal/ui/repo_picker.go`、`internal/ui/comment_editor.go`、`internal/ui/picker.go`（如需共享 fuzzy/子串过滤助手，保持现有行为）；`README.md`。
- 测试：新增 `internal/ui/help_search_test.go`（对齐、help 搜索、仓库过滤），更新 `internal/ui/feature_units_test.go`、`internal/ui/keymap_single_source_test.go`、`internal/ui/modal_precedence_test.go`、`internal/ui/textinput_test.go`、`internal/ui/back_navigation_test.go`、`internal/ui/repo_picker_test.go`。
- 文档：`README.md`（键位表自动生成；叙述补充仓库选择页与帮助页搜索）。
