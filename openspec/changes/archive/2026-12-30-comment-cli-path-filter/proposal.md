# Proposal: comment list/export 支持 --path 按路径过滤

## Why

Agent 在修复某个文件时只需要该文件的评论线程（`list` 查看、`export` 生成修复清单），目前只能拿到整个范围的评论后自行过滤文本/JSON。成熟 CLI（`gh pr view --json` 可按文件过滤、`git diff -- <paths>`）提供路径过滤入口。

## What Changes

- `diffwalk comment list` 与 `diffwalk comment export` 新增可重复/逗号分隔的 `--path PATH`（与 `--status` 同样解析）：只保留路径等于参数或以该前缀（目录，如 `internal/ui/`）开头的评论；无匹配时 `list` 输出 `no comments`（不显示 stored scopes 提示，因为这是过滤而非范围为空）、`export` 只输出范围头（`comments: 0`）。`--path` 不影响数据库。
- 更新 `commentUsage`、README Comment CLI 用法与说明、`comment-cli` 规范。
- 测试覆盖 `list` 文本/JSON、`export`、多 `--path` 与逗号分隔、目录前缀、无匹配、`--path` 与 `--status` 组合。

## Assumptions

- 路径匹配为精确路径或目录前缀（参数以 `/` 结尾，或目标路径以 `param+"/"` 开头），大小写敏感，与 git/文件树路径一致（root-relative、`/` 分隔）。
- `show` 不需要 `--path`（按 id 精确查询）。
