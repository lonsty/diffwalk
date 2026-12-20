# Proposal

## Why

上一改动让文件树路径过滤在清除后恢复过滤前光标，但仓库选择页的 `/` 过滤仍会在每次输入、删除和清除过滤时把光标归零。两个页面的过滤输入行为不一致，用户过滤后 Esc 清除会回到列表顶部。

## What Changes

- 仓库选择页过滤输入打开时记住过滤前光标所在仓库或分组目录的标识（rel/名称）；输入或删除过滤字符期间保持光标在当前可见行范围内而不归零。
- 通过 `Esc` 清除过滤（输入态或保留态）后恢复过滤前的行（按节点标识匹配，找不到时按记录行号夹紧），并同步视口。
- 保留过滤（Enter）后仍可在列表上导航；从仓库进入并返回时过滤已清除。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `repo-picker`: 仓库选择页过滤输入补充清除后的光标恢复。

## Impact

- `internal/ui/repo_picker.go`、`internal/ui/textinput.go`、`internal/ui/back.go`: 过滤锚点状态与恢复逻辑。
- 测试：过滤清除恢复原行、锚点消失回退、输入期间光标合法。
