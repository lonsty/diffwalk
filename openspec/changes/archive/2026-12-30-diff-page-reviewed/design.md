# Design: diff 页 v/V 审阅切换

## 决策

- 在 `model.go` 抽出 `toggleAllReviewed()`（原 `treeReviewedAll` 主体），树页 `treeReviewedAll` 调用它并返回 `(m, nil)`；diff 页 `diffReviewedAll` 调同一方法。共享逻辑保证两页提示、过滤、目录计数、持久化一致。
- `diffReviewedKey(k string)` 放 `diff.go`：`m.diffPath == ""` 或 `m.fileIndex(m.diffPath) < 0` 时 no-op；否则取反 `m.files[idx].Reviewed`，调用 `m.setTreeNodeReviewed(path, mark)`（同步树节点、diffFile、必要时 rebuild），再 `m.persist(path)`（只重算该文件指纹），`setNotice("marked reviewed")` / `setNotice("unreviewed")`（单文件提示，与树页 V 的 `marked N files reviewed` 区分）。
- 键位：`diff-reviewed`（`v`，HintKey `v`，Short `reviewed`，Long "mark the current file reviewed / unreviewed"），放在 `diff-whitespace` 之后；`diff-review-all`（`V`，Long "toggle all files reviewed (mark every file in the change set, or clear all marks)"）不带 HintKey（与树页 V 一致）。
- hint：`diffPage.Hint` 在 `diff-send` 之后插入 `hint("diff-reviewed")`（窄终端裁剪从右往左，保留 export/send）；`hint_builder_test.go` diffDefault 期望同步。
- 检查顺序：diff 页 `v` 不与搜索/编辑器冲突（modal 处理先于 page keys），与 `w`/`s` 同层。keymap_dispatch_test ctxDiff 列表加入 `"v", "V"`。
- 测试：`diff_reviewed_test.go` 用 `newModelRepo` 打开文件构造真实模型；写库校验用 `m.store.Load(m.rangeKey(), paths, m.fingerprints)`。
