# Proposal: comment CLI 增加 export 子命令（导出 Markdown 供 agent/剪贴板使用）

## Why

`diffwalk comment` CLI 已提供 `list`、`show`、`reply`、`resolve`、`reopen`、`delete`，但导出紧凑 Markdown 评论清单（TUI 的 `y` 功能，含范围提示与回复/解决命令提示）只能从 TUI 触发或读 `.git/diffwalk/comments.md`；agent 或脚本在非交互环境无法直接拿到同一份 Markdown 文本。成熟工具通常在 CLI 提供导出命令（如 PR 评论导出），便于管道传给 LLM/编辑器。

## What Changes

- 新增 `diffwalk comment export [--scope KEY] [--base REF] [--head REF] [--compare MODE] [--status open|resolved|outdated]...`：复用 `comment.Format` 生成与 TUI `y` 导出完全相同的 Markdown（含范围头与命令提示、按路径/行排序、跳过 resolved 评论）；默认只导出 open 评论（与 TUI 一致）；`--status` 允许选择其他状态（例如 `resolved`），未知状态以退出码 2 失败；范围推导规则与 `list` 一致（默认当前工作树，`--scope` 可指定）；状态筛选需范围状态可知（与 `list` 一致）。
- 新增 `diffwalk comment export --out FILE` 可选写文件（默认 stdout）；不修改数据库。
- 更新 `commentUsage`、README 的 Comment CLI 部分、帮助文档及 `comment-cli` 规范。

## Assumptions

- 复用 `comment.Format`（`Format(repoName, scope, base, head, mode, comments)`），其输入为过滤后的评论 map；导出到 stdout 时在末尾输出换行。
- 与 `list` 共用 flags 解析与 scope 推导逻辑，提取公共 helper 避免重复。
