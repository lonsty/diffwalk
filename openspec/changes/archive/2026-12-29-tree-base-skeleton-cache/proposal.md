# Proposal: 过滤/切换时复用基础文件树骨架

## Why

`rebuild()` 每次（过滤输入 `typing`、`a` 低关注开关、`u` 已读过滤切换、`Space` 切换已读、打开文件自动标记已读）都从 `m.files` 重新 `diff.BuildTree(visible)`：为每个可见文件分配文件节点、为每层目录分配目录节点并排序（`BenchmarkBuildTree`：2000 文件约 250KB、2.9k allocs）。其中目录骨架与路径字符串在 `m.files` 不变时完全稳定，只有可见文件集合在变。缓存完整（无过滤）树骨架后，rebuild 只需按当前过滤条件剪枝并复用节点，不再为每个文件重建/排序。

## What Changes

- 在 `changeListState` 增加 `baseTree []*diff.TreeNode`（完整文件树，仅 `m.files` 内容变化时重建——长度变化或 reload 替换 `m.files` 时清空，`rebuild` 中检测 `len(baseTree)` 与 `len(files)`/树根不匹配则重建；更稳妥：`rebuild(base bool)` 或 `invalidateBaseTree()` 在 `applyReloadResult` 与测试直接改 files 时由 `rebuild` 用指纹/指针判断）。
  - 简化可靠方案：`baseTree` 缓存以 `m.files` 的切片数据比较指纹（长度 + 首尾 path + 源切片指针? Go 无法取 slice 指针可靠……可用 `&m.files[0]` 地址 + len）。测试中 `m.files[i].Path = ...` 修改后调用 `m.rebuild()`，地址与 len 不变但内容变了——指纹不可靠。
  - 替代：既有测试和 reload 都会调用 `rebuild()`；从 `m.files` 重建 baseTree 与剪枝的成本差主要在目录排序和节点分配。可让 `rebuild()` 增加一个参数或独立方法：reload 路径调用 `rebuildFull()` 重建 baseTree；交互过滤/toggle 调用 `rebuild()` 复用 baseTree。测试直接修改 files 后调用 `rebuild()` 的会失效——需测试走 `rebuildFull` 或 detect。
  - 更安全：`rebuild()` 不缓存 baseTree；而优化 `diff.BuildTree` 剪枝后的可见树构建：`applyFilter` 从上一轮 `m.tree` 无法恢复被过滤掉的文件。所以仍需要 baseTree。
  - 指纹方案：维护 `m.baseTreeKey` = 由 `m.files` 计算（长度 + 各 Path/Status 哈希? O(N) 但无分配）——每次 rebuild 扫一遍 files 计算 FNV 哈希（便宜、无分配、~10ns/file），与缓存 key 对比；不一致才重建 baseTree。`m.files[i].Reviewed` 不应影响 baseTree 结构（Reviewed 是 *FileEntry 指针，共享，无需重建）。
  - 剪枝：从 baseTree 深拷贝目录节点（每个目录仍分配 1 个节点；文件节点可复用 `File` 指针但需新建 `TreeNode`？文件 TreeNode 含 Name/Path/File；可复用原节点指针若不改 Expanded（文件无 Expanded）。目录需要新节点因为 Expanded 与 Children 可变。文件节点可直接复用 baseTree 中的节点指针，但其父目录 Children 切片需新建。为此 BuildTree 文件节点可共享。目录节点的 `Name/Path` 共享字符串。
  - 这样每次 rebuild 只为可见目录分配节点（远小于文件数），文件节点零分配；排序无需重做（移除不可见后保持原序）。
- `collapsedDirs` 逻辑不变。
- 输出、行顺序、目录计数与旧实现逐字节一致。

## Assumptions

- 以现有 `TestBuildTree*`、`TestTree*`、`TestRenderRow*`、`TestViewTree*` 与新对照测试验证。
