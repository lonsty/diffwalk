# Spec Delta

## ADDED Requirements

### Requirement: comment scopes 排序 --sort 与 --reverse

`diffwalk comment scopes` SHALL 接受 `--sort updated|comments|key`：`updated`（默认，最近更新时间降序、并列范围键升序）、`comments`（评论数降序、并列范围键升序）、`key`（范围键升序）；并 SHALL 接受 `--reverse` 翻转排好序的最终顺序（含并列）。排序与 `--reverse` MUST 同时作用于文本输出与 `--json` 数组，且 MUST 可与 `--empty` 过滤组合而不改变过滤语义；`--sort` 或 `--reverse` 与 `--prune` 同时使用 MUST 以退出码 2 失败并说明仅用于列出；未知 `--sort` 值 MUST 以退出码 2 失败并列出可用值，`--sort=` 空值 MUST 以退出码 2 失败并提示该标志需要取值。

#### Scenario: 按评论数排序
- **WHEN** 仓库存在评论数不同的多个范围，用户运行 `diffwalk comment scopes --sort comments`
- **THEN** 文本与 `--json` 均按评论数降序输出，并列按范围键升序

#### Scenario: 按范围键排序并反转
- **WHEN** 用户运行 `diffwalk comment scopes --sort key --reverse`
- **THEN** 文本与 `--json` 均按范围键降序输出，即为 `--sort key` 结果的反转

#### Scenario: 未知排序值与 prune 冲突
- **WHEN** 用户运行 `diffwalk comment scopes --sort nope` 或 `diffwalk comment scopes --prune --as Claude --sort key`
- **THEN** 两者均以退出码 2 失败，前者列出可用值，后者说明排序仅用于列出且不删除任何数据
