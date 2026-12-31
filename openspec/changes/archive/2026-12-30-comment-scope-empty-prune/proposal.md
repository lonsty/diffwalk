# Proposal: comment scopes 支持空范围过滤与清理（--empty / --prune）

## Why

`diffwalk comment list` 的帮助提示与 `scopes` 子命令让用户发现已存范围，但历史工作留下的大量空范围（无评论、仅标记或仅基线的旧分支范围）只增不减：`comment scopes` 会一屏屏列出它们，`stored scopes:` 提示也会被它们占位（提示逻辑已跳过 `Comments == 0`，但列表仍显示）；数据库里的 `scopes` 行及其 `marks` 行永久残留。成熟 CLI（git branch --merged / docker system prune --dry-run / kubectl prune）通常提供“先预览、再确认删除”的清理入口，默认只读、删除需显式标志并支持 `--dry-run` 与 `--json`。

## What Changes

- `internal/store/store.go` 新增 `DB.DeleteScopes(keys []string) (int, error)`：在单个事务内删除本仓库指定 scope_key 的 `marks`、`comments`（含 `messages`，显式删除不依赖外键级联）、`scopes` 行；不存在的 key 忽略；返回删除的 scope 行数。删除后 `ListScopes` 不再列出，`MetaBase`/`LoadMarks`/`LoadComments` 返回空。
- `diffwalk comment scopes` 新增标志：
  - `--empty`：只列出/输出空范围（`comments == 0`，含仅标记/仅基线的范围）；与 `--json` 组合保持同形状。
  - `--prune`：删除所选空范围（默认全部空范围；可用位置参数指定范围键子集，或 `--scope` 不存在；指定含评论的范围键以退出码 2 拒绝并点名）；需要 `--as NAME`；`--dry-run` 只预览不删除；`--json` 输出 `{action:"pruned", scope:"", scopes:[keys], count, dryRun?}`；文本模式每个键一行（dry-run 为 `<key> would be pruned by <as>`，否则 `<key> pruned`）；无空范围时输出 `no empty scopes`（`--json` 为 count 0 的 `scopes: []`）退出码 0。
  - 组合限制：`--empty` 与 `--prune` 可组合（只处理空范围，等价于默认）；`--json` 与 `--prune` 组合时 JSON 形状切换为 prune 结果；`--prune` 与位置参数/`--as` 的校验；未知标志仍退出码 2。
- `commentUsage` 与 README 更新 `scopes` 行与说明。
- 测试：`internal/store/store_test.go` 增加 DeleteScopes 事务/级联/跨仓库隔离用例；`cmd/diffwalk/comment_test.go` 增加 `scopes --empty`、`scopes --prune --as X --dry-run`、真实删除（含 marks/messages 清理、评论范围拒绝）、`--json` 形状、无空范围与参数错误用例。

## Assumptions

- 无空范围时 prune 为成功 no-op（退出码 0），不报错；带位置参数指定不存在的范围键为 no-op（忽略）但若其中任一键存在且有评论则整批拒绝（退出码 2，不删除任何内容）。
- prune 不隐式删除当前工作树范围；用户可用位置参数或不过滤只删空范围，当前范围若有评论不在空范围集合中，若为空会被删除（与“清理空范围”语义一致）。
- 测试用现有 `newCLIRepo` 与 `seedComment` 构造多范围数据。
