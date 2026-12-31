# Spec Delta

## ADDED Requirements

### Requirement: comment summary --by-author 按作者汇总

`comment summary --by-author` SHALL 按根消息作者（空作者归 `unknown`）聚合 `total`/`open`/`resolved`/`outdated`。文本行为 `<author>  total N · open O · resolved R · outdated X`；`--json` 设 `byAuthor: true` 并输出 `authors`（`paths` 为 `[]`，无 `dirs`）；`--jsonl` 每行一个作者对象。作者行 MUST 遵循过滤、`--sort`/`--reverse` 与 `--limit`/`--offset`（`--json` 回显，含 `0`）；`--by-author` 与 `--by-dir` 互斥，`--sort updated` 与 `--depth` 不适用于它（均退出 2）。

#### Scenario: 按作者聚合计数

- **WHEN** 当前范围有 ann 的 2 条 open、bob 的 1 条 open 和 1 条 resolved、claude 的 1 条 outdated，用户运行 `diffwalk comment summary --by-author`
- **THEN** 每行按作者列出 `total`/`open`/`resolved`/`outdated`，头部 `total:` 仍为 5

#### Scenario: JSON 与 JSONL 形态及分页

- **WHEN** 用户运行 `diffwalk comment summary --by-author --sort open --limit 1 --json` 与 `--by-author --jsonl`
- **THEN** JSON 的 `authors` 只含 open 计数最高的作者并回显 `"limit": 1`，`paths` 为 `[]` 且无 `dirs`；JSONL 每行输出一个作者对象

#### Scenario: 冲突与非法值

- **WHEN** 用户运行 `diffwalk comment summary --by-author --by-dir`、`--by-author --sort updated`、`--by-author --depth 2` 或 `--by-author --limit 0`
- **THEN** 均以退出码 2 失败并在 stderr 说明
