# Proposal: --debug-diff 增加范围与评论状态摘要

## Why

`diffwalk --debug-diff` 目前只打印 refs、git 参数和文件列表，排查「为什么界面没有评论 / 为什么跑到了另一个 scope / 当前 comment store 在哪」时仍需手工拼 `diffwalk comment scopes/list` 等命令。把范围 key、store 可用性与当前范围的评论三类型计数并进同一份诊断输出（均为只读查询），让一条命令回答「refs + files + scope + comments」。

## What Changes

- `cmd/diffwalk/main.go` `runDebugDiff`：在 `files` 段之后追加只读摘要：
  - `scope     : <review identity key> (mr|range)`（复用 `store.ReviewIdentity`/`BaselineCommit`；无 base 时留空并打印 `scope     : (unavailable)`）。
  - `store     : <db path or unavailable: err>`（`store.Open` 失败不改变退出码，打印错误原因）。
  - `comments  : <scope total> (open X, resolved Y, outdated Z)` + 每文件一行 `  <path>  total N · open X · resolved Y · outdated Z`（只列出当前范围有评论的文件，按 path 排序；无评论打印 `comments  : 0`）。
  - 仅只读：MUST NOT 创建/修改评论、scope 或 mark 行（打开数据库的行为与 comment CLI 读命令一致）。
- 帮助文本 `usageTail` 的 `--debug-diff` 说明补充 scope/comments 摘要。
- 文档：README 的 `--debug-diff` 说明段落（若有）补充新增行。
- 测试：`cmd/diffwalk/main_test.go` 现有 debug-diff 仓库种子评论后断言 `scope`/`store`/`comments` 行；无评论仓库 `comments  : 0`；store 不可用（指向不可写目录 `DIFFWALK_HOME`）时仍退出 0 且打印 store 错误；输出确定性排序。

## Assumptions

- 用户不可达，自行决定输出字段顺序与「只读诊断不因 store 不可用失败」策略；复用 `comment.Count` 三类型定义与 `store.Open`。
- 不修改 TUI 与 comment CLI。
