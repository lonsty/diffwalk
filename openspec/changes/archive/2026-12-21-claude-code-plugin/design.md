# Design

## 调研结论

- Claude Code 插件可打包 `commands/`（Markdown + YAML frontmatter）、`skills/`、`agents/`、`hooks/`、MCP、`bin/` 等；manifest 位于 `.claude-plugin/plugin.json`。
- Claude Code 没有内建把任意 TUI 嵌入会话侧栏的能力；`--tmux`/`--worktree` 只用于 agent teams 分屏，Desktop 的 panes 与 mods 都不是通用 TUI 嵌入方案。
- 可行的会话内分屏方式：插件命令通过 `!` 动态 shell 执行脚本，脚本调用终端复用器（优先 tmux 3.x `split-window`）。tmux `split-window -h -d` 可在不抢走 Claude 会话焦点的情况下新增右侧 pane。
- 会话环境变量：`CLAUDE_CODE_SESSION_ID`（不是 `CLAUDE_SESSION_ID`）；`CLAUDE_PROJECT_DIR` 在插件命令 Markdown 中可展开，但 Bash 子进程环境不一定有；`${CLAUDE_PLUGIN_ROOT}` 在命令 Markdown 的 `!` shell 与脚本路径中可用。
- 命令命名空间：插件 `diffwalk` 的命令 `open` 呈现为 `/diffwalk:open`；也提供命令行参数 `--dir`/位置参数。

## 设计

### 目录结构

```
claude-plugin/
├── .claude-plugin/
│   ├── plugin.json
│   └── marketplace.json       # 可选：本地 marketplace 清单
├── commands/
│   └── open.md
├── scripts/
│   └── open-diffwalk.sh
└── README.md
```

### 命令行为

`commands/open.md`：

```markdown
---
description: Open diffwalk in a side pane beside this Claude Code session.
argument-hint: "[repo-dir]"
allowed-tools: Bash(bash *)
---
!`bash "${CLAUDE_PLUGIN_ROOT}/scripts/open-diffwalk.sh" "$ARGUMENTS"`
```

- `$ARGUMENTS` 作为可选目录传给脚本；无参数时由脚本解析当前项目。

### 脚本 `scripts/open-diffwalk.sh`

1. 确定目标目录：
   - 若传入参数且为有效目录，使用之；
   - 否则在当前目录尝试 `git rev-parse --show-toplevel`；
   - 否则使用 `$CLAUDE_PROJECT_DIR`；
   - 否则使用 `$PWD`（交给 diffwalk 的仓库选择器）。
2. 检查 `diffwalk`：优先 `command -v diffwalk`，否则 `$HOME/go/bin/diffwalk`；找不到时输出指引（`go install github.com/lonsty/diffwalk/cmd/diffwalk@latest`）并退出 0（避免 `!` 命令让整个斜杠命令失败）。
3. 若在 tmux（`$TMUX` 非空且 `command -v tmux`）：
   - 使用 `tmux split-window -h -d -c "$dir" -P -F '#{pane_id}' "$diffwalk"`（或 `exec diffwalk`），输出成功提示（pane id、目录）。
   - 允许环境变量 `DIFFWALK_PANE_WIDTH`/`DIFFWALK_PANE_SIZE` 配置宽度（如 `-l 50%`）；默认 `-l 50%` 或保持简单（默认 tmux 均分合理）。实现时固定 `-l 50%` 或通过 `-p 50`？选择 `-l 50%` 并在 tmux 版本不支持时回退无 `-l`。
4. 非 tmux 时：打印清晰提示（“diffwalk plugin needs tmux for split panes; run `diffwalk` in this directory: ...”）并退出 0。
5. 所有外部命令失败时都打印可读错误并返回 0 或非零？对于 `!` 动态命令，失败会中止命令渲染；按调研结论应尽量 exit 0 并输出提示/指引，让用户看到原因。脚本自身参数/路径错误可用非零但顶层包装 `|| true` 确保命令可见。最终决定：缺失工具/不支持复用器时 exit 0；显式传入无效目录时打印错误并 exit 1。

### 测试

- 在 `internal/plugin` 或 `cmd` 外部用 Go 测试 `claude-plugin/scripts/open-diffwalk.sh`：构造临时目录/假 `diffwalk`/假 `tmux` 脚本（记录参数），验证：
  - 参数目录有效 → 传给 `-c` 的目录正确；
  - git 仓库检测 → 传入子目录时使用 `git rev-parse --show-toplevel`；
  - 无 tmux → 输出指引且退出 0；
  - 无 diffwalk → 输出安装指引且退出 0；
  - tmux 分支调用 `split-window -h -d -c <dir>` 并保持 focus。
- `claude plugin validate --strict claude-plugin` 通过（需要 README ≥40 words；图标为可选警告，strict 下 warning 会失败，需要加 icon.png 或调整文档验证命令为普通 validate；最终通过 `claude plugin validate`（非 strict）或提供 PNG icon）。

## 风险与取舍

- [插件校验 strict 需要 icon PNG] → 生成 512x512 PNG（使用 Go 或 Python 标准库，无额外依赖）放到 `claude-plugin/.claude-plugin/icon.png`，使其通过 `claude plugin validate --strict`。
- [Bash 工具环境无 CLAUDE_PROJECT_DIR] → 脚本主要依赖命令执行时的 `$PWD` 和 `git rev-parse`，并兜底 `$CLAUDE_PROJECT_DIR`。
- [非 tmux 用户] → 不报错，打印手动运行 hint，退出 0，保证命令体验不崩。
- [已有 diffwalk 会话中重复唤出] → `tmux split-window` 每次新 pane；可在文档说明。
- [zellij/wezterm] → README 说明 tmux 为主，其它复用器可自行调用 `diffwalk`；当前实现聚焦 tmux（明确检测）。
