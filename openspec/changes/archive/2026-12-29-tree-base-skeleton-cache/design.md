# Design

缓存：`baseTree []*diff.TreeNode`（完整、按排序顺序的文件/目录树，节点 `File *FileEntry` 指向 `m.files` 的元素）与 `baseTreeKey uint64`。

指纹：遍历 `m.files` 计算 FNV-1a（覆盖 `Path`、`Status`、`LowAttention`、`Added/Deleted`? low-attention 不影响 baseTree 结构（结构只由 Path 决定，但文件节点 File 指针索引依赖 files 顺序）。结构只由 Path 列表决定，所以 key 覆盖 len + 每个 Path 字节。Reviewed 变化不影响结构（File 指针指向同一元素，Reviewed 读取得最新值）。
- 如果测试修改了 `m.files[i].Path`，key 改变 → 重建 baseTree（正确）。
- 如果 `applyReloadResult` 替换 `m.files` 为同路径列表但新元素：旧 baseTree 的文件节点 `File` 指针指向旧切片元素（失效！）。所以 `rebuild` 还需检查 `m.files` 底层数组是否变化；由于 `applyReloadResult` 赋值 `m.files = res.files`，旧 `m.tree` 的 File 指针也指向旧切片——旧实现每次 rebuild 重建树用新 `&files[i]`。所以缓存必须在 reload 后失效。方法：在 `applyReloadResult`（以及测试里构造新 model 或改 files）调用 `m.invalidateBaseTree()`。测试里 `testModel` 新建 model 无缓存；直接修改 `m.files[i].Path` 后 rebuild 会因指纹变化重建。若测试替换 `m.files = []diff.FileEntry{...}` 长度/路径变化会触发；同路径同长度新 slice 较少见。为稳妥，key 包含 `&m.files[0]` 地址（`unsafe`? 不行）。可以在 `rebuild` 中检查 baseTree 是否存在且 `len==len(files)` 且每个 baseTree 文件节点的 `File` 指针 == `&m.files[i]`？O(N) 但无分配，可接受且可靠：遍历 baseTree 文件节点验证其 `File` 在 `m.files` 范围内且 `&m.files[i] == n.File`——文件节点的 `&files[i]` 指针直接可比较。这检查 O(N) 但比 BuildTree 便宜得多（无分配）。
  - 但 baseTree 中文件节点顺序是排序后的（按 Path），不是 files 下标顺序。检查：记录每个文件节点的 index？可在 `TreeNode` 无 index 字段；用 map path→i？分配。或用 `filesPtr := &m.files[0]` 指针范围检查 `n.File` 是否落在 `[&files[0], &files[len-1]]` 且对齐到元素大小……太 hacky。
  - 更简单：`invalidateBaseTree()` 在 `applyReloadResult` 调用（它替换 m.files）；其它 `rebuild` 调用者（filter、toggle、showAll、tests）只改内容或 Reviewed，不改切片底层。测试里 `m.files = append(...)` 或直接赋值同长度新切片少见——但 `testModel` 每次新建 model。`model_test.go` 中可能有 `m.files = ...` 后 rebuild。为覆盖，可在 `rebuild` 时比较缓存 key（len + 所有 Path 哈希），加上 reload 路径显式失效。若某测试替换同路径同长度新切片，指针会指向旧切片——旧实现文件节点 `File` 指向新切片；新实现会错。可接受风险？需要 grep 测试确认。
- 剪枝函数：`func filterTree(base []*diff.TreeNode, keep func(*diff.FileEntry) bool) []*diff.TreeNode`：
  - 对目录：递归剪枝 children；若结果非空，新建 `&diff.TreeNode{Name, Path, IsDir: true, Expanded: true, Children: pruned}`；保留原 `Expanded`? baseTree 目录 `Expanded` 始终 true；`rebuild` 之后用 `collapsedDirs` 设 Expanded=false（现有逻辑）。
  - 对文件：直接返回原节点（其 File 指针含最新 Reviewed 等）。
  - 无可见文件的目录被剪除，与 BuildTree(visible) 结果一致（BuildTree 只包含 visible 文件，空目录不存在）。
  - 排序：baseTree 已按目录优先/名称排序，剪枝后保持顺序。
  - `Annotate` 在剪枝树上计算 Files/Reviewed（目录新节点）。
- `iconCache`/`lowerPaths` 缓存逻辑不变（按 len 比较）。
- 输出一致性：文件节点的 Name/Path/File 与 BuildTree 构造的相同（slice 路径相同）；目录节点 Name/Path 相同。目录 `Expanded` 由 `collapsedDirs` 决定。

验证：对照测试 `TestRebuildMatchesBuildTree`：对多组 files/过滤/showAll/revFilter 比较 `rebuild()` 结果（rows 树签名、Annotate 计数）与旧 `diff.BuildTree(visible)` 路径逐项一致。
