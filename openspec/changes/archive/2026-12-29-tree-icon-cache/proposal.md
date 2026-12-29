# Proposal: 文件树行图标按路径缓存

## Why

`renderRow`（`internal/ui/tree.go`）每个可见文件行每帧调用 `iconFor(f.Path, m.opts.Icons)`：内部 `filepath.Base`、`filepath.Ext`、`strings.ToLower` 及两次 map 查找，纯函数结果只依赖路径与 Icons 开关。滚动/悬停/重绘时同一批行被反复渲染，每帧都重复路径解析。成熟文件树（lazygit、nvim-tree 等）按节点缓存图标查找结果。

## What Changes

- 在 `changeListState` 增加 `iconCache map[string]string`（path -> 图标），`rebuild()` 在文件集变化时重建；`renderRow` 通过 helper 取图标，缓存缺失（直接构造测试模型）时现场计算并按需回填。
- 图标结果与原 `iconFor` 完全一致（含 Icons 关闭时返回空格）。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `terminal-ui`: 文件树行图标按路径缓存复用，渲染不再每帧重复路径解析，显示不变。
