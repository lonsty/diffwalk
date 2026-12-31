# Design

- `internal/diff/diff.go`：
  - `SortOrder` 新增 `SortLow`、`SortReviewed`、`SortUnreviewed`；`NextSort` 改为 `name -> changes -> status -> low -> reviewed -> unreviewed -> name`；新增 `PrevSort`（反向循环，供 `O` 使用）；`Label()` 返回 `low`/`reviewed`/`unreviewed`。
  - `SortTree` 在现有 `switch order` 增加 `SortLow`（`LowAttention` true 在前）、`SortReviewed`（`Reviewed` true 在前）、`SortUnreviewed`（`Reviewed` false 在前），其余仍按 `Name` 升序。
  - `SortTreeRecursive` 对非 `SortName` 同样递归。
- `internal/ui/tree.go`：`treeSortKey` 按 `k` 区分 `o`（`NextSort`）与 `O`（`PrevSort`），光标锚定逻辑不变。
- `internal/ui/keymap.go`：`tree-sort` 的 `Keys` 改为 `"o O"`、`ReadmeKeys` `` `o` / `O` ``、`Long` 改为 `"cycle file sort: name / changes / status / low / reviewed / unreviewed (O cycles backwards)"`、`Bindings` 绑定 `o` 与 `O`。README 键位表经 `UPDATE_README=1` 重新生成。
- `internal/ui/model.go`：`treeSort` 注释更新。
- `internal/ui/pagespec.go`：`treeSortHint` 已用 `Label()`，无需改。
- 测试：新增 `internal/diff` 排序用例（low/reviewed/unreviewed 顺序、tie 按 name、目录仍在前、PrevSort 反向循环、Label）；`internal/ui/tree_sort_test.go` 扩展循环到 6 种、`O` 反向、页脚 hint 新标签、README 键位行断言；既有断言同步新循环。
