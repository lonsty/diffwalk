# Proposal: 查询/过滤输入支持排除项（!term）

## 背景

TUI 的 `/` 过滤与搜索输入（tree 路径过滤、diff 搜索、comments overview 过滤、
repo picker、claude picker、help 搜索）把空格分隔的词作为 AND 包含条件；review 大改动
时经常想"排除测试/文档"，如 `internal -_test` 或 `-docs`，但当前只能正向匹配。fzf、
ripgrep、Vim `:vimgrep` 等成熟工具均支持 `!pattern` 排除（fzf：`!term` 表示不含）。

## 目标

- 所有基于 `queryTerms` 的包含式过滤/搜索支持 `!term`：以 `!` 开头（`!` 后至少一个
  字符）的词表示"不得出现"（对多字段匹配目标：任一被检字段含该子串即不匹配）；
  仅由 `!` 组成的词（`!`、`!!`）按普通词处理（避免歧义）；排除项与包含项 AND 组合。
`comment sessions --match`（共用 `Session.MatchQuery`）同样支持 `!term` 排除并同步文档。
- 覆盖：tree 路径过滤、diff 搜索（行匹配与整文件回退）、comments overview 过滤、
  repo picker 过滤、claude picker 过滤、help 键位搜索；`queryMatchSpans` 不为排除项
  高亮（只高亮包含项）。
- 语义细节：`matchesQueryTerms(text, terms)` 内部区分包含/排除；新增
  `splitQueryTerms(q) (include, exclude []string)` 供调用方按需使用；`!` 前缀只在词首
  生效（`foo!bar` 是普通词）。
- 文档：README Keys 各过滤说明与 help 文本补充 `!term` 排除；completion 无关。
  spec delta `terminal-ui`；新增测试 `internal/ui/filter_negation_test.go`。

## 非目标

- 不改 CLI 的 `--text`/`--path` 过滤语义；不改 ref picker 的模糊匹配；不支持多词
  正则或转义引号。
