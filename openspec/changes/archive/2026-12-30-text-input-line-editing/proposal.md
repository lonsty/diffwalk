# Proposal: 统一文本输入的光标编辑键

## Why

diffwalk 的六个文本输入（文件树路径过滤、diff 搜索、ref picker 分支搜索、仓库选择过滤、Claude 会话过滤、帮助页键位搜索）目前只支持 Backspace（删末尾字符），输入或修改查询时只能从头退格重打。成熟终端阅读器与 TUI（less/fzf/rg/git grep 的交互输入、vim 命令行、btop、lazygit）都支持在输入行内移动光标与行内编辑。项目已经为评论编辑器实现了一套 readline 风格编辑语义，列表输入框应复用同一套键位习惯，使全工具编辑体验一致。

本改动把这些输入框迁移到一个共享的 `lineInput` 行编辑器：光标可左右移动（`←`/`→`、`Ctrl+A`/`Ctrl+E`、`Home`/`End`、`Ctrl+←`/`Ctrl+→`、`Alt+B`/`Alt+F`）、在光标处插入（含粘贴多 rune）、`Backspace`/`Delete`/`Ctrl+W`/`Alt+Backspace` 删除光标前词、`Ctrl+U` 删除到行首；输入内容与过滤结果、badge、tail、空状态、恢复锚点等既有行为保持一致。

## What Changes

- `internal/ui/textinput.go`：新增 `lineInput` 值类型（`text string, cursor int // rune index`）及方法：`set/clear/insertRunes/insertString/backspace/deleteForward/moveLeft/moveRight/moveHome/moveEnd/moveWordLeft/moveWordRight/deleteWordBackward/deleteToStart`；`dropLastRune` 等旧路径被替换。
- 六个文本输入的状态字段追加 `cursor int`（树过滤、diff 搜索、repo 过滤、Claude 过滤、help 搜索、picker 过滤），进入输入态时 `cursor = runeLen(query)`，以光标处插入/删除替换现有“末尾追加/删末尾”逻辑；每次内容变化后触发原有的过滤/刷新（`rebuild`、`refreshSearch(true)`、`refreshRows`、`clampCursor`、`loadCommits`）。
- 键位：`applyTextInput` 对新键（`left`/`right`/`ctrl+b`/`ctrl+f`/`home`/`ctrl+a`/`end`/`ctrl+e`/`ctrl+left`/`ctrl+right`/`alt+b`/`alt+f`/`delete`/`ctrl+d`/`ctrl+w`/`alt+backspace`/`ctrl+u`）执行编辑操作并吞掉，页面快捷键仍不触发；`Enter`/`Esc`/`Backspace` 行为不变。
- 过滤输入态的空状态/提示保持既有文案；`--help`、帮助页、README 的键位表补充输入编辑键说明（单一来源 `keymap.go` 增加一条 `input-edit` 说明条目，仅帮助页/README 展示，不进页脚）。
- 测试：新增 `internal/ui/text_input_edit_test.go` 覆盖六类输入的光标移动/行中插入/行中删除/词删除/行首删除/粘贴/esc 清除/enter 保留；更新受影响的旧测试（若原先假设只能改末尾字符）。

## Assumptions

- 用户不可达，自行决定：`Ctrl+U` 在输入框中为“删除到行首”（readline 习惯），`Ctrl+W` 删除前一个词，`Ctrl+D` 为删除光标处字符（readline 语义），`Ctrl+A`/`Ctrl+E` 行首/行尾；不新增剪贴板 kill/yank 逻辑到列表输入（评论编辑器已有）。
- 光标不显示在标题/输入文本中（与现有一致，避免改动渲染宽度测试）；状态仅影响编辑语义，不改变过滤匹配与持久化。
