# Proposal: comment CLI --path glob 扩展

## 背景

`mark list/add/remove --path` 与 `stats --path`（第 279/284/285/286 轮）使用 gitignore
风格 glob 选择变更文件，而 `comment list/summary/export/review/resolve/reopen/delete/send`
的 `--path` 目前只是目录前缀匹配（`cliPathMatches`：`path == base || prefix base+"/"`），
无法表达 `internal/**/*_test.go`、`cmd/*.go`、`docs/[a-z]*.md`。用户在同一条命令链里
面对两套路径语义，容易困惑。

## 目标

- 所有 comment 子命令的 `--path` 在保留现有目录前缀语义的同时，接受 glob 模式：
  含 `*`、`?`、`[` 或 `**` 段的值按 gitignore 风格 glob 匹配（与 `mark --path` /
  `stats --path` 完全一致，`matchMarkGlob`）；不含通配符的值保持原有的"目录或文件前缀
  匹配"语义（`internal/ui` 匹配 `internal/ui/...`）。两种形式混合时取并集。
- 非法 glob（如 `--path '['`）在参数校验阶段 exit 2（`invalid --path pattern`），
  不再静默当作前缀匹配。
- 覆盖 `comment list/summary/export/review/send/resolve/reopen/delete` 的 `--path`
  （`comment scopes` 无路径维度，不加）。
- 更新 comment usage 的 `--path` 说明、README Comment CLI 段落、completion 的
  `--path` 提示（若现有提示只写 `--path` 无需改）、comment-cli spec delta；
  新增测试 `cmd/diffwalk/comment_path_glob_test.go`（glob 匹配、前缀兼容、并集、
  非法 glob exit 2、各子命令抽检）。

## 非目标

- 不改 `--author/--text/--status/--since/--until` 过滤语义；不改 TUI 的 `/` 过滤。
