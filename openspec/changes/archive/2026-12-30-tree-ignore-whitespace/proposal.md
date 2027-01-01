# Proposal: 文件树页的忽略空白视图（W 切换 / 标题 badge / 空态说明）

## 目标

让 TUI 的“隐藏仅空白改动文件”视图不再只能在 diff 页切换：树页能直接看到并切换同一状态，并与 `DIFFWALK_WHITESPACE`、上轮只读 CLI 的 `--ignore-whitespace` 保持一致的语义：

- 树页新增 `W` 键（ctxTree）切换 `diffIgnoreWS`（与 diff 页 `w` 是同一个模型状态），切换后通过既有 `reloadCmd` 管线重新读取变更列表（与 `w` 行为一致：`diffIgnoreWS` 置反、`diffHOff` 清零；不在 diff 页时也重读变更列表，因为文件列表本身会变化），并把提示写到 `tree-ignore-whitespace` hint。
- 树页标题在 `diffIgnoreWS` 为真时追加 `[ignore-ws]` badge（与 diff 页同一 `modeBadge` 源），`counts()` 与空态文案说明被隐藏的仅空白文件数量（`N whitespace-only hidden`），避免用户误以为改动丢失。
- `tree` 空态：当变更集非空但过滤后只有空白改动被隐藏时（`!diffIgnoreWS` 检查），显示 `only whitespace-only changes (N hidden)` 与 `W show them` 提示；若同时开启低关注隐藏则合并计数，并在标题中同时体现（按已有 `low-attention hidden` 的写法）。
- `tree` 的 `W` 与 diff 页 `w` 共用 `m.diffIgnoreWS`，因此从树页切换后进入 diff 页标题也带 `[ignore-ws]`，反之亦然。
- keymap 新增 `tree-ignore-whitespace`（`W`，Long 描述切换并重读），README keymap 块用 `UPDATE_README=1` 刷新；README 树页与 diff 页段落、`| Keys |` 表外的 `Reviewing` 小节补充说明；diff-viewer spec 的 `DIFFWALK_WHITESPACE` 要求补充树页入口。
- 测试：新增 `internal/ui/tree_ignore_whitespace_test.go`，覆盖树页 `W` 翻转状态并重读、标题 badge、hint、空态文案计数、树页切换后 diff 页 badge 一致、keymap 存在与 README 一致；现有 tree title/hint/empty-state 测试同步调整。

## 背景

`w` 目前只在 diff 页可达（`ctxDiff`），而文件列表的隐藏/显示却由同一个 `diffIgnoreWS` 决定。用户在树页看到一堆仅空白改动文件时，需要先进入某个文件再按 `w` 才能回到树页看隐藏后的列表。成熟工具（GitHub PR 文件列表的 “Hide whitespace” 勾选、`git diff -w --stat`）在列表层就能控制该视图。上轮已让只读 CLI 支持同语义开关，TUI 树页补齐入口与可见状态反馈。

## 范围

- `internal/ui/keymap.go`：新增 `tree-ignore-whitespace`（`W`，`ctxTree`，HintKey `W`，Short `whitespace`）。
- `internal/ui/tree.go`：`treeIgnoreWhitespace(k)`：翻转 `m.diffIgnoreWS`、`m.diffHOff = 0`，若 `m.diffShowing()` 则照旧标 loading 并重载当前文件，否则仅 `reloadCmd()`；`tree` 空态（`emptyTreeLines`）统计并展示仅空白文件隐藏数量与 `W show them` 提示；`counts()` 不变（文件计数照旧基于当前 `m.files`，隐藏由 reload 结果决定）。
- `internal/ui/pagespec.go`：`treePage.TitleSegs` 在 `m.diffIgnoreWS` 时追加 `m.modeBadge("ignore-ws")` 段（`raw: true, badge: true`，位于 compare badge 之后）；`treePage.Hint` 加 `hint("tree-ignore-whitespace")`；`treePage.Badge` 不变；`treePage.Status` 保持。
- 文档：README `### Reviewing`（树页键位与排序/过滤段落）与 `### Inline comments and export`/diff 页段落补充 `W`；keymap 块生成刷新；`diff-viewer` spec 补充树页入口，`terminal-ui` spec 新增树页要求。
- 测试：如上，另更新 `diff_whitespace_test.go` 对 README 的断言（如需要）与 `count_noun_stats_test.go`（tree title segs 数量断言：新增 badge 段只在开启时出现，默认不变）。

## 非目标

- 不改 diff 页 `w` 的既有语义与键位。
- 不改 `DIFFWALK_WHITESPACE` 解析（已与 CLI 共享 `IgnoreWhitespaceFromEnv`）。
- 不改只读 CLI 的 `--ignore-whitespace`（上轮已完成）。
