# Design

## 背景

Claude Code 后台会话（`CLAUDE_CODE_SESSION_KIND=bg`，运行在 daemon 的 bg pty host 上）不继承用户终端环境，`TMUX` 为空。用户在 tmux 中附着的会话（如 `cc`）对应的客户端仍在默认 tmux 服务器上，可由 `tmux list-clients` 发现。

## 方案

1. 解析 tmux 目标：
   - 若 `$TMUX` 非空：直接用 `tmux split-window ...`（现状路径）。
   - 否则查询 `tmux list-clients -F '#{client_session} #{client_flags}'`：
     - 选 flags 含 `focused` 的客户端；没有则选第一个含 `attached` 的客户端。
     - 取第一个字段作为 session 名，调用 `tmux split-window -h -d -l 50% -t <session> -c <dir> ...`。
   - 都不可用：输出 `tmux is needed...` 提示并 exit 0。
2. `-t <session>` 指向会话当前窗口的活动 pane；`-d` 保持该 pane 焦点。tmux 的 `split-window -t` 指向 session 时默认作用于其当前 window 的 active pane，已在本地实测成功。
3. 错误处理：`list-clients` 失败/无输出视为无客户端；split 失败仍提示并 exit 0。

## 测试

- fake tmux 脚本根据第一个参数分支：`list-clients` 输出带 `attached,focused` 的假客户端；`split-window` 记录参数。验证 `$TMUX` 为空时仍分屏且参数含 `-t <session>`。
- 无客户端（list-clients 空输出）时输出指引并 exit 0。
- 原有 `$TMUX` 分支测试保持通过。

## 风险与取舍

- [有多个 tmux 服务器（不同 TMUX_TMPDIR/socket）] → 仅查询默认服务器；找不到时退化为提示，符合安全预期。
- [focused 客户端对应的会话可能不是用户期望的] → 优先 focused 是最接近“当前用户终端”的语义；没有 focused 时取第一个 attached。
- [list-clients 输出含空行/异常] → 用 awk 取第一条匹配行并 trim，空结果走提示分支。
