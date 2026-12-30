# Proposal: 树页评审过滤扩展（仅含评论 / 未看过的文件）与键位整理

## Why

树页目前只能用 `u`/`U` 在 all / unreviewed / reviewed 三种评审状态间切换，路径过滤用 `/`。评审一个被 agent 反复修改的大型变更集时，另有两个高频问题：
1. **“哪些文件有未解决的评论”**——树行已经显示每个文件的评论计数（`<icon> 2` / `resolved/total` / `!N`），但要一屏扫完所有有 open 评论或 outdated 评论的文件，只能靠眼睛在 200 行里找。成熟评审工具（GitHub PR Files changed 的 “commented” 过滤、Gerrit、GitLab）都提供“只看有未解决评论的文件”的过滤。
2. **“只看改动但没看过的/有评论的混合过滤”**——现有 `revFilter` 已是单一枚举，扩展到更多枚举值会让快捷键循环变长；更自然的做法是把它变成与路径过滤并列的另一个正交维度：`u`/`U` 继续在 all/unreviewed/reviewed 间切换，新增 `C`（comments）切换“只看有 open 或 outdated 评论的文件”（再按一次关闭）；与 `--path` 过滤、`a` low-attention 开关可组合（AND）。

同时 `u`/`U` 的标题/空态/提示文案需要覆盖新的过滤标签，帮助页/README 由 keymap 单一来源自动同步（`readmeKeymapMarkdown` 测试会校验）。

## What Changes

- `internal/ui/model.go`：`reviewedFilter` 增加 `filterWithComments`（标签 `commented`；`next` 循环 all → unreviewed → reviewed → commented → all，反向对应）。或独立 bool `commentsOnly`？——**采用枚举扩展**：一个键循环，避免记忆两个键，且帮助与空态文案统一。选择：`u`/`U` 循环四态（all / unreviewed / reviewed / commented）。
- `internal/ui/model.go` `rebuild()` 的 `keep` 条件：`filterWithComments` 时仅保留 `m.fileCommentCounts(f.Path).Total() > 0`（任意状态评论，含 resolved/outdated——用户可看到 `!N` 与 `✓`）；与 `showAll`、路径过滤、其它条件 AND。
- `internal/ui/keymap.go`：`tree-review-filter` 的 `Long`/`Short` 更新为四态并包含 `commented`；新增帮助说明（若需要）。
- `internal/ui/tree.go` `emptyTreeLines`：空态对 `commented` 显示 `no commented files` / `the tree shows only files with comments` / `u show all files`；`tree.go: treeReviewedFilter` 行为不变（调用 next）。
- `internal/ui/pagespec.go` tree `TitleSegs` 与 footer hint 的 `filter: <label>` 自动使用新标签（无需改动代码，仅确认 label() 返回 `commented`）。
- `internal/ui/tree_base_cache_test.go` 的参考实现 `refRebuildTree` 增加 `filterWithComments` 分支（用模型相同的 comment counts）；新增 `TestTreeCommentedFilter` 覆盖：有 open/resolved/outdated 评论的文件保留、无评论文件隐藏、与 `--path` 过滤和 `a` 组合、`u`/`U` 循环经四态回到 all、空态文案、标题/提示含 `commented`。
- 更新 README `Tree` 键位表（通过 keymap 源同步）与说明段落。

## Assumptions

- `commented` 过滤按“任意状态评论总数 > 0”保留文件（open、resolved、outdated 都显示，因为树行本身会区分 resolved 与 `!N` outdated；只看 open 的请求可用后续版本扩展）。
- 树过滤枚举对 diff 页无影响（diff 页切换文件走的是可见行列表，过滤后不可见文件不会被 `J`/`K` 到达，与既有 unreviewed/reviewed 过滤一致）。
