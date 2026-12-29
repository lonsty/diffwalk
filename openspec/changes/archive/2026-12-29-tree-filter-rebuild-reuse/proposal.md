# Proposal

## Why

文件树路径过滤每输入一个字符都会调用 `rebuild()`，对全部文件重复 `strings.ToLower(f.Path)`（`internal/ui/model.go:666`）并重新构建整棵树；文件树 `rebuild` 在过滤输入期间每个按键都做一次全量大小写转换与建树。成熟工具（如 fzf 的增量过滤、编辑器的文件过滤器）在查询前缀增长时复用上一轮匹配结果，而不是每次全量重新扫描。

## What Changes

- 在文件树路径过滤中缓存每个文件的小写路径（或等价缓存），`rebuild()` 过滤时复用缓存，避免每次按键对所有文件名重复 `ToLower`。
- 过滤输入逻辑仍保持现有匹配语义（大小写不敏感的子串匹配）和树构建结果不变。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

（无；本 change 通过 `terminal-ui` 的 ADDED 需求补充过滤重建性能约束）

## Impact

- 代码：`internal/ui/model.go`（`rebuild` 过滤匹配、必要时新增模型字段）、`internal/ui/changeListState`（若需要缓存 lower path）。
- 测试：新增回归测试验证过滤结果与原有大小写不敏感匹配一致（含非 ASCII 路径），以及过滤输入时对每个文件的大小写转换/匹配成本不随按键重复。
- 不影响其他模块与 CLI。
