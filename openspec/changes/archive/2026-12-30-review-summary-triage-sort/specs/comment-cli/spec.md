# Spec Delta

## ADDED Requirements

### Requirement: comment review 与 summary 的未解决优先排序键

`diffwalk comment review --sort` SHALL 额外接受 `open`（文件 open 评论数降序）、`outdated`（文件 outdated 评论数降序）与 `unresolved`（文件 open+outdated 评论数降序），平手按路径升序，`--reverse` 翻转最终顺序，并 MUST 作用于文本、`--json` `files`、`--jsonl` 文件行与 `--markdown` `## Files` 清单；`diffwalk comment summary --sort` SHALL 额外接受 `unresolved`（open+outdated 计数降序，平手路径升序），作用于文本、`--json` `paths` 与 `--jsonl`；`comment review` 无法推导 outdated 状态时，`--sort open`/`outdated`/`unresolved` MUST 以退出码 1 失败（与 `comment list` 一致）；`diffwalk mark list --sort` MUST 以退出码 2 拒绝 `open`/`outdated`/`unresolved` 并说明仅 `comment review` 支持；未知值 MUST 以退出码 2 失败并列出全部可用键。

#### Scenario: review 按未解决评论数排序

- **WHEN** 当前范围有 a.txt（open 1）、b.txt（outdated 2）与 c.txt（无评论），用户运行 `diffwalk comment review --sort open`、`--sort outdated` 与 `--sort unresolved`
- **THEN** `open` 先 a.txt，`outdated` 先 b.txt，`unresolved` 以 open+outdated 总数降序排 b.txt、a.txt、c.txt；`--reverse` 反转，`--json`/`--jsonl`/`--markdown` 同序

#### Scenario: summary 按未解决计数排序

- **WHEN** 两个路径的 open+outdated 计数不同，用户运行 `diffwalk comment summary --sort unresolved`
- **THEN** 未解决计数高的路径排前，平手按路径升序；文本、`--json` 与 `--jsonl` 同序，`--reverse` 反转

#### Scenario: mark list 拒绝评论排序键

- **WHEN** 用户运行 `diffwalk mark list --sort unresolved` 或 `--sort open`
- **THEN** 以退出码 2 失败，stderr 说明仅 `comment review` 支持
