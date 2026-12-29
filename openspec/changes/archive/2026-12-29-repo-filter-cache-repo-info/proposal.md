# Proposal

## Why

仓库选择页过滤每输入一个字符都会 `refreshRows` → `filteredRepoNodes` → `repoMatches`，对每个仓库重复 `strings.ToLower(n.Entry.Info.Rel)` 和 `strings.ToLower(n.Entry.Info.Name)`（`repo_picker.go:140-141`），同时对树结构做全量重建。扫描得到的仓库相对路径/名称在本次扫描结果内不会变化；成熟工具（列表过滤器）在查询变化时复用预先小写化的可匹配字段，避免每次按键重复转换全部条目。

## What Changes

- 为仓库过滤缓存每个仓库条目的已小写相对路径与名称（随扫描/重新扫描/过滤重置生命周期建立），`repoMatches` 直接查缓存，不再逐字符重复 ToLower。
- 过滤语义与结果（匹配仓库集合、分组保留、排序与行构建）保持不变。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

（无；本 change 通过 `repo-picker` 的 ADDED 需求补充过滤匹配性能约束）

## Impact

- 代码：`internal/ui/repo_picker.go`（repoPickerState 缓存字段、`repoMatches`/`filteredRepoNodes`/`refreshRows`、扫描结果安装点）。
- 测试：新增/补充回归测试验证过滤结果与原实现一致（含大小写、非 ASCII 路径），重扫描后缓存反映新条目。
- 不影响其他模块与 CLI。
