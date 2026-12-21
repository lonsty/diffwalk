# Proposal

## Why

用户希望在 Claude Code 会话内部直接唤出分屏的 diffwalk，并自动打开当前工作区的项目，以便在与 agent 对话的同时审阅变更和评论。

调研结论（Claude Code 2.1.x）：

- Claude Code 没有把任意 TUI 程序嵌入会话侧栏的一等方式方；Desktop 的 workspace pane / Terminal pane 只能运行自有组件或普通终端，mod 只能绘制 Claude Code 自己的 UI 组件，agent teams 的 `--tmux` 只用于队友分屏。因此“会话内分屏的 diffwalk”需要借助终端复用器（tmux/zellij/wezterm）的 split-window。
- Claude Code 支持插件（`.claude-plugin/plugin.json`），可打包 `commands/` 或 `skills/` 斜杠命令。命令的 `!` 动态 shell 会在模型处理前执行（模型不决定是否运行），`allowed-tools` 可预先放行 `Bash(bash ...)`；`${CLAUDE_PLUGIN_ROOT}` 在命令 Markdown 中展开，`CLAUDE_PROJECT_DIR` 在 hook/插件 Markdown 中可用，会话 ID 环境变量是 `CLAUDE_CODE_SESSION_ID`。
- 因此可行路径：仓库内置一个 Claude Code 插件目录，提供 `/diffwalk:open`（或 `diffwalk:open` 命名空间）命令，调用脚本通过 tmux split-window 在侧边 pane 中启动 diffwalk，工作目录自动定位到当前 git 仓库（或 fallback 到会话项目目录/当前目录，交给我司 diffwalk 自己的仓库选择器）。

## What Changes

- 新增仓库内插件目录 `claude-plugin/`：
  - `.claude-plugin/plugin.json`（name: `diffwalk`，版本、描述、作者、license、repository、keywords）。
  - `commands/open.md`：斜杠命令，`allowed-tools: Bash(bash *)`，通过 `!` 动态执行插件脚本；接受可选目录参数。
  - `scripts/open-diffwalk.sh`：定位项目目录（参数 > `git rev-parse --show-toplevel` > `CLAUDE_PROJECT_DIR` > `$PWD`），检查 `diffwalk` 可执行文件；在 tmux 中执行 `tmux split-window -h -d -c <dir> ... diffwalk`（保持 Claude pane 焦点），并支持可选 pane 宽度/位置逻辑；在非 tmux（如 zellij/wezterm 不可用或纯终端）时打印清晰指引并退出 0，不失败、不破坏命令渲染。
  - `claude-plugin/README.md`：说明插件职责、安装/试用方式（`claude --plugin-dir`、marketplace 或 `CLAUDE_CODE_PLUGIN_DIRS`）、用法与限制。
  - 可选 `.claude-plugin/marketplace.json` 用于本地 marketplace 安装。
- 在根 `README.md` 增加“Claude Code 插件”一节，记录调研结论、安装方式、`/diffwalk:open` 使用与限制（依赖 tmux；无 tmux 时给出指引）。
- 新增 `claude-code-plugin` 规格（ADDED requirements + scenarios），并新增脚本的行为测试（可用 Go 测试执行 `scripts/open-diffwalk.sh` 的纯函数/环境分支，或 shell 脚本测试）。

## Capabilities

### New Capabilities

- `claude-code-plugin`: 在 Claude Code 会话内通过插件命令在 tmux 分屏唤出 diffwalk 并自动打开当前工作区仓库。

### Modified Capabilities

（无）

## Impact

- 新增 `claude-plugin/` 目录（不改变 Go 主程序行为，`go test ./...` 不受影响）。
- 新增 `internal/plugin` 或脚本测试（优先使用 shell 脚本 + Go test 验证脚本行为），以及根 README 文档。
- 需要 `tmux` 才能实现真正会话内分屏；未安装 tmux 时命令输出提示并保持零退出。
