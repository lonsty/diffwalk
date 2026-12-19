# Proposal

## Why

当前评论计数与显示口径彼此交叉：评论同时带有 outdated 与 resolved 两个可叠加属性，页面却只展示两个数字，出现 `total != open + resolved + outdated` 的矛盾（如 diff 页脚 `8 comments (4 unresolved, 2 outdated)`，而 4+2 不含未解决 outdated；tree 行 `◆ 1/2 !1` 的分子含已解决 outdated 而 `!1` 不含；outdated 模式标签 `c4 1/2` 与页脚 `2 outdated` 对不上）。同时 diff 页页脚显示的是当前范围而非当前文件的评论数，按 `m` 才发现本文件没有 outdated；outdated 模式中 resolve/reopen 也会跳到下一条，与"solve 仍留在循环"相矛盾；未跟踪文件与已跟踪新增文件都用 `A` 无法区分；状态栏提示过多且残留 `reattach` 旧称。

## What Changes

- 评论计数统一为互斥三类型：`open`（非 outdated 且未 resolved）、`resolved`（非 outdated 且 resolved）、`outdated`（outdated，无论是否 resolved）；恒等式 `total = open + resolved + outdated`。所有界面、导出与模式循环都只用这套数。
- diff 页页脚显示**当前文件**的评论计数；tree 页标题显示**范围**评论汇总（如 `8 comments (4 open, 1 resolved, 3 outdated)`）。
- tree 文件行 `!N`、diff 页 `K outdated` 与 outdated 模式循环总数统一为 outdated 总数；tree 行评论分数按三类型口径显示（`resolved/total` 只计非 outdated 的 resolved）。
- outdated 模式中只有 `Enter` 挂载与 `d` 删除推进到下一条（列表为空时退出）；`x` resolve/reopen 只切换当前条并留在当前条；`s`/`S` 跳过不变。
- 未跟踪文件使用独立状态 `?`（`diff.Untracked`）与独立的主题色，不再与 `A`（已跟踪新增）混同；`--debug-diff`、tree 状态字母与差异统计槽、diff 标题同步显示 `?`。
- 删除结果立即可见/预期中的状态栏提示（`comment saved`、`comment resolved`、`skipped cX`、`resolved cX`、`reopened cX`、`deleted cX`、`all comments folded/unfolded`、`compare: ...`、`quick pick: ...`、`reattach cancelled` 等），保留错误/拒绝、外部副作用结果、`review invalidated`、`N comment(s) outdated` 与 `reattached cX to ...`。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `review-comments`: 三类型计数规则（新增 `评论三类型计数规则` 要求）；`评论已解决`（页脚改为当前文件计数）；`发送评论到运行中的 Claude 会话` 与 `一键导出评论`（open 口径与不重叠的跳过统计）；`outdated 评论的发现与计数`（outdated 总数含已解决）；`人工重新挂载 outdated 评论`（仅 attach/delete 推进、`x` 留在当前条）；`导出与发送只包含 active 评论`（open 口径）；`已解决 outdated 评论留在模式循环中`（计数口径与 `x` 行为）。
- `terminal-ui`: `文件树页面` 与 `文件树改动量条与状态区裁剪`（三类型计数、`!N` 口径、未跟踪 `?` 状态与颜色）；`Header 信息层次与 ref chips`（tree 标题范围评论汇总）；`diff 页重新挂载与刷新键位`（当前文件计数）；`outdated 评论处理模式状态栏与键位提示`（模式标签与计数一致、提示语精简）；`统一底部状态栏反馈`（提示语保留/删除策略）。
- `git-change-list`: `比较范围解析` 与 `变更状态判定`（未跟踪文件独立状态 `Untracked`，显示 `?`）。
- `diff-viewer`: 无需求变化（diff 标题状态字母随 `文件树页面`/`git-change-list` 约定显示 `?`）。

## Impact

`internal/diff/diff.go`（新增 `Untracked` 状态）、`internal/git/git.go`（未跟踪条目状态）、`internal/ui/{comment.go,tree.go,pagespec.go,diff.go,style.go,render.go,model.go,quickpick.go,help.go}`、`cmd/diffwalk/main.go`（`--debug-diff` 与帮助文案）、`README.md`、相关单测与 demo 说明。
