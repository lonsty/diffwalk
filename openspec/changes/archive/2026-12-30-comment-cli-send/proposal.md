# Proposal: comment CLI 增加 sessions 与 send 子命令（向运行中的 Claude Code 会话发送评论）

## Why

TUI 里用户可以用 `Y` 把当前范围的 open 评论导出并发送给本机运行中的 Claude Code 会话（见 claude-session-send 规格），但脚本/agent 只能用 `diffwalk comment export` 拿到文本自行处理，无法复现“只发给本仓库的真实在跑会话、写 `.git/diffwalk/comments.md` 副本、校验可发送性”的完整流程。成熟 CLI（git push、gh pr comment、tmux send-keys）都提供非交互的同一动作入口；`internal/claude` 的会话发现与发送逻辑已经就绪，只是只接了 TUI 一处。

## What Changes

- 新增 `diffwalk comment sessions [--json] [--match QUERY]`：列出本机运行中的 Claude Code 会话（复用 `claude.DefaultSessions(cwd)`；`CLAUDE_CONFIG_DIR` 可覆盖登记目录），文本每行 `name  id  status  cwd  (not sendable)?`，`--json` 输出 `pid`/`sessionId`/`name`/`cwd`/`status`/`sendable` 数组（空为 `[]`，文本 `no running Claude sessions`）；`--match QUERY` 按 `Session.MatchQuery` 过滤（名称/目录/ID，大小写不敏感）。
- 新增 `diffwalk comment send --to TARGET [--dry-run] [--json] [--status ...] [--path ...] [--author ...] [--text ...] [--scope/--base/--head/--compare]`：
  - 选择目标会话：按会话 ID 全匹配、显示名、会话 ID 前缀或 PID 字符串匹配当前运行会话；无匹配退出码 1 并列出现有会话；多个匹配退出码 2 并点名候选要求更精确的 `--to`。
  - 评论文本与 `export` 默认集合一致（open、排除 outdated/resolved，按 `--path`/`--author`/`--text` 过滤；`--status` 需要 outdated 状态可知，若使用则沿用 export 规则）；无 open 评论时退出码 1 并提示 `no open comments`（与 TUI 一致），不写副本不发送。
  - 非 dry-run 先原子写 `.git/diffwalk/comments.md`（发送失败也保留），再经会话本地 Unix 套接字用 `claude.Send` 发送（auth + user 两帧）；发送失败退出码 1 并输出可读原因；不启动任何新进程。
  - `--dry-run` 只解析目标与文本，不写副本不连接套接字；`--json` 输出 `action`（sent）/`session`（显示名）/`sessionId`/`pid`/`copy`（副本路径，dry-run 为空）/`count`/`dryRun?`。
- `commentUsage` 与 README 增加两子命令说明与示例。
- 测试 `cmd/diffwalk/comment_send_test.go`：用真实 unix 套接字 + `CLAUDE_CONFIG_DIR` 假登记（当前进程 PID 与 `/proc` starttime 或空 procStart）验证 sessions 列表/过滤/JSON、send 成功收到 auth/user 帧并写副本、`--dry-run` 不连接、多匹配/无匹配/不可发送/无评论错误、`--json` 形状。

## Assumptions

- 只读/发送类命令不修改评论、范围或 marks 行（写 `.git/diffwalk/comments.md` 副本除外，与 TUI 一致）。
- 发送协议、超时（`claude.DefaultTimeout`）与会话筛选规则完全复用 `internal/claude`，不另写一套。
