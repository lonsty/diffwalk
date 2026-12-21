# claude-code-plugin Specification

## Purpose

TBD - created by archiving change claude-code-plugin. Update Purpose after archive.

## Requirements

### Requirement: Claude Code 插件命令分屏唤出 diffwalk
系统 SHALL 提供可被 Claude Code 以插件形式加载的目录 `claude-plugin/`，其中包含插件清单（`.claude-plugin/plugin.json`）与唯一的斜杠命令 `commands/toggle.md`。用户在 Claude Code 会话内调用 `/diffwalk:toggle [repo-dir]` 时，插件 MUST 通过动态 shell 执行随插件打包的脚本：若当前目录（或解析出的项目目录）下存在插件打开的存活 diffwalk pane 则关闭它，否则在 tmux 中创建并排的右侧分屏（`split-window -h`，不抢走当前 Claude 会话所在 pane 的焦点）并启动 `diffwalk`，将工作目录定位到当前工作区所属的 git 仓库根目录；如果当前目录不在 git 仓库内，则定位到传入参数目录、`CLAUDE_PROJECT_DIR` 或当前目录，由 diffwalk 的仓库选择器展示项目。

#### Scenario: 在 git 仓库内调用插件命令
- **WHEN** 用户位于 git 仓库的会话中运行 `/diffwalk:toggle` 且该目录无插件 diffwalk pane
- **THEN** 脚本在 tmux 中新建右侧 pane，pane 位于仓库根目录并运行 `diffwalk`，原 Claude 会话 pane 保持焦点

#### Scenario: 传入目录参数
- **WHEN** 用户运行 `/diffwalk:toggle /path/to/repo`
- **THEN** 分屏 pane 的工作目录为该路径并运行 `diffwalk`

#### Scenario: 非 tmux 或缺少依赖
- **WHEN** 当前环境不在 tmux 中，或未找到 `diffwalk` 可执行文件且需要打开新 pane
- **THEN** 命令输出可读的手动运行指引并退出成功，不导致命令执行失败或破坏会话

#### Scenario: 插件清单校验
- **WHEN** 对 `claude-plugin/` 运行 `claude plugin validate`
- **THEN** 清单与命令结构校验通过，命令被识别为 `diffwalk:toggle`

### Requirement: 后台会话自动定位已附着 tmux 客户端分屏
当 `/diffwalk:toggle` 的脚本环境未设置 `TMUX` 变量时，系统 MUST 查询本机 tmux 的已附着客户端（`tmux list-clients`），优先选择 `focused` 客户端、否则选择首个 `attached` 客户端，并以该客户端所在会话为目标创建右侧分屏（`split-window -h -d -t <session>`）运行 `diffwalk`，MUST NOT 在存在已附着客户端时直接报告缺少 tmux。没有任何已附着客户端时仍输出手动运行指引并退出成功。

#### Scenario: 后台会话无 TMUX 但存在已附着客户端
- **WHEN** Claude Code 后台会话中 `TMUX` 未设置，本机 tmux 有已附着的客户端会话且该目录无插件 diffwalk pane
- **THEN** 脚本以该客户端所在会话为目标创建右侧分屏并运行 `diffwalk`，原客户端 pane 保持焦点

#### Scenario: 多个客户端优先 focused
- **WHEN** 本机 tmux 有多个客户端，其中一个标记为 focused
- **THEN** 脚本选择 focused 客户端所在会话作为分屏目标

#### Scenario: 没有任何已附着客户端
- **WHEN** `TMUX` 未设置且 tmux 没有已附着的客户端（或 list-clients 失败）
- **THEN** 脚本输出可读的手动运行指引并退出成功

### Requirement: 从仓库根 marketplace 安装插件
系统 SHALL 在仓库根提供 `.claude-plugin/marketplace.json` marketplace 清单，列出 `diffwalk` 插件且其 `source` 指向 `./claude-plugin`，使 `claude plugin marketplace add <repo>` 可从仓库根（包括 GitHub 仓库 `lonsty/diffwalk`）发现并安装插件。`claude-plugin/` 插件目录 MUST 保持自身 `.claude-plugin/plugin.json` 清单可被 `claude plugin validate` 校验。

#### Scenario: 从 GitHub 仓库根添加 marketplace 并安装
- **WHEN** 用户运行 `claude plugin marketplace add lonsty/diffwalk` 后运行 `claude plugin install diffwalk@diffwalk`
- **THEN** marketplace 从仓库根 `.claude-plugin/marketplace.json` 加载，插件从仓库的 `claude-plugin/` 目录安装成功

#### Scenario: 本地仓库根安装
- **WHEN** 用户在本地 diffwalk 仓库根运行 `claude plugin marketplace add /path/to/diffwalk`
- **THEN** marketplace 成功添加，`claude plugin install diffwalk@diffwalk` 安装 `claude-plugin/` 中的插件

### Requirement: 插件分屏支持多种终端后端并按环境选择
`/diffwalk:toggle` 的脚本 MUST 根据当前会话环境选择已检测到的分屏后端，而 MUST NOT 仅支持 tmux 或假设用户一定运行在 tmux 中。后端优先级为 tmux（`$TMUX` 或已附着客户端）→ zellij（`$ZELLIJ`）→ wezterm（`$WEZTERM_PANE`）→ kitty（`$KITTY_LISTEN_ON`），每个后端 MUST 在其当前会话/窗口中创建右侧分屏并保持原 pane 焦点；MUST NOT 自动启动 tmux/zellij/wezterm/kitty 服务器或新终端窗口。后端无可用能力或命令失败时，脚本 MUST 输出可复制的 `cd '<dir>' && diffwalk` 与可用终端后端说明，并退出成功。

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
同一分屏后端下，若该目录已存在由插件打开的存活 diffwalk pane，再次执行 `/diffwalk:toggle` MUST 关闭该 pane（MUST NOT 重复新建 pane），并输出单行 `closed diffwalk pane ...`；不存在时 MUST 按后端规则打开新分屏并输出 `opened diffwalk pane ...`。关闭 MUST ONLY 作用于插件标记或匹配的 pane，MUST NOT 关闭其他 pane。`DIFFWALK_PLUGIN_NEW` 环境变量 MUST 不再改变行为。关闭失败时 MUST 给出可读提示并退出成功。

#### Scenario: tmux 同目录重复打开
- **WHEN** 用户在同一目录已有插件打开的 diffwalk pane 时再次运行 `/diffwalk:toggle`
- **THEN** 脚本使用 `kill-pane -t <pane>` 关闭已有 pane 并输出 `closed diffwalk pane ...`，不新建 pane

#### Scenario: 强制新建
- **WHEN** 设置 `DIFFWALK_PLUGIN_NEW=1` 后运行 `/diffwalk:toggle`
- **THEN** 脚本忽略该变量，仍按开关语义关闭已有插件 pane 或打开新 pane

#### Scenario: zellij 同目录重复打开
- **WHEN** zellij 当前会话中已有同目录 diffwalk pane 时再次运行 `/diffwalk:toggle`
- **THEN** 脚本使用 `focus-pane-id` 后再 `action close-pane` 关闭已有 pane，不新建

### Requirement: 插件命令参数不经动态 shell 拼接
插件斜杠命令的 Markdown MUST NOT 将用户提供的参数（`$ARGUMENTS`）直接拼接进动态执行的 shell 命令；目录定位 MUST 仅由脚本基于受控环境（显式传入的经校验目录、git 根、`CLAUDE_PROJECT_DIR`、`$PWD`）完成。

#### Scenario: 命令调用脚本不拼接参数
- **WHEN** 用户运行 `/diffwalk:open`，或携带任意包含 shell 元字符的文本
- **THEN** 动态 shell 只执行固定脚本路径，不把该文本作为 shell 命令片段求值

### Requirement: 插件版本随行为升级且与清单一致
`claude-plugin/.claude-plugin/plugin.json` MUST 使用语义化版本，在当前未正式发布阶段 MUST 使用 `0.0.1`，MUST NOT 使用 `0.1.0` 或更高版本；marketplace 清单中的插件条目 MUST 与该版本一致。插件 README 与根 README MUST 说明升级流程（`claude plugin marketplace update diffwalk`、`claude plugin update diffwalk@diffwalk`、`/reload-plugins`），并说明 `claude plugin update` 不降级，已缓存更高版本的安装需先删除旧 cache 目录再更新。

#### Scenario: 已安装插件升级到新版本
- **WHEN** 仓库插件版本提升后，用户运行 `claude plugin marketplace update diffwalk` 和 `claude plugin update diffwalk@diffwalk`
- **THEN** 插件 cache 更新到新版本目录，`/diffwalk:toggle` 使用新版脚本

#### Scenario: 清单版本一致
- **WHEN** 对插件目录运行 `claude plugin validate --strict claude-plugin`
- **THEN** 校验通过，`plugin.json` 版本为合法的语义化版本 `0.0.1`

### Requirement: 插件单命令切换开关
插件 MUST 只提供一个斜杠命令 `/diffwalk:toggle`（`commands/toggle.md`），MUST NOT 保留独立的 `/diffwalk:open` 命令。没有插件 diffwalk pane 时 MUST 打开新分屏并输出单行 `opened diffwalk pane ...`；关闭与打开的输出 MUST 保持单行简短。关闭 MUST 仅作用于插件标记或匹配的 pane（tmux `@diffwalk_dir`；zellij 同目录且命令含 diffwalk；wezterm 标题 `diffwalk:<dir>` 或同目录标题前缀；kitty 同 cwd 且标题 `diffwalk:`）。关闭失败时 MUST 输出单行提示并退出成功。

#### Scenario: 同目录没有 pane 时打开
- **WHEN** 当前目录没有插件打开的 diffwalk pane 时运行 `/diffwalk:toggle`
- **THEN** 脚本按后端规则打开新的分屏 pane 并输出 `opened diffwalk pane ...`

#### Scenario: 只关闭插件 pane
- **WHEN** 同一目录存在其他 pane 或用户自己启动的 diffwalk，但没有插件标记的 pane
- **THEN** 脚本不关闭已有 pane，而是按规则打开新的分屏

#### Scenario: 关闭失败提示
- **WHEN** 后端关闭命令返回失败
- **THEN** 脚本输出单行失败提示并退出 0
