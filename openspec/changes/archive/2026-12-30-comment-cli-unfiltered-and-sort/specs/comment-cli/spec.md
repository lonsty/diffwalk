# Spec Delta

## ADDED Requirements

### Requirement: comment list 支持 --sort 与 --reverse

`diffwalk comment list` SHALL 接受 `--sort KEY`（`path` 默认、`line`、`created`、`updated`、`status`）与 `--reverse` 标志，按指定键对过滤后的评论排序并翻转最终顺序；文本输出、`--json` 数组顺序 MUST 使用同一排序结果，`--count` MUST 只计数不排序；`path` 顺序与现状一致（路径 → 行号 → 创建时间 → ID），`status` 顺序为 open < outdated < resolved（同状态再按 path → line → created → ID），`created`/`updated` 为时间升序（同时间按 path → line → ID）；未知 `--sort` 值 MUST 以退出码 2 失败并列出可用值，`--sort=` 空值 MUST 以退出码 2 失败。

#### Scenario: 各排序键与反转
- **WHEN** 范围中有不同路径、行号、状态和更新时间的评论，用户依次运行 `list --sort updated`、`list --sort status --reverse`
- **THEN** 前者按最近更新升序输出，后者按 resolved → outdated → open 逆序输出，`--json` 数组与文本行顺序一致

#### Scenario: 非法排序键
- **WHEN** 用户运行 `diffwalk comment list --sort bogus` 或 `diffwalk comment list --sort=`
- **THEN** 两者以退出码 2 失败，前者标准错误列出 path/line/created/updated/status，后者提示 flag 需要值

### Requirement: comment summary 支持 --sort

`diffwalk comment summary` SHALL 接受 `--sort KEY`（`path` 默认、`total`、`updated`），`total` MUST 按评论总数降序（同数按路径升序），`updated` MUST 按该路径评论的最近更新时间降序（同值按路径升序）；默认 `path` 保持路径升序；未知值与空值 MUST 以退出码 2 失败；`--json` 的 `paths` 数组顺序与文本输出一致。

#### Scenario: 按总数与更新时间排序
- **WHEN** 多个路径评论数不同，用户运行 `summary --sort total` 与 `summary --sort updated`
- **THEN** 前者按总数降序、后者按最近更新时间降序输出路径行（`--json` 同序），计数不变

#### Scenario: 非法值
- **WHEN** 用户运行 `diffwalk comment summary --sort nope`
- **THEN** 退出码 2，标准错误列出 path/total/updated
