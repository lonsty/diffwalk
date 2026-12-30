# Proposal: diff 页按行号跳转

## Why

README 的 Limitations 第一条就是“No jumping to a line or symbol — this is a reviewer, not an editor”。审查大文件（整文件模式或大 diff）时，评论、agent 回复或 grep 结果给出的是文件行号（如 `src/foo.go:412`），现在只能在 diff 里逐行或半页寻找。vim、less、meld、VS Code 等成熟工具都支持输入行号直接跳转（vim/less 的 `:N`、`Ngg`）。diffwalk 已经解析并缓存了每行的 old/new 行号（`diffMeta`），补一个行号跳转成本低、收益直接。

## What Changes

- `internal/ui/textinput.go`：`textInputKind` 新增 `inputDiffJump`，并接入统一切换（`activeModal` 的 `modalTextInput` 自动覆盖）；新增 `applyDiffJumpKey`（只接受数字 rune，最多 6 位；`Enter` 确认跳转、`Esc` 取消；复用 `editLineInput` 的左右/退格/删除/Ctrl+U 行编辑；非数字输入忽略但消费，页面快捷键不触发）。
- `internal/ui/model.go`（`diffState`）：新增 `jumpOpen bool` 与 `jumpInput string`（或 `lineInput`）；`closeDiff`、`openDiff`、`diffReload`、`diffStartSearch`、`resetTransient` 时关闭并清空。
- `internal/ui/diff.go`：`diffStartJump`（diff ctx `:` 键）、`diffJumpToLine`（优先精确匹配 new 行号，其次 old 行号，跳过 continuation 行；命中则 `diffCur = logicalLine(i)`、`ensureDiffCursorVisible` 并关闭输入；未命中关闭输入并状态栏提示 `line N is not in this diff`）；空输入 Enter 视为取消。
- `internal/ui/pagespec.go`：diff 页 `Badge` 在 `jumpOpen` 时显示 `line <input>`；`Hint` 在跳转输入态显示输入提示（type line number / ⌫ delete / ⏎ jump / esc cancel）。
- `internal/ui/keymap.go`：新增 `diff-goto-line`（`:`）条目与 footer 上下文 hint 条目；README 键位表自动生成，README 说明段落与 Limitations 更新（行号跳转已支持，symbol 仍不支持）。
- 测试：`internal/ui/diff_jump_test.go` 覆盖 `:` 打开输入、数字输入、Enter 跳到 new/old 行号、continuation 归一化、未命中提示、Esc 取消、空输入取消、非数字被吞、编辑器/搜索态不冲突、badge/hint 文案；更新 keymap dispatch 测试键列表。

## Assumptions

- 用户不可达，自行决定使用 `:` 键（vim/less 惯例，当前未占用）与状态栏 badge；只支持文件行号（diff 渲染行号），不做符号跳转；未命中只提示不跳最近行。
