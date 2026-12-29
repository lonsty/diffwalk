# Design

## Context

见 `proposal.md` 的 Why。`repoPickerState` 持有 `tree []*repoNode`（repoNode 含 Entry.Info.Rel/Name）。`repoMatches(n, q)` 每次 `strings.ToLower` Rel 与 Name；`filteredRepoNodes` 递归遍历所有节点；每次按键 `refreshRows` 从 `p.tree` 重新生成 `p.rows`。

## Goals / Non-Goals

**Goals:**

- 过滤查询每次按键不再重复 ToLower 全部仓库条目；复用预计算字段。

**Non-Goals:**

- 不改模糊匹配为其他规则（保持大小写不敏感子串）。
- 不改分组行生成/y 轴命中/鼠标交互。

## Decisions

- 在 `repoPickerState` 增加 `lowerInfo map[string][2]string`（key repoNode 的稳定标识 Path 或 Entry.Info.Path → {lowerRel, lowerName}），扫描结果安装（`reposScannedMsg` 处理、进入新扫描根）时构建；`repoMatches` 改为从缓存取。若缓存缺失（直接构造测试模型）现场计算并回填。
- 备选：在 repoNode 上存字段 → 改变结构体并需在构造点设置；map 缓存更局部。
- 失效：`buildRepoTree`/`reposScannedMsg` 安装新树时清空重建；过滤查询变化不失效。

## Risks / Trade-offs

- [缓存与树节点不同步] → map key 用 repoNode 路径（唯一），新树构建时重建 map；测试直接构造 rps.tree 时缺失现场回填。
- [内存] → 与仓库条目数量同量级。

## Open Questions

（无）
