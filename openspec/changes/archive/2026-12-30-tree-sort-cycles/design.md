# Design

## diff 层

```go
type SortOrder int
const (
    SortName SortOrder = iota
    SortChanges
    SortStatus
)

// ReorderTree returns a copy of nodes (shallow copy of slices, same node
// pointers) with each level sorted: directories first, then the order
// comparator. SortName keeps the existing BuildTree order.
func SortTree(nodes []*TreeNode, order SortOrder) []*TreeNode
```

- `changesLess(a, b *TreeNode) bool`：文件按 `a.File.Added+a.File.Deleted` 降序，平局 `a.Name < b.Name`；目录按目录内合计 `Files/Reviewed`？目录无改动汇总字段，目录之间比较用目录名（或目录下后代改动总和——计算一次后代总改动 `dirChanges` 无现成字段，可在 `SortTree` 内递归求和传入比较器；为简单稳定，目录之间仍按名称，只有文件按改动/状态排序）。说明：不同目录不可比改动量，保持目录名序可预测。
- `statusLess`：状态排位 `A=0, M=1, D=2, R=3, ?=4`（未知按 9），平局名称升序。
- `SortTree` 递归每层：先按 `IsDir` 分组（目录在前），各组内用 `sort.SliceStable` 按比较器；返回新切片不改共享 base。
- `PruneTree` 不改：它按 base 顺序保留，base 已是排序后的树，故 prune 后顺序自然保持。

## UI 层

- `changeListState` 增加 `treeSort diff.SortOrder`。
- `m.rebuild()`：`filesTreeKey` 加入 status/Added/Deleted（排序相关字段），缓存过期条件再加 `m.baseTreeSort != m.treeSort`。新增字段 `baseTreeSort diff.SortOrder`。构建时 `m.baseTree = diff.SortTreeRecursive(diff.BuildTree(m.files), m.treeSort)`（SortName 等价 BuildTree；目录节点拷贝后替换 Children，不改共享基础节点）。
- `treeSortKey`：`m.treeSort = nextSort(m.treeSort)`；记住当前节点路径（`currentNode()` 的 Path），调用 `m.rebuild()`，再按路径恢复光标行（找 `m.rows` 中 `Node.Path == path` 的行，找不到夹紧到 0..len-1，同步 `offset` 使其可见）。
- keymap：`{ID: "tree-sort", HelpSec: secTree, ReadmeSec: rmTree, Keys: "o", ReadmeKeys: "`o`", HintKey: "o", Short: "sort", Long: "cycle file sort: name / changes / status", Usage: true, Ctx: ctxTree, Bindings: []keyBinding{bindKey(model.treeSortKey, "o")}}`。
- footer：`treeSortHint(m)` 仅非默认排序时返回 `hintWithDesc("tree-sort", "sort: "+label)`，默认 `name` 返回 `skip` 项（`hintItem.skip` 由 `hintGroupItems` 剔除且不写分隔符），保持默认 footer 宽度不变，100 列终端不挤掉 `? help`。
- README 树键位表由 `UPDATE_README=1` 生成；树说明段补充三态行为。

## 测试

- `internal/diff/diff_test.go`：`SortTree` changes/status/name 顺序、目录优先、平局名称、不改输入切片。
- `internal/ui/tree_sort_test.go`：`o` 循环 name→changes→status→name；同目录文件顺序断言；路径/review 过滤下顺序；光标留在原节点；骨架缓存随排序重建（`baseTreeSort`）；footer hint 文案 `sort: …`；文档一致性（README keys 含 `` `o` `` 行）；树默认排序渲染不变。
