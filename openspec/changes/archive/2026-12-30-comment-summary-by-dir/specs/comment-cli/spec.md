# Spec Delta

## ADDED Requirements

### Requirement: comment summary --by-dir --depth 目录聚合

`diffwalk comment summary --by-dir [--depth N]` SHALL 先把过滤后的评论计数按目录聚合再输出，目录键规则 MUST 与 `stats --by-dir --depth` 一致（根文件归入 `.`，默认 depth 1，取路径前 N 段，段数不足取父目录）。文本每个目录一行 `<dir>  total N · open N · resolved N · outdated N`；`--json` 附加 `byDir:true`、`depth:N` 与 `dirs` 数组（每项 `dir/total/open/resolved/outdated`）且 `paths` 为 `[]`；`--jsonl` 每行一个目录对象；顶层 `counts` 与 scope/base/head/compare 不变。不带 `--by-dir` 时输出 MUST 逐字节不变。

#### Scenario: 目录聚合与深度
- **WHEN** 评论分布在 `a.txt`、`pkg/a.go`、`pkg/sub/b.go`，用户运行 `diffwalk comment summary --by-dir` 与 `--by-dir --depth 2`
- **THEN** depth 1 输出 `.` 与 `pkg` 两行（pkg 汇总两文件计数），depth 2 输出 `pkg` 与 `pkg/sub` 两行，各目录计数之和等于顶层 total

#### Scenario: JSON 形状
- **WHEN** 用户运行 `diffwalk comment summary --by-dir --json`
- **THEN** `byDir` 为 true、`depth` 为 1、`paths` 为 `[]`、`dirs` 含目录计数，`counts` 不变

### Requirement: comment summary --by-dir 排序与参数校验

`--by-dir` 时 `--sort` 作用于目录行：`path`（默认）按目录名升序，`total`/`open`/`resolved`/`outdated` 按计数降序并列按目录名升序，`--reverse` 翻转最终顺序；`--by-dir` 与 `--sort updated` 组合 MUST 以退出码 2 拒绝。`--depth` 仅可与 `--by-dir` 同用（否则退出 2），值必须为正整数（非法值退出 2）。

#### Scenario: 按计数排序并反转
- **WHEN** 用户运行 `diffwalk comment summary --by-dir --sort total` 与 `--by-dir --sort total --reverse`
- **THEN** 前者按目录 total 降序（并列目录名升序），后者为其完全反转

#### Scenario: 参数错误
- **WHEN** 用户运行 `diffwalk comment summary --depth 2`、`--by-dir --depth 0` 或 `--by-dir --sort updated`
- **THEN** 三者均以退出码 2 失败并在 stderr 说明
