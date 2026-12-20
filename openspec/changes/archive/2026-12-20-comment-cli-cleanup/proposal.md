# Proposal

## Why

`cmd/diffwalk/comment.go` 的 `cmdList` 在 `--status` 校验之后残留一段重复的 `if err != nil` 分支（上一条 `cliStatusTypes` 错误检查之后的死代码），同一错误会被检查两次但后段不可达；`cmdList` 与 `cmdShow` 各自重复了一段相同的 `--scope` 解析逻辑（构造 `scopeSpec{derived:false}` 并遍历 `db.ListScopes()` 回填 mode/base/kind），后续新增子命令时容易复制漂移。

## What Changes

- 删除 `cmdList` 中不可达的重复 `if err != nil` 错误检查。
- 抽出 `scopeFromFlag(repo, db, sc)` 小 helper 统一 `--scope` 解析，`cmdList` 与 `cmdShow` 共用；行为、输出与退出码保持不变。
- 不改变 CLI 参数、输出格式与数据库访问语义。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

（无：纯内部代码清理，不改变外部可观察行为。）

## Impact

- `cmd/diffwalk/comment.go`: 删除死代码、抽取 scope 解析 helper。
