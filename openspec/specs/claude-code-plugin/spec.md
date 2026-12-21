# claude-code-plugin Specification

## Purpose

TBD - created by archiving change claude-code-plugin. Update Purpose after archive.

## Requirements

### Requirement: Claude Code 插件命令分屏唤出 diffwalk
系统 SHALL 提供可被 Claude Code 以插件形式加载的目录 `claude-plugin/`，其中包含插件清单（`.claude-plugin/plugin.json`）与斜杠命令（`commands/open.md`）。当用户在 Claude Code 会话内调用该命令（`/diffwalk:open [repo-dir]`）时，插件 MUST 通过动态 shell 执行随插件打包的脚本：在 tmux 中创建并排的右侧分屏（`split-window -h`，不抢走当前 Claude 会话所在 pane 的焦点），在该分屏中启动 `diffwalk`，并将工作目录定位到当前工作区所属的 git 仓库根目录；如果当前目录不在 git 仓库内，则定位到传入参数目录、`CLAUDE_PROJECT_DIR` 或当前目录，由 diffwalk 的仓库选择器展示项目。

#### Scenario: 在 git 仓库内调用插件命令
- **WHEN** 用户位于 git 仓库的会话中运行 `/diffwalk:open`
- **THEN** 脚本在 tmux 中新建右侧 pane，pane 位于仓库根目录并运行 `diffwalk`，原 Claude 会话 pane 保持焦点

#### Scenario: 传入目录参数
- **WHEN** 用户运行 `/diffwalk:open /path/to/repo`
- **THEN** 分屏 pane 的工作目录为该路径并运行 `diffwalk`

#### Scenario: 非 tmux 或缺少依赖
- **WHEN** 当前环境不在 tmux 中，或未找到 `diffwalk` 可执行文件
- **THEN** 命令输出可读的手动运行指引并退出成功，不导致命令执行失败或破坏会话

#### Scenario: 插件清单校验
- **WHEN** 对 `claude-plugin/` 运行 `claude plugin validate`
- **THEN** 清单与命令结构校验通过，命令被识别为 `diffwalk:open`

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

### Requirement: 从仓库根 marketplace 安装插件
系统 SHALL 在仓库根提供 `.claude-plugin/marketplace.json` marketplace 清单，列出 `diffwalk` 插件且其 `source` 指向 `./claude-plugin`，使 `claude plugin marketplace add <repo>` 可从仓库根（包括 GitHub 仓库 `lonsty/diffwalk`）发现并安装插件。`claude-plugin/` 插件目录 MUST 保持自身 `.claude-plugin/plugin.json` 清单可被 `claude plugin validate` 校验。

#### Scenario: 从 GitHub 仓库根添加 marketplace 并安装
- **WHEN** 用户运行 `claude plugin marketplace add lonsty/diffwalk` 后运行 `claude plugin install diffwalk@diffwalk`
- **THEN** marketplace 从仓库根 `.claude-plugin/marketplace.json` 加载，插件从仓库的 `claude-plugin/` 目录安装成功

#### Scenario: 本地仓库根安装
- **WHEN** 用户在本地 diffwalk 仓库根运行 `claude plugin marketplace add /path/to/diffwalk`
- **THEN** marketplace 成功添加，`claude plugin install diffwalk@diffwalk` 安装 `claude-plugin/` 中的插件
