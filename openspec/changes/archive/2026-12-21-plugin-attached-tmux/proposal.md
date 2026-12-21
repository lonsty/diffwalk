# Proposal

## Why

实测在 Claude Code 后台会话（bg pty）中执行 `/diffwalk:open` 时，子进程环境没有 `TMUX` 变量（即使本机 tmux 服务器上有用户当前附着的会话），脚本因此直接提示 `tmux is needed to open a split pane` 并退出，分屏未发生。

后台/守护方式启动的 Claude Code 会话（以及通过 `claude attach` 或远程驱动）继承的环境与用户当前终端不一致，不能只依赖 `$TMUX`。tmux 服务器上有已附着的客户端（`tmux list-clients` 可见 `attached,focused`），可直接定位到该客户端所在会话并分屏。

## What Changes

- `claude-plugin/scripts/open-diffwalk.sh`：
  - `$TMUX` 非空时走原有路径（在当前 tmux 窗口分屏）。
  - `$TMUX` 为空但本机 tmux 有已附着客户端时，选择 focused 客户端（否则第一个 attached 客户端）的会话作为 target，用 `split-window -h -d -t <session>` 在该会话当前窗口分屏。
  - 二者都没有时仍输出指引并 exit 0。
- 新增脚本测试：fake tmux 返回 attached/focused 客户端时验证脚本带 `-t <session>` 调用、无客户端时给出提示。
- 更新 `claude-code-plugin` 规格、`claude-plugin/README.md` 与根 README 说明回退行为。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `claude-code-plugin`: 插件命令在 `$TMUX` 缺失时自动定位已附着的 tmux 客户端会话并分屏。

## Impact

- 仅修改插件脚本、插件/根 README、测试与规格；不影响 Go 主程序。
