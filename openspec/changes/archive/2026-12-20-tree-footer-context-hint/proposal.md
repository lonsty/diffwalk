# Proposal

## Why

文件树页脚的 `Space` 提示固定写 `reviewed`，但光标在目录行时 `Space` 实际行为是折叠/展开目录（键位表帮助文案已注明 `toggle reviewed (on a directory: fold it)`）。页脚提示与当前行实际动作不一致，新用户容易误以为目录行也能一键标记审阅。

## What Changes

- 文件树页脚 `Space` 提示按光标行类型切换：文件行显示 `Space reviewed`，目录行显示 `Space fold`；光标无效或树为空时回退为 `reviewed`。
- 不改变任何键位与行为：目录行 `Space` 仍折叠/展开目录，文件行仍切换已审阅标记。
- 仅当页脚处于树页空闲提示时切换；过滤输入态、header 输入态、错误/加载/临时提示等既有优先级不变。
- 键位表 `Long`、帮助页、`--help`、README 无需改动（帮助文案已说明目录行的折叠语义）。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `terminal-ui`: 文件树页脚 `Space` 键帽提示跟随光标所在行类型显示 `reviewed` 或 `fold`。

## Impact

- `internal/ui/pagespec.go`: 树页 `Hint` 中 `tree-reviewed` 提示按 `m.currentNode()` 是否为目录选择 `reviewed` / `fold`。
- 测试：`internal/ui/pagespec_test.go` 或新增用例覆盖文件行/目录行提示与 `Space` 行为不变。
