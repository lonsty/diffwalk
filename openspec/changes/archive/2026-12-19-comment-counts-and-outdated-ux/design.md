# Design

## Context

现状（`comment-counts-and-outdated-ux` 之前）：

- 评论同时带 `Resolved` 与派生 `outdated` 两个可叠加属性；计数函数分散：`commentCount`、`resolvedCommentCount`、`unresolvedCommentCount`（实际只算 active 未解决）、`activeUnresolvedCount`、`outdatedUnresolvedCount`（排除已解决 outdated）、`fileCommentCounts`、`fileOutdatedCount`（排除已解决 outdated）、`skippedCommentCounts`（resolved 含已解决 outdated，outdated 只算未解决，重叠）。
- `pagespec.go` diff 页 `Tail` 用范围级 `commentCount`/`outdatedUnresolvedCount`；tree 标题只有 files/reviewed/low-attention。
- `comment.go` outdated 模式 `x` 调用 `finishOutdatedAction`；`finishOutdatedAction` 总是推进到下一条或退出。
- `git.ListChanged` 把未跟踪文件写成 `Status: diff.Added`，与 `git diff --name-status` 的 `A` 一致；`style.go` `statusOf/statusColor` 只识别 `A/M/D/R`。
- 大量 `setNotice` 用于结果已立即可见的成功动作；退出模式提示 `reattach cancelled` 仍用旧称。

## Goals / Non-Goals

**Goals:**

- 单一评论计数模型：互斥三类型 `open` / `resolved` / `outdated`，`total = open + resolved + outdated`；所有界面、导出、模式循环同一口径。
- diff 页脚显示当前文件计数；tree 标题显示范围汇总；`!N`、`K outdated`、模式循环总数统一为 outdated 总数（含已解决 outdated）。
- outdated 模式只有 `Enter` 挂载与 `d` 删除推进；`x` 切换 resolved 留在当前条；去掉无信息量的状态栏提示。
- 未跟踪文件独立状态 `?`（`diff.Untracked`）与独立主题色 `Untracked`（不复用 `Accent`）。

**Non-Goals:**

- 不改变评论锚点/ID/持久化/active 判定算法。
- 不改变导出 Markdown 结构（仅跳过统计口径与无评论提示文案）。
- 不改变 tree 文件行 `resolved/total` 的视觉排版，仅口径与 `!N` 计数。
- 不改变 repo picker 的 `?N` 状态摘要语义（继续表示未跟踪文件数）。

## Decisions

### 1. 三类型计数

在 `comment.go` 增加集中计数助手，全部基于 `m.comments` 与 `m.outdatedComments`：

```go
type commentCounts struct{ Open, Resolved, Outdated int }
// Total = Open + Resolved + Outdated
func (m model) countComments(byFile map[string]Comment) commentCounts
func (m model) rangeCommentCounts() commentCounts          // 全 range
func (m model) fileCommentCounts(path string) commentCounts // 单文件
```

分类规则：
- `outdated(path,id)` 为 true → `Outdated++`（无论 `Resolved`）；
- 否则 `Resolved` → `Resolved++`；
- 否则 → `Open++`。

语义映射：
- `open` = 原来的 active 未解决（导出/发送/`activeUnresolvedCount`）。
- `resolved` = 非 outdated 且 resolved（新增口径，不含已解决 outdated）。
- `outdated` = 所有 outdated（新口径，含已解决 outdated），用于 `!N`、`K outdated`、模式循环数、导出跳过统计。

删除/替换旧助手：`unresolvedCommentCount`、`outdatedUnresolvedCount`、`fileOutdatedCount` 改为使用新口径（保留函数名减少调用方 churn 或改为新名；设计采用新名 `rangeCounts`/`fileCounts` 并同步测试）：
- 导出/发送判断 `rangeCommentCounts().Open == 0`；跳过提示 `(RangeCounts.Resolved resolved, RangeCounts.Outdated outdated skipped)`。
- `noActiveNotice` 改为 `no open comments (K outdated) to export/send` / `no comments to export/send`。

展示格式（共享 helper `formatCommentCounts(c commentCounts) string`）：
- 全为 open 且 `Resolved==0 && Outdated==0` → `N comments`（兼容现有简单场景）。
- 否则 `N comments (X open, Y resolved, Z outdated)`，为零的项省略；`open` 仅在总数与 `resolved+outdated` 不等或 `Open>0` 时显示（当 `Open==0` 且存在其他类型时省略 `open`）。
- 例：`8 comments (4 open, 1 resolved, 3 outdated)`；`2 comments (2 outdated)`；`2 comments (1 open, 1 resolved)`。
- 本文件无评论时不显示计数。

位置：
- diff 页 `Tail`（`pagespec.go`）改用 `m.fileCommentCounts(m.diffPath)`，同时在存在 `Outdated>0` 时尾部自然包含 `outdated`（与 `K outdated` 一致）。
- tree 标题 `Title`（`pagespec.go` treePageSpec）：`stats` 追加 `formatCommentCounts(m.rangeCommentCounts())`（范围无评论则省略）。空间不足时由 header 既有 clip 处理。
- tree 文件行 `fileStatusZone`：分数 `resolved/total` 的 `resolved` 用 `counts.Resolved`（非 outdated 已解决）；`!N` 用 `counts.Outdated`。
- 树页 `!N` 与 diff 页 `K outdated`、模式循环总数都等于相关文件的 `Outdated`。

### 2. outdated 模式推进

- `finishOutdatedAction` 仅由 `confirmReattachTarget`（挂载成功）与删除确认调用；`x` 不再调用它。
- `x` 处理：若预挂载则清除并重建显示；调用 `toggleResolveCommentByID`；保持 `m.reattachID` 不变；不写 notice；若重新打开（resolved→open，即恢复可挂载）则 `followCursorPreAttach()` 视光标位置决定是否进入预挂载（或保持当前信息卡）；重建显示并保证可见。
- `s`/`S` 不写 notice；`Esc` 退出模式不写 notice；删除成功不写 notice（`finishOutdatedAction` 改参数 `notice string` 可为空，挂载传 `"reattached id to new N"`，删除传 `""`）。
- `Enter` 挂载成功仍写 `reattached cX to new N`；挂载/点击拒绝提示全部保留。
- `m` 无 outdated 提示保留 `no outdated comment in this file`。
- 模式标签 `outdated <id> <i/n>` 中 `n = len(outdatedAllTargets)`，与 `Outdated` 计数一致。

### 3. 未跟踪状态 `?`

- `internal/diff/diff.go`：`const Untracked Status = '?'`。
- `internal/git/git.go` `ListChanged`：未跟踪条目 `Status: diff.Untracked`（仍 `LowAttention` 标记与 `Added=0,Deleted=0`）。
- `internal/ui/style.go`：
  - `Theme` 新增 `Untracked string` 字段，dark/light 各配置独立颜色（不使用 `Accent`；dark 取紫色系如 `"183"`，light 取 `"92"`，与 Added/Deleted/Modified/Accent 均不同）。
  - `statusOf` 原样返回 `f.Status`（`?` 自然透出）；`statusColor` 增加 `case '?': return th.Untracked`。
- `internal/ui/tree.go` `renderRow`：状态字母 `?` 用 `statusColor`（`Untracked`）；未审阅文件的 nameColor 在 `case '?'` 用 `theme.Untracked`。
- `internal/ui/render.go` `statOf`：`f.Status == diff.Untracked` 且无增删行数时返回 `fg(th.Untracked, "?")`；若未来有行数则正常 `+N`。
- `internal/ui/diff.go` `diffDetail` 使用 `statusOf(f)` → 标题 `? <path>`。
- `cmd/diffwalk/main.go` `--debug-diff` 使用 `f.Status` 直接输出 `?`。
- 帮助文案与 README 更新状态字母说明。

### 4. 提示语精简

删除以下 `setNotice` 调用与对应文案（同时更新测试）：
- `diff.go`：`compare: ...`（tree/diff 切换模式）、`no outdated comment in this file`? 保留（拒绝）；`all comments folded/unfolded` 删除；`comment resolved`/`comment reopened` 删除；`comment deleted` 删除；`comment saved`/`comment removed` 删除；`comment cancelled` 删除。
- `comment.go`：`skipped cX` 删除；`resolved cX`/`reopened cX` 删除；`reattach cancelled` 删除；`deleted cX` 删除（由 `finishOutdatedAction` 空 notice 处理）。
- `quickpick.go`：`applyQuickRef` 的 `quick pick: ...` 删除（保留错误提示：invalid commit count / history too short / HEAD~n 不存在）。
- 保留：所有错误/拒绝（`this line cannot be commented`、`target line already has a comment`、`resolved outdated comment cannot be attached`、`no outdated comment in this file`、`no comment on this line`、`no comments in this file`、`no comments in view`、`no open comments ...`、`delete cancelled`、`ignore generation cancelled`）、外部副作用（`exported ...`、`sent ...`、`ignore rules written/exists`、`fetch: ...`、`send failed`、`fetch failed`）、`review invalidated`、`N comment(s) outdated · m outdated`、`reattached cX to ...`。
- `quickpick.go` 的 `quickNError` 错误等保留。

### 5. 测试

- 更新 `pagespec_test.go`（模式 hint 仍含 `outdated`、`c1 1/2`；notice 用例改用保留文案如 `reattached c1 to new 5`）、`outdated_test.go`、`outdated_mode_ux_test.go`、`reattach_mouse_test.go`、`editor_test.go`、`chrome_test.go`、`comment_export_test.go`、`comment_store_test.go`、`ui_test.go`、`git_test.go`、`keymap_test.go`。
- 新增：
  - `TestCommentThreeTypeCountsRangeAndFile`：构造 open/resolved/outdated（含已解决 outdated），断言 `total = open+resolved+outdated`、range 与 file 计数、tree 行 `resolved/total` 与 `!N`、diff 页脚只显示当前文件、tree 标题范围汇总。
  - `TestOutdatedModeResolveStaysOnCurrent`：`x` 后 `reattachID` 仍为当前条、不写 notice、信息卡样式 `✓ resolved`；再次 `x` 重开仍在当前条。
  - `TestOutdatedModeDeleteAdvancesWithoutNotice` / `TestOutdatedModeEscNoNotice` / `TestOutdatedModeSkipNoNotice`。
  - `TestUntrackedStatusDisplay`：untracked 条目状态 `?`、tree 状态字母 `?` 且颜色来自 `theme.Untracked` 而非 `Accent`/`Added`、diff 标题 `? path`；`git.ListChanged` 返回 `diff.Untracked`。

## Risks / Trade-offs

- [diff 页脚从范围改为当前文件后，用户看不到范围总数] → 范围汇总在 tree 标题；且 diff 页改为每文件视角更符合"这个文件有什么评论/outdated"。
- [三类型计数改动点分散，易漏] → 集中 `countComments` helper，删除旧函数避免旧口径残留；测试覆盖各展示点。
- [`?` 状态颜色在用户自定义主题/低对比终端] → 使用专门主题字段，dark/light 各取与 `Accent`、`Added`、`Modified` 可区分的紫/品红色；如有需要后续可在主题中调整。
- [删除通知后用户对操作是否成功不确定] → 所有被删通知对应的操作结果都在界面立即可见（卡片出现/消失、折叠状态、信息卡、chips/标题变化），模式挂载保留 `reattached` 通知。

## Open Questions

（无）
