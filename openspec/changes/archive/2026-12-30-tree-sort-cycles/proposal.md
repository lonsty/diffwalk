# Proposal: 文件树排序切换（名称 / 改动量 / 状态）

## Why

当前文件树固定按目录优先、名称升序排列，审查大改动集时无法把改动最大的文件或新增/未跟踪文件排到前面。成熟工具（lazygit 的 files 面板排序、magit 的 `--sort`、GitHub PR Files changed 的排序）都允许按改动量或状态切换排序。名称序（默认）继续保留，目录优先结构不变，仅改变同一目录内的子节点顺序。

## What Changes

- `internal/diff`：`BuildTree` 保持名称序；新增 `SortTreeBy(nodes []*TreeNode, cmp func(a, b *TreeNode) bool)`（或 `BuildTreeOrdered(files, order)`）在同层重排节点（目录仍优先、文件/目录内部按比较器），并在比较器中按 `FileEntry` 的 `Added+Deleted`/`Status` 比较；`PruneTree` 保持现有“不重排、复用 base 节点”的契约，因此排序在 `BuildTree` 阶段完成，`m.baseTree` 缓存需以排序键为一部分（`baseTreeKey` 加入 sort 状态，排序变化时重建骨架）。
- `internal/ui`：树页新增排序循环键（未占用键选 `o`：`o` 循环 `name → changes → status → name`，与 git/lazygit 惯例一致；当前 keymap 无 `o` 绑定）。`changeListState` 增加 `treeSort treeSortOrder`，`rebuild()` 构建/缓存骨架时按排序应用；树标题或 footer hint 显示当前排序（如 `sort: changes`），仅非默认排序时显示以保持默认界面零变化；help/README/`--help` 由 keymap 单一来源生成（`tree-sort` 条目：Keys `o`，Short `sort`，Long…）。
  - `changes` 排序：每层目录优先，其后按 `Added+Deleted` 降序，平局按名称升序；零改动（如纯重命名、二进制）排后。
  - `status` 排序：按状态字母序（A/M/D/R/?，或固定有意义顺序：Added、Modified、Deleted、Renamed、Untracked，平局名称升序）。
  - 排序与路径过滤、review-state 过滤（`u`）、低关注显示（`a`）、折叠目录、光标保持（重建后按路径把光标留在同一节点，参考 `restoreFilterAnchor` 思路）和 `n/N` 跳转兼容；排序状态跨 reload 保留，不写入存储（纯视图状态）。
- 文档：README 树键位表（自动生成）、树说明段落补充排序行为。
- 测试：`internal/diff` 排序函数各比较器与目录优先/稳定性；`internal/ui` 按键循环、同层顺序断言、过滤组合、光标保持、代码块树骨架缓存随排序失效、标题/hint 文案、文档一致性（README keymap 含 `o` sort 行）。

## Assumptions

- 用户不可达，自行决定 `o` 键（未占用）与三态循环、状态顺序 A→M→D→R→? 与 changes 降序平局名称序。
- 不改存储与 CLI；默认 `name` 排序与既有渲染逐字节不变（既有参考测试保护）。
