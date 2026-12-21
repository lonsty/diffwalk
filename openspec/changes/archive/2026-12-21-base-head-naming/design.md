# Design

## Context

比较对象涉及两层：用户选的两端（原 source/target）与实际参与 diff 的两棵树（原 baseCommit/target）。three-dot 下实际基线是 merge-base，不是用户选的 base。

## Decisions

- 用户选的两端：`base`（diff from）与 `head`（diff to，零值表示工作树）。替代 `source`/`target`。
- 实际 diff 两侧：`baseCommit`（resolved baseline：two-dot=base 的 commit，three-dot=merge-base）与 `head` 侧（`AnchorBlobs.Head`）；`AnchorBlobs.Base` 表示基线侧。
- `HEAD` 快照字段改名为 `headInfo`，避免与比较 `head` 冲突。
- `pickTarget` 常量改为 `editBase`/`editHead`；`SetTarget` 改为 `SetHead`。
- 键位 `b`/`h`；`tree-back` 与 `picker-column` 移除 `h` 以让出键位（保留 `←`、`Tab`、`l`）。repo picker 的 `h` 保留（不在比较两端语义范围）。
- CLI `--target` → `--head`；导出头 `base: ... | head: ...`；`Ref` 导出标签由 `Label()` 维持。

## Risks / Trade-offs

- 不保留旧键位 `s`/`t` 与 `--target` 兼容（用户明确不考虑兼容与迁移）。
- 已有数据库的 scope key 文本从 `source...feature` 变为 `base...feature`，旧 scope 不会命中（不考虑迁移）。
