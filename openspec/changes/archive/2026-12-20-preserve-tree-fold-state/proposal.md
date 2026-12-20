# Proposal

## Why

规格要求文件树“记忆折叠状态”，但目录折叠状态只在当前 tree 节点上存在：任何触发 `rebuild()` 的操作（输入/删除路径过滤字符、清除过滤、切换 `a` 低关注显示、重新加载变更列表）都用 `diff.BuildTree` 重建整棵树，所有目录重新变为展开。用户折叠了 `internal/` 后按 `/` 输入过滤或按 `a`，折叠状态就丢失，回到行 0 附近的大列表，打断审阅。

## What Changes

- `model.rebuild()` 在调用 `diff.BuildTree` 前收集当前树中各目录（按 `Path`）的折叠状态，构建后重新应用到同名目录；新出现目录默认展开。
- 折叠状态对所有重建路径生效：路径过滤输入/Backspace/Esc 清除、`a` 显示低关注、重新加载变更列表（`r`/`R`/切换 ref/比较模式）。重新加载后目录路径仍存在则保留折叠，目录消失则自然丢弃。
- 不改变仓库选择页（repo picker）的过滤语义（其过滤显示行独立于 `Expanded`）。
- 同步规格与测试。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `terminal-ui`: 文件树 `rebuild()` 后按目录路径恢复折叠状态（过滤输入、清除过滤、低关注切换、重新加载）。

## Impact

- `internal/ui/model.go`: `rebuild()` 保存/恢复目录 `Expanded`。
- 测试：`internal/ui/tree_filter_test.go` 或新增回归测试；`openspec/specs/terminal-ui/spec.md` 文件树页面要求补充。
