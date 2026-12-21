# Proposal

## Why

从仓库选择器进入某个仓库后返回时，列表光标与滚动位置被重置到首行，用户在大型仓库列表里每次返回都要重新定位上次查看的仓库。

## What Changes

- 进入仓库前记住当前行对应的节点（相对路径与节点类型）；返回仓库选择器时按该节点恢复光标行并滚动到可见，节点已不存在时回退到安全范围。
- 进入仓库仍清除列表过滤并重建完整列表；记忆只在仓库选择器内有效。

## Capabilities

### New Capabilities

无。

### Modified Capabilities

- `repo-picker`: 返回仓库选择器时定位到进入前的仓库行。

## Impact

- `internal/ui/repo_picker.go`：记住并恢复仓库选择器的光标节点与滚动位置。
- `internal/ui/repo_picker_test.go`：返回定位的回归测试。
- 规格 `repo-picker` 更新。
