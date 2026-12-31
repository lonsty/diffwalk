# Proposal: comment move --stdin 批量 JSONL 移动评论锚点

## Why

`comment add` 已支持 `--stdin` 批量 JSONL 导入，但 `comment move` 仍只能一次移动一条评论。重排 diff、拆分文件或批量重锚时，评审者/脚本需要逐条敲 `move`，既慢又容易在中途失败留下半套状态。成熟工具（`git apply`、批量 `rename`）支持一次性批量输入并保证原子性。本轮让 `comment move` 支持 `--stdin`，复用 `add --stdin` 的 JSONL 解析、锚点缓存与冲突检测，并在存储层提供单事务批量更新保证全或无。

## What Changes

- `diffwalk comment move --stdin --as NAME [--json] [--base/--head/--compare]`：
  - 从标准输入读取 JSONL，每行 `{"id": "c-...", "path": "a.txt", "new": N}` 或 `{"id": "...", "path": "...", "old": N}`（空行跳过）；`--path/--new/--old`、`--scope` 与 `--stdin` 互斥（退出 2），且不再接受位置 id 参数；
  - 行级校验：`id` 必填、`path` 必填、`new|old` 恰好一个且为正整数；id 重复、目标物理锚点（`path` + `comment.AnchorKey(old,new)`）在批内重复、与其他评论锚点冲突（排除被移动的 id 自身）均整批失败；
  - 所有行先校验并解析 diff 锚点（复用 `batchAnchors` 缓存），全部通过后调用 store 新增的 `UpdateAnchors` 在**单个事务**中更新全部评论；任何一行不存在、不属于当前 scope 或更新失败时整批回滚，不留下部分移动；
  - 成功时文本每行输出 `moved <id> (<path> <loc>)`，`--json` 输出 `cliComment` 数组；空 stdin 退出 2，错误带 `line N:` 前缀；
  - 不改变单条 `comment move <id> --path ...` 的既有行为。
- `internal/store/store.go` 新增 `AnchorUpdate` 与 `UpdateAnchors(updates)`（单事务批量更新锚点，保留 id/messages/resolved 状态）。
- completion（`move` 加 `--stdin`）、`commentUsage`、README、spec delta（`comment-cli`）更新；新增 `comment_move_batch_test.go`。

## Assumptions

- 行内 `id` 允许引用不同 scope 的评论：逐条校验评论属于当前派生 scope，任一不符整批失败（与单条 `move` 一致）。
- 批内一次移动多条评论到同一锚点属于冲突（与 `add --stdin` 的重复锚点检测一致），拒绝以保证每个锚点至多一条评论。
