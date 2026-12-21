# Design

## Context

插件当前只有 `commands/open.md` + `scripts/open-diffwalk.sh`，同目录复用 pane，输出带 pane id，版本 `0.2.0`。tmux pane 通过 `@diffwalk_dir` 标记；zellij/wezterm/kitty 依赖 cwd 与 diffwalk 命令/标题匹配。

## Goals / Non-Goals

**Goals:**
- 单命令 toggle：存在插件 pane 则关闭，否则打开。
- 版本降为 `0.0.1` 并同步清单、测试、文档。

**Non-Goals:**
- 不引入新的 pane 标记机制（沿用 tmux `@diffwalk_dir` 与标题/命令匹配）。
- 不改其他后端打开命令的既有行为。

## Decisions

- 命令文件改名 `toggle.md`，脚本改名 `toggle-diffwalk.sh`；二进制解析移到打开分支（关闭时不要求 `diffwalk` 在 PATH）。
- 关闭命令：tmux `kill-pane -t <pane>`；zellij `focus-pane-id` + `action close-pane`；wezterm `cli --no-auto-start kill-pane --pane-id`；kitty `kitten @ close-window --match ...`。匹配失败返回非零时输出单行失败提示并退出 0。
- 去掉 `DIFFWALK_PLUGIN_NEW`；脚本输出统一为 `opened/closed diffwalk pane ... at <dir>`。

## Risks / Trade-offs

- kitty/zellij/wezterm 的关闭依赖命令/标题匹配，用户手工在同目录启动 diffwalk 可能被误判；tmux 用 `@diffwalk_dir` 精确匹配。
