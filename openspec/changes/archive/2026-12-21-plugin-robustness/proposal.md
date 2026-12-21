# Proposal

## Why

当前 `claude-code-plugin` 只支持 tmux，且每次 `/diffwalk:open` 都无条件新建 pane：

1. 多个终端复用器/终端用户（zellij、wezterm、kitty）无法分屏，只能看到 tmux 提示或手动运行。
2. 重复调用 `/diffwalk:open` 会不断打开新 pane，可能无限堆积同目录 diffwalk。
3. 没有后端时只提示 “run diffwalk in <dir>”，没有给可复制的命令或终端能力说明。
4. 命令参数经 `!` 动态 shell 传入存在注入/转义风险，不应假设用户一定在 tmux。

## What Changes

- 插件脚本 `open-diffwalk.sh` 改为探测已检测到/可用的分屏后端并优先使用：
  - tmux（保留 attached-client 回退）；用 pane 用户选项 `@diffwalk_dir` 标记，同目录已有存活的 diffwalk pane 时复用并聚焦，不新建。
  - zellij（`$ZELLIJ` 或 `zellij action list-panes --json` 可用）：`new-pane -d right --cwd ... --name diffwalk --no-focus --close-on-exit -- <bin>`；同 `pane_cwd`+命令已是 diffwalk 的 pane 复用并 `focus-pane-id`。
  - wezterm（仅 `WEZTERM_PANE` 存在或 `wezterm cli --no-auto-start list` 成功时）：`split-pane --right --cwd ... -- <bin>`，用 OSC 2 标题 `diffwalk:<dir>` 标记，同标题/同 cwd 的 pane 用 `activate-pane` 复用；绝不 auto-start mux。
  - kitty（`KITTY_LISTEN_ON` 存在且 `kitten @ ls` 成功时）：`launch --location=vsplit --cwd ... --title diffwalk:<dir> --keep-focus --focus-existing ... -- <bin>`；远程控制不可用时退化。
  - 无可用后端：打印可复制命令 `cd <dir> && diffwalk`、可通过 `/diffwalk:open <dir>` 指定项目、以及安装/启用任一后端的提示，exit 0。
- 去重语义：同目录已有由插件打开且存活的 diffwalk pane 时复用并聚焦，输出 `reused diffwalk pane ...`；不新建。`DIFFWALK_PLUGIN_NEW=1` 可强制新建。
- 参数处理：脚本仍接受目录参数，但命令 Markdown 不再把 `$ARGUMENTS` 直接拼进 shell 命令；目录可选从前缀环境变量或参数传递，脚本内部严格校验目录存在。
- 更新根 README 与插件 README、规格与测试。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

（无）

新增 ADDED requirements 追加到 `claude-code-plugin`：多后端分屏、同目录去重、无后端指引。

## Impact

- `claude-plugin/scripts/open-diffwalk.sh`、`claude-plugin/commands/open.md`、`claude-plugin/README.md`、根 `README.md`。
- `internal/plugin/plugin_test.go` 扩展 fake tmux/zellij/wezterm/kitty 测试。
- 不修改 Go 主程序；不写入用户 Claude 设置；不自动启动终端/复用器。
