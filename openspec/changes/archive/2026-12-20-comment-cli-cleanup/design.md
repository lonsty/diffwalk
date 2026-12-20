# Design

## Context

`cmdList` 第 433–438 行检查 `cliStatusTypes` 错误后，紧接着又重复了一次相同的 `if err != nil`，永远不可达。`cmdList` 第 452–461 行与 `cmdShow` 第 593–602 行的 `--scope` 分支除行号外完全相同。

## Goals / Non-Goals

- 目标：删除死代码并消除重复的 `--scope` 解析。
- 非目标：不改任何 CLI 行为；不为纯清理新增规格要求。

## Decisions

- 抽取 `func scopeFromFlag(repo *git.Repository, db *store.DB, sc string) scopeSpec`，内部构造 `scopeSpec{repo: repo, key: sc, derived: false}` 并在 `db.ListScopes()` 中找到同 key 时回填 `mode/base/kind`，然后两个子命令调用它。
- 删除 `cmdList` 中第二段 `if err != nil`。

## Risks / Trade-offs

- 纯等价重构；现有 `TestCommentCLI*` 覆盖 list/show 行为与 scope 解析，回归风险低。
