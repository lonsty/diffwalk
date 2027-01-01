# Proposal: diff 页 v/V 审阅切换与标题标示

## 背景

当前只读/审阅切换只在树页可用（`Space` 单文件、`V` 全部），diff 页打开文件会自动标记 reviewed，但用户在 diff 页读完发现文件其实没读完（或想取消误标）时必须返回树页再按 Space；成熟工具（GitHub PR 文件头部的 Viewed 勾选、review 工具的逐文件已读开关）都在文件视图内提供开关。

## 目标

- diff 页新增 `v` 切换当前文件的 reviewed 标记（复用 `persist` 与 `setTreeNodeReviewed`，树/目录计数/过滤立即同步，写库；状态栏提示 `marked reviewed` / `unreviewed`，与树页 V 文案一致），`V` 切换整个变更集（与树页 `V` 同一逻辑，抽成共享方法 `toggleAllReviewed`）。
- keymap 新增 `diff-reviewed`（`v`，ctxDiff）、`diff-review-all`（`V`，ctxDiff），hint 加 `v reviewed`（在 whitespace 之后），README keymap 块刷新 + Reviewing 段落补充说明。
- 测试：`internal/ui/diff_reviewed_test.go` 覆盖 `v` 翻转并写库（store.Load 校验）、`V` 全量切换（无变化时提示 cleared）、打开文件自动标记不受影响、`J/K` 切换文件后各自状态、dispatch/keymap/README 一致、hint 字节稳定测试更新。
- spec：`review-state` 补充 diff 页 `v`/`V` 要求，`diff-viewer` 补充键位与文档要求。

## 非目标

- 不改树页 Space/V 语义与键位。
- 不加 diff 页标题 badge（打开即 reviewed 会常驻）。
- 不改 mark CLI。
