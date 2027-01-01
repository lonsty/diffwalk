# Proposal: diffwalk stats 支持 --path 路径 glob 过滤

## 背景

`diffwalk stats` 统计整个变更集（含低关注文件按目录/状态分解），但无法只看某类路径
（如 `internal/**` 或 `cmd/**/*_test.go`）；审阅大改动时想看单个子目录或排除文档的
统计，只能靠 `--by-dir` 事后心算。`mark add/remove --path` 已提供 gitignore 风格 glob
（`*`/`?`/`[...]` 单段、`**` 跨段、区分大小写），可直接复用同一语义。

## 目标

- `diffwalk stats --path PATTERN`（可重复；值整体为一个 glob，不按逗号切分；末尾空格
  保留；支持 `--path=PATTERN`）：只统计匹配任一 PATTERN 的变更文件；与 `--by-dir`
  （含 `--depth`）、`--by-status`、`--sort`、`--limit/--offset`、`--json`/`--jsonl`
  及空白视图选项组合时均基于过滤后的文件集。
- 多个 PATTERN 取并集；匹配语义与 `mark add --path` 完全一致（复用 `matchMarkGlob` /
  `validateMarkGlob` / `extractMarkPaths`）。非法 glob（如 `[`）或缺失值退出 2。
- 无匹配文件时文本输出 `no files`（exit 0），JSON 计数全 0 且 `dirs`/`statuses` 为空数组。
- 更新 usage/synopsis、README Stats 段、completion（stats 加 `--path`）、cli-stats 与
  cli-completion spec delta；新增测试 `cmd/diffwalk/stats_path_filter_test.go`。

## 非目标

- 不改 `comment`/`mark` 的 `--path` 语义（comment 的 `--path` 仍是目录前缀匹配）。
