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
