# Design

## Context

见 `proposal.md` 的 Why。`rebuild()` 当前对每个文件做 `strings.Contains(strings.ToLower(f.Path), q)`；`q` 已经小写化一次，但每个路径在每个按键都重新 `ToLower`。`m.files` 只在 reload 时变化。

## Goals / Non-Goals

**Goals:**

- 过滤输入时避免对全部路径重复 ToLower，过滤结果保持一致。

**Non-Goals:**

- 不改过滤语义（子串、大小写不敏感）、不改树构建/折叠逻辑。
- 不引入增量 tree diff（保持每次全量重建树，只消除重复 ToLower）。

## Decisions

- 在 `changeListState` 增加 `lowerPaths map[string]string`（path -> lowercase），由 `rebuild` 在 `m.files` 变化时（文件数量或缓存缺失/路径集合不匹配）懒重建；过滤比较用缓存值。
- 更简单的实现：在 `applyReloadResult`/`reload` 装载 files 后构建 `lowerPaths`；`rebuild` 仅读。文件列表变化只发生在 reload，清空/替换缓存即可。
- 备选：在 `diff.FileEntry` 上存 LowerPath → 改变领域模型结构并需保持各构造点同步，放弃。

## Risks / Trade-offs

- [缓存与 m.files 不同步] → 只在文件列表装载点重建缓存；测试直接改 `m.files` 的场景可回退逐条 ToLower（缓存缺失时懒建）。
- [内存] → 每文件一个字符串，量级与现有 `files` 列表相当。

## Open Questions

（无）
