# Design

## 决策

- `internal/ui/comment_meta.go`：新增 `parseRawDiffHunks(raw string) []string`，按
  `@@` 切分从 `@@` 行到下一个 `@@`（或 EOF）之间的原始行，保留末尾换行前的所有行；
  不包含 `diff --git`/`index`/`---`/`+++` 头部。空 raw 返回 nil。
- `internal/ui/model.go` `diffState`：新增 `diffRawHunks []string`（与 hunk 顺序对应），
  在 `applyDiffLoaded` 时解析，`openDiff`/`closeDiff` 重置为 nil。
- `internal/ui/diff.go`：
  - `diffCurrentHunkIndex()`：用 `m.diffHunks`（已对齐渲染行索引）与 `m.diffCur`
    找到光标所在 hunk 的序号（`h <= cur` 的最后一个；光标在 `@@` 头行即该 hunk；
    首个 hunk 头之前或无 hunk 为 -1），再取 `m.diffRawHunks[idx]`。
  - `diffCopyHunk`（键 `H`）：无 raw/hunk → notice `nothing to copy in this hunk`；
    否则 `writeClipboard(hunk)` 并 notice `copied hunk <path>@@<hunk header nums> (N chars)`；
    为与已有 notice 风格一致，使用 hunk 头行 `@@ -a,b +c,d @@` 中的 `a`、`c` 生成
    `@@<old>,<new>` 标签（解析失败时用 `hunk 1-based` 序号）。
  - `diffCopyFileDiff`（键 `D`）：无 raw（空 diff/无文件）→ notice `nothing to copy`；
    否则 `writeClipboard(strings.TrimRight(m.diffRaw, "\n"))`（去掉末尾全部换行）
    并 notice `copied diff <path> (N chars)`。
  - hunk 头判定与 `findHunksPlain` 一致（`@@ ` 前缀或裸 `@@`），`diffRawHunks`
    与 `diffHunks` 数量不一致时 `H` 视为不可复制；`parseHunkStart` 只解析两个 `@@`
    之间的范围字段，忽略尾部上下文。
- `keymap.go`：新增 `diff-copy-hunk`（`H`）与 `diff-copy-diff`（`D`）条目，Ctx ctxDiff，
  更新 `keymap_dispatch_test.go` ctxDiff 期望键集。
- 文档：README keymap 表 + diff copy 段落说明、help 自动来自 keymap。
- spec delta：`terminal-ui` 新增要求（H/D 复制，notice，空内容守卫，文档同步）。
- 测试：`internal/ui/diff_copy_hunk_test.go` 覆盖单 hunk/多 hunk/光标在 hunk 头/空 raw、
  完整 diff、D 无 diff、写剪贴板 OSC 52 内容、keymap 文档。
