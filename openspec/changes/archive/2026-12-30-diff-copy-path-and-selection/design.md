# Design

## 决策

- `internal/ui/diff.go` 增加 `diffCopyAnchor(k)`：`1` 等同 `diffCopyLine`
  （复用同一逻辑抽成 `copyLineText()` 返回 (text, ok)）；`2` 取
  `logicalLine` 的 meta（可注释行且 old/new 非 0）输出 `path:line`
  （有 new 用 new 否则 old）；`3` 输出 `m.diffPath`。
- 新增 keymap 条目 `diff-copy-anchor`（键 `1 2 3`，Long 说明三档）与
  dispatch：在 diff 页 `C` 保持绑定 `diffCopyLine`，`1`/`2`/`3` 绑定新
  handler；按 `keymap_dispatch_test.go` 的 ctxDiff 键集补 `1 2 3`。
- `cmd/diffwalk/comment.go` / `comment_review.go`：`--out -` 时直接把
  导出文本 `fmt.Fprint(c.stdout, text)` 并返回 0（不调用
  `writeExportFile`），文本与文件内容一致。
- 测试：
  - `internal/ui/diff_copy_anchor_test.go`：1/2/3 复制内容、notice、
    无 diff 行时 notice、hunk 头（不可注释行）行为。
  - `cmd/diffwalk/comment_out_dash_test.go`：`export --out -` 与
    `review --markdown --out -` 走 stdout 且无 `exported` 行、不创建名为
    `-` 的文件；`--json --out -` 仍按互斥退出 2。
- README：diff keymap、comment export/review `--out` 说明。
