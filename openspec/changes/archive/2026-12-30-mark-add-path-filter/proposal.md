# Proposal: mark add/remove --path PATTERN 批量匹配（glob）

## 背景

`diffwalk mark add|remove` 目前只能列逐个路径或 `--all`；评审时常见"把
internal/** 或 *.md 标记已审"，逐条列出很繁琐，而 `--all` 又太宽。

## 目标

- `mark add` / `mark remove` 新增可重复 `--path PATTERN`（glob，`*`/`?`/`**`，
  文件分隔符 `/`；按 gitignore 风格的 `**` 语义复用 `internal/diff` 的匹配器？
  简要：用 path.Match 风格加 `**` 前缀/后缀支持；与位置参数及 `--all` 互斥，
  但可与 `--dry-run`/`--json`/`--stdin` 组合（--stdin 路径与 pattern 匹配取并集）。
- 匹配集合仅限当前比较的变更文件中匹配者；不匹配任何文件时 exit 0 且 notice
  `no files match <pattern>`（JSON 输出空 paths/count 0）。
- `--path` 作用于 add/remove（clear/prune 不支持，exit 2）；`mark list --path PATTERN`
  可另行？本轮只做 add/remove。
- README Mark CLI、usage、completion（mark add/remove 加 `--path`）、测试
  `cmd/diffwalk/mark_path_filter_test.go`。

## 非目标

- 不做正则、不改变 `mark list` 过滤 flag 集。
