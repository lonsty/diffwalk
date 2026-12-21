# Design

## Context

模型以 `source`/`target` 两个 `git.Ref` 表示比较两端；`ReviewIdentity` 由两端 ref 派生 scope；`ListChanged`/`FileDiff`/diff 加载都通过 `DiffRange(mode, base, head)`。picker 只有单端选择（`s`/`t` 各开一次）与分支列/提交列两种列。

## Goals / Non-Goals

**Goals:**
- 单 commit 与连续 commit 成为与 ref 范围并列的一等比较对象，具有独立 scope、评论、审阅标记、基线与 chip。
- 复用现有 diff 管线：commit 区间仍以 `source=oldest^`、`target=newest` 两个固定 commit ref 表示，不改变 `ListChanged`/`FileDiff`/`ComputeOutdated`。

**Non-Goals:**
- 非连续 cherry-pick 子集；快捷栏新按钮；重写 ref 范围语义。

## Decisions

- `model` 增加 `rangeKind`（ref / commit / commits）与 `rangeOldest`/`rangeNewest`/`rangeCount`；`setCommitRange` 计算 `oldest^`（根 commit 用 `git.EmptyTreeHash`，merge 取第一父）并写入 `source`/`target` 固定 commit。`Ref.Rev()` 对仅有 `Commit` 的 ref 返回该 commit（修正此前只有 Branch 才返回 Rev 导致把 commit ref 当 working tree 的问题）。
- `effectiveCompare()` 对 commit 比较始终返回 two-dot；`reloadInput` 携带 `rangeKind`；`rangeKindName()` 返回 `commit`/`commits` 写入 scope kind。
- 统一 picker 三种模式（`pickerModeRange/Commit/Commits`）：
  - range：保留原双列、列头、分支过滤、`Enter` 设当前端、双击分支默认值。
  - commit/commits：全宽提交行；顶部行显示模式、分支、`1 range · 2 commit · 3 commits` 与实时预览（`preview commit <short>` 或 `preview <oldest>..<newest> (N commits)`）。
  - 选择：`v` 切换选区（初始为光标行），移动扩展；鼠标在 commit/commits 模式按下开始拖动、跨行移动扩展、松开若跨多行应用区间；`Shift+点击` 扩展；双击应用单 commit；`Enter` 应用当前选择或光标单 commit。
- chip：`commitRangeLabel()` 有值时 `headerChips()` 渲染单个 `rangeChipSpan`（`r` 键帽 + `‹commit abc123›` / `‹abc..def›`）；`refChipZones` 仅返回该 chip 区间；点击按当前 kind 打开对应 picker 模式；hover 映射到 `hoverChip=1`。
- CLI：`deriveScopeRange` 处理 `--commit REF`（`RangeCommits(REF,REF)`）与 `--commits OLDEST..NEWEST`（`RangeCommits`），两者互斥；按 `ReviewIdentity(two-dot, base, head)` 与 TUI 生成相同 key。

## Risks / Trade-offs

- commit 比较的 source 是合成的父 commit（可能是空树 hash），会作为范围键的一部分保存在数据库中；这是预期且稳定的，因为同一 commit 总是同一父。
- 拖动选区跨过未加载页时只对已加载行生效；与分页加载配合时靠 `maybeMoreCommits` 继续拉页。
