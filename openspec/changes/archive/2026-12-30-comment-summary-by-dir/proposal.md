# Proposal: comment summary --by-dir --depth 目录聚合

## Why

`diffwalk stats` 已有 `--by-dir [--depth N]` 目录聚合，但 `comment summary` 只能按文件路径逐行列出计数，审阅者无法快速看到“评论集中在哪些目录/模块”，脚本也无法按目录统计待处理评论。本轮给 `comment summary` 增加 `--by-dir [--depth N]`，复用 stats 的目录键规则，保持一致体验。

## What Changes

- `diffwalk comment summary --by-dir [--depth N]`：把按路径的计数按目录聚合后输出，目录键规则与 `stats --by-dir --depth` 完全一致（`statsDirKeyDepth`：根文件 `"."`，`depth` 默认 1，超过路径段数取父目录）；每组汇总 total/open/resolved/outdated 计数。
- 输出：文本每个目录一行 `<dir>  total N · open N · resolved N · outdated N`；`--json` 在既有字段外附加 `byDir:true`、`depth:N` 与 `dirs` 数组（字段 `dir/total/open/resolved/outdated`，空结果也为 `[]`），`paths` 保持为 `[]`；`--jsonl` 每行一个 `cliDirCounts` 对象。顶层 `counts` 与 `scope/base/head/compare` 不变，总计数等于各目录行之和。
- `--depth` 仅与 `--by-dir` 同用（否则退出 2，错误 `--depth only applies with --by-dir`），值必须为正整数（错误同 stats 风格）；`--by-dir` 与 `--sort updated` 不兼容（目录行无 LatestUpdated，退出 2 说明 `--sort updated only applies without --by-dir`），其余排序键作用于目录行（path=dir 升序、total/open/resolved/outdated 计数降序、并列 dir 升序），`--reverse` 同样翻转。
- 过滤（`--status`/`--path`/`--author`/`--text`/`--since`/`--until`）先作用于评论再聚合，语义与不带 `--by-dir` 一致；`--json` 新增 `byDir`/`depth` 信息字段（`byDir:true`，`depth:N`，仅开启时出现，omitempty）。
- completion：summary 补全加 `--by-dir`、`--depth`；usage/README 同步。
- 测试：新增 `cmd/diffwalk/comment_summary_by_dir_test.go` 覆盖深度聚合、根文件 `.`、depth 越界、排序/reverse、json/jsonl/text 一致性、过滤组合、错误（--depth 无 --by-dir、非法 depth、--sort updated 冲突、未知 sort 文案仍含全部键）。

## Assumptions

- 目录键与 `stats --by-dir --depth` 共用 `statsDirKeyDepth` 与 `parseStatsDepth`，行为完全一致。
- 不带 `--by-dir` 时输出与之前逐字节不变（`paths` 字段与文本行不变）。
