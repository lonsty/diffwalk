# Spec Delta

## ADDED Requirements

### Requirement: comment summary 排序键与 --reverse

`diffwalk comment summary` SHALL 接受 `--sort path|total|open|resolved|outdated|updated`：path（默认，路径升序）、total/open/resolved/outdated（对应计数降序，并列路径升序）、updated（最新更新时间降序，并列路径升序）；并 SHALL 接受 `--reverse` 翻转排好序的最终顺序（含并列）。排序与 `--reverse` MUST 同时作用于文本输出、`--json` 的 `paths` 数组与 `--jsonl` 的行顺序，且 MUST NOT 改变过滤、scope 或计数结果。未知 `--sort` 值或未知标志 MUST 以退出码 2 失败。

#### Scenario: 计数键排序
- **WHEN** 三个文件分别有 open 多、resolved 多、outdated 多的评论，运行 `diffwalk comment summary --sort open` / `--sort resolved` / `--sort outdated`
- **THEN** 各自把对应计数最多的路径排在第一位，并列按路径升序

#### Scenario: reverse 与多格式一致
- **WHEN** 运行 `diffwalk comment summary --sort total --reverse --json`
- **THEN** `paths` 顺序为 `--sort total` 结果的反转，文本与 `--jsonl` 输出同序

#### Scenario: 未知排序值
- **WHEN** 运行 `diffwalk comment summary --sort nope`
- **THEN** 以退出码 2 失败并列出可用值
