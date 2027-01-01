# Spec Delta

## ADDED Requirements

### Requirement: 评论概览标题显示状态分布

comments overview 页标题 SHALL 在评论总数（及过滤时的 `N of M`、`<state> only`）后显示可见行的三态计数 `open N · outdated N · resolved N`；无可见评论时省略该分布。计数按 `commentRowStatus` 三态分类并与当前文本/状态过滤器一致。

#### Scenario: 标题显示三态计数

- **WHEN** 当前范围有 3 条评论，分别为 open、outdated、resolved，用户打开 comments overview
- **THEN** 标题包含 `3 comments` 与 `open 1 · outdated 1 · resolved 1`

#### Scenario: 过滤后计数跟随可见行

- **WHEN** 用户用 `s` 切到 `unresolved only` 过滤
- **THEN** 标题保留 `<state> only` 与 `N of M`，状态分布只计 open/outdated 可见行（`resolved 0`）
