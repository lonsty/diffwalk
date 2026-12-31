# Spec Delta

## ADDED Requirements

### Requirement: comment export --diff 统一 diff 内嵌评论

`diffwalk comment export --diff` SHALL 输出当前范围的原始统一 diff 文本，并在每个被评论的行后追加注释块行 `  >> comment <id> [<status>] <author>: <body>`（多行正文以 ` ↵ ` 连接，outdated 显示 `open (outdated)` 或 `resolved (outdated)`，同一行多条评论按创建顺序逐条输出；锚点行不在任何 hunk 中的评论按创建顺序追加在该文件 diff 之后）。文件按路径升序，hunk 保持 diff 原顺序；纯上下文行按 `(old,new)`、新增行按 `(0,new)`、删除行按 `(old,0)` 锚点匹配（与 TUI 一致）。默认评论集与不带 `--diff` 的默认导出一致（open，排除 outdated），`--status`、`--include-resolved`、`--path`、`--author`、`--text`、`--since`、`--until` 过滤照常适用。

#### Scenario: 内嵌评论块
- **WHEN** a.txt 第 2 行（新增行）有 open 评论，用户运行 `diffwalk comment export --diff`
- **THEN** 输出包含 a.txt 的统一 diff，`+TWO` 行后紧跟 `  >> comment <id> [open] ann: <body>` 行，退出码 0

#### Scenario: 状态过滤与多评论
- **WHEN** 同一行有两条评论（一条 resolved）且用户运行 `--diff --include-resolved` 与 `--diff --status resolved`
- **THEN** 前者在同一行后按创建顺序输出两条注释块，后者只输出 resolved 的那条（状态仍标 resolved）

### Requirement: comment export --diff 互斥与 scope 错误

`--diff` MUST 与 `--json`、`--include-patch`、`--out` 互斥，任一组合以退出码 2 失败；显式 `--scope` 范围下 `--diff` MUST 以退出码 1 失败并在 stderr 说明需要工作树推导的变更集（drop --scope 或改用 --base/--head）。

#### Scenario: 互斥与 scope 错误
- **WHEN** 用户运行 `comment export --diff --json`、`--diff --include-patch`、`--diff --out f` 或 `--diff --scope master...feature`
- **THEN** 前三个退出码 2，最后一个退出码 1 并在 stderr 说明需要工作树推导的变更集
