# Proposal: 评论总览页批量操作（x/d 针对过滤结果 + X 全选切换）

## Why

评论总览页（`C`）已有状态过滤（`s/S`）、文本过滤（`/`）、排序（`o/O`）和逐条 `x` 解决/重开、`d` 删除，但过滤出“某个文件/作者的 open 评论”后仍只能一条条处理。评审收尾时常见诉求是“把当前筛选出的评论全部标记已解决”或“删掉所有 outdated 评论”；成熟工具（`git add -p` 的批量选择、列表页带过滤的批量操作）会作用于当前可见集合。本轮让总览页的 `x`/`d` 作用到**当前可见（过滤后）的全部评论**，并提供 `X` 切换全部可见评论的批量确认状态，把批量语义显式化且安全（二次确认 + 统计）。

## What Changes

- 评论总览页批量语义：
  - `x`（resolve/reopen）：当存在激活过滤（文本过滤或状态过滤非 all）时，对当前可见行批量操作——可见行全部未解决则全部解决，否则全部重开（与单条切换的“翻转”语义一致：只要还有未解决的就统一解决；全部已解决则统一重开）。无过滤时保持原单条切换。
  - `d`（delete）：有过滤时二次确认后删除**全部可见行**；无过滤时保持原单条删除。确认提示显示数量（`delete N comments? d confirm · any other key cancel`）。
  - `X`（新的 `comments-delete-all` 键）：即使在无过滤时也可一键进入“删除全部可见评论”的二次确认（等价于过滤=全部时的 `d` 批量）；用于键盘直达与帮助发现。
  - 批量解决/删除走 store 单事务（`SetResolvedMany`/`DeleteCommentsMany`），部分失败（例如评论被外部删除）时整批回滚并给出 notice，不留下半套状态；成功 notice 显示数量（`resolved N comments` / `reopened N comments` / `deleted N comments`）。
  - 批量操作后同步清空相关 `foldedComments`/outdated 派生状态并刷新列表与光标；过滤状态下操作后可见列表按新状态重算（例如 `open` 过滤器下解决后行消失，光标夹紧）。
- `internal/ui/store.go`：`ReviewStore` 增加 `SetResolvedMany`、`DeleteCommentsMany` 包装。
- `internal/ui/keymap.go`：新增 `comments-batch-resolve`/`comments-batch-delete`/`comments-delete-all` 说明与绑定（`x`/`d`/`X` 的 Long 文案按是否有过滤描述），README 键位与 `## Comments overview` 段更新，spec `terminal-ui` 与 `comment-storage`（如涉及）delta 更新。
- 测试：`comments_page_test.go` 新增批量解决（按过滤）、批量删除（确认+取消）、X 一键确认、过滤后行消失与光标夹紧、store 失败回滚 notice、无过滤保持单条语义。

## Assumptions

- 有过滤时 `x`/`d` 作用于可见集合而不是“仅当前选中行”：用户显式过滤后意图是批量处理；未过滤时保持单条以免误伤（`X` 提供显式全量删除入口）。
- 批量 resolve 的方向：若可见行存在未解决（open/outdated 未解决）则统一 resolve，否则统一 reopen，与单条 `x` 的切换结果一致。
- 批量 delete 不区分 resolved/outdated，删除可见集合全部线程。
