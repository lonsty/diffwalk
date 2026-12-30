# Spec Delta

## ADDED Requirements

### Requirement: comment list 与 summary 支持 --jsonl 输出
`diffwalk comment list --jsonl` SHALL 按与 `--json` 相同的过滤与排序顺序（含 `--sort`/`--reverse`），为每条匹配评论向 stdout 输出一行紧凑 JSON，对象字段与 `list --json` 数组元素相同；无匹配时 MUST 输出 0 字节。`diffwalk comment summary --jsonl` SHALL 为每个路径计数输出一行紧凑 JSON（字段 `path`、`total`、`open`、`resolved`、`outdated`），顺序与 `summary --json` 的 `paths` 一致；无路径时 MUST 输出 0 字节。`--jsonl` 与 `--json` 互斥（list 还与 `--count` 互斥），同时给出时 MUST 写 stderr 并以退出码 2 结束。usage 与 README MUST 说明 `--jsonl`。

#### Scenario: list --jsonl 逐行输出与过滤排序
- **WHEN** 当前 scope 有三条评论，运行 `diffwalk comment list --jsonl --sort created`，以及带 `--path` 过滤和 `--reverse`
- **THEN** 每条评论一行紧凑 JSON，字段与 `list --json` 元素一致，顺序与 `--sort`/`--reverse` 相同；过滤结果为空时输出 0 字节

#### Scenario: summary --jsonl 与互斥校验
- **WHEN** 运行 `diffwalk comment summary --jsonl`，或运行 `diffwalk comment list --jsonl --json`、`diffwalk comment list --jsonl --count`、`diffwalk comment summary --jsonl --json`
- **THEN** summary 每个路径一行 `{path,total,open,resolved,outdated}`，顺序与 `summary --json` 的 `paths` 一致；每个互斥组合（含三 flag 同时给出）写 stderr 并退出码 2
