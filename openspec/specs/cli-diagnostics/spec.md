# cli-diagnostics Specification

## Purpose

diffwalk 命令行非交互诊断（--debug-diff 等）的只读输出契约。

## Requirements

### Requirement: --debug-diff 输出范围、存储与评论诊断摘要
`diffwalk --debug-diff` SHALL 在原有 refs、git 参数与文件列表之后追加只读诊断段，固定按 `scope`、`store`、`comments` 及每文件计数行输出：`scope     : <key> (<mr|range>)`（无法确定时 `(unavailable)`）、`store     : <db path>`（不可用时 `unavailable: <reason>`，命令退出码 MUST 仍为 0）、`comments  : N (open X, resolved Y)`（存在 outdated 评论时追加 `, outdated Z`；无评论时 `comments  : 0`）。有评论时 MUST 按路径升序为每个有评论的文件输出一行 `  <path>  total N · open X · resolved Y · outdated Z`。

#### Scenario: 有评论的仓库
- **WHEN** 当前范围存在一条 open 评论，运行 `diffwalk --debug-diff`
- **THEN** 输出含 `scope     : <key> (mr|range)`、`store     : ` 与 `comments  : 1 (open 1, resolved 0)`，并有该评论文件的计数行 `total 1 · open 1 · resolved 0 · outdated 0`

#### Scenario: 无评论与存储不可用
- **WHEN** 当前范围无评论，或评论存储无法打开
- **THEN** 无评论时输出 `comments  : 0`；存储不可用时输出 `store     : unavailable: <reason>`、不打印 comments 行且命令退出码为 0

### Requirement: --debug-diff 范围解析与错误处理与 CLI 一致
`--debug-diff` 未给 `--compare` 时 MUST 与 TUI/comment CLI 一样采用 `DIFFWALK_COMPARE`；范围 key MUST 与 comment CLI 使用相同的 ref 解析（分支名保持分支，tag 与 commit 归为 pinned commit，head 缺省为 working tree），使摘要查询的 scope 与 CLI/TUI 写入一致。评论读取失败 MUST 输出 `comments  : unavailable: <err>` 而非 `0`；所有诊断 MUST 只读。

#### Scenario: DIFFWALK_COMPARE 与 tag 范围
- **WHEN** 设置 `DIFFWALK_COMPARE=three-dot` 运行 `--debug-diff`，或用 tag 作为 base 运行 `--debug-diff v1`
- **THEN** compare 行显示 `three-dot` 且 scope 为 `3dot:` 前缀；tag base 的 scope 为 `<sha>..WT (range)` 而非分支 MR key

#### Scenario: 只读诊断
- **WHEN** 运行 `diffwalk --debug-diff`
- **THEN** 数据库中的评论、范围与审阅标记行均不发生变化
