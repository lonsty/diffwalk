## ADDED Requirements

### Requirement: 插件分屏支持多种终端后端并按环境选择
`/diffwalk:open` 的脚本 MUST 根据当前会话环境选择已检测到的分屏后端，而 MUST NOT 仅支持 tmux 或假设用户一定运行在 tmux 中。后端优先级为 tmux（`$TMUX` 或已附着客户端）→ zellij（`$ZELLIJ`）→ wezterm（`$WEZTERM_PANE`）→ kitty（`$KITTY_LISTEN_ON`），每个后端 MUST 在其当前会话/窗口中创建右侧分屏并保持原 pane 焦点；MUST NOT 自动启动 tmux/zellij/wezterm/kitty 服务器或新终端窗口。后端无可用能力或命令失败时，脚本 MUST 输出可复制的 `cd '<dir>' && diffwalk` 与可用终端后端说明，并退出成功。

#### Scenario: zellij 会话内分屏
- **WHEN** 会话环境有 `$ZELLIJ` 且脚本检测到 zellij 可用
- **THEN** 脚本使用 `zellij action new-pane` 在右侧创建 pane、设置 cwd 与 diffwalk 命令、不抢焦点，并报告新 pane

#### Scenario: wezterm 会话内分屏
- **WHEN** 会话环境有 `$WEZTERM_PANE` 且 wezterm CLI 可用
- **THEN** 脚本使用 `wezterm cli split-pane --right --cwd <dir>` 创建 pane 并运行 diffwalk，不自动启动 wezterm mux

#### Scenario: kitty 会话内分屏
- **WHEN** 会话环境有 `$KITTY_LISTEN_ON` 且 kitten 远程控制可用
- **THEN** 脚本使用 `kitten @ launch --location=vsplit --cwd <dir>` 打开保持当前窗口焦点的 diffwalk 窗口

#### Scenario: 没有可用分屏后端
- **WHEN** 会话不在任何受支持的终端复用器/终端内或所需 CLI 不可用
- **THEN** 脚本输出 `cd '<dir>' && diffwalk` 等可复制命令和后端说明并退出 0，不报错中断命令

### Requirement: 同目录 diffwalk pane 去重复用
同一分屏后端下，若该目录已存在由插件打开的存活 diffwalk pane，再次执行 `/diffwalk:open` MUST 复用并聚焦已有 pane，MUST NOT 重复新建 pane；设置环境变量 `DIFFWALK_PLUGIN_NEW=1` 时 MUST 强制新建。复用或聚焦失败时 MUST 仍给出可读提示并退出成功。

#### Scenario: tmux 同目录重复打开
- **WHEN** 用户在同一目录已有插件打开的 diffwalk pane 时再次运行 `/diffwalk:open`
- **THEN** 脚本聚焦已有 pane 并输出 `reused diffwalk pane ...`，不新建 pane

#### Scenario: 强制新建
- **WHEN** 设置 `DIFFWALK_PLUGIN_NEW=1` 后运行 `/diffwalk:open`
- **THEN** 脚本忽略已有 pane 并新建分屏

#### Scenario: zellij 同目录重复打开
- **WHEN** zellij 当前会话中已有同目录 diffwalk pane 时再次运行
- **THEN** 脚本使用 `focus-pane-id` 复用已有 pane，不新建

### Requirement: 插件命令参数不经动态 shell 拼接
插件斜杠命令的 Markdown MUST NOT 将用户提供的参数（`$ARGUMENTS`）直接拼接进动态执行的 shell 命令；目录定位 MUST 仅由脚本基于受控环境（显式传入的经校验目录、git 根、`CLAUDE_PROJECT_DIR`、`$PWD`）完成。

#### Scenario: 命令调用脚本不拼接参数
- **WHEN** 用户运行 `/diffwalk:open`，或携带任意包含 shell 元字符的文本
- **THEN** 动态 shell 只执行固定脚本路径，不把该文本作为 shell 命令片段求值
