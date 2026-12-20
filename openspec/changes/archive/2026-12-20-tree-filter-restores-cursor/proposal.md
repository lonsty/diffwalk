# Proposal

## Why

在文件树按 `/` 过滤时，每次输入字符或清除过滤都会把光标重置到第一行。用户过滤查找后按 `Esc` 清除过滤，光标也回到顶部而不是过滤前的位置；与成熟模糊查找（fzf/编辑器文件跳转）的习惯相反，也打断审阅流程。

## What Changes

- 进入过滤输入（`/`）时记住进入前的文件路径（光标所在行对应的节点）与行号；输入过程中保持当前光标在有效范围并尽量跟随同一路径。
- 清除过滤（`Esc` 在输入态或保留态、backStep 清除）后恢复过滤前的光标行（若该路径仍存在于树中），并同步视口使其可见；若过滤前的路径不再存在则回退到 clamp 后的有效位置。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `terminal-ui`: 统一文本输入 / 文件树页面补充过滤清除后的光标恢复。

## Impact

- `internal/ui/tree.go`、`internal/ui/textinput.go`、`internal/ui/back.go`、`internal/ui/model.go`: 增加过滤前光标记忆状态与恢复逻辑。
- 测试：过滤后退回原光标行、无匹配清除后恢复原行。
