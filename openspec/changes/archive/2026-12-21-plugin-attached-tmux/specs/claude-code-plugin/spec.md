## ADDED Requirements

### Requirement: 后台会话自动定位已附着 tmux 客户端分屏
当 `/diffwalk:open` 的脚本环境未设置 `TMUX` 变量时，系统 MUST 查询本机 tmux 的已附着客户端（`tmux list-clients`），优先选择 `focused` 客户端、否则选择首个 `attached` 客户端，并以该客户端所在会话为目标创建右侧分屏（`split-window -h -d -t <session>`）运行 `diffwalk`，MUST NOT 在存在已附着客户端时直接报告缺少 tmux。没有任何已附着客户端时仍输出手动运行指引并退出成功。

#### Scenario: 后台会话无 TMUX 但存在已附着客户端
- **WHEN** Claude Code 后台会话中 `TMUX` 未设置，本机 tmux 有已附着的客户端会话
- **THEN** 脚本以该客户端所在会话为目标创建右侧分屏并运行 `diffwalk`，原客户端 pane 保持焦点

#### Scenario: 多个客户端优先 focused
- **WHEN** 本机 tmux 有多个客户端，其中一个标记为 focused
- **THEN** 脚本选择 focused 客户端所在会话作为分屏目标

#### Scenario: 没有任何已附着客户端
- **WHEN** `TMUX` 未设置且 tmux 没有已附着的客户端（或 list-clients 失败）
- **THEN** 脚本输出可读的手动运行指引并退出成功
