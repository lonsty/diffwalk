# Design

## 检测与优先级

按环境变量与可执行文件探测，选择第一个可用后端（不尝试安装/启动）：

1. **tmux**：`command -v tmux` 且（`$TMUX` 非空 或 `tmux list-clients` 有 attached 客户端）。
   - 目标：`$TMUX` 存在时当前会话；否则选 focused（flags 末列含 `focused`）否则首个 `attached` 客户端会话。
   - 新建：`tmux split-window -h -d -l ${DIFFWALK_PANE_SIZE:-50%} [-t session] -c "$dir" -P -F '#{pane_id}' "$quoted_bin"`；成功后 `tmux set-option -p -t "$pane" @diffwalk_dir "$dir"`。
   - 去重：`tmux list-panes -a -F '#{pane_id}|#{pane_dead}|#{@diffwalk_dir}'`，找 `pane_dead=0` 且 `@diffwalk_dir == dir` 的 pane → `select-window -t` + `select-pane -t`，输出 `reused diffwalk pane <id> at <dir>`；不再 split。
   - 若 `DIFFWALK_PLUGIN_NEW=1` 跳过复用。

2. **zellij**：`$ZELLIJ` 非空或 `zellij action list-panes --json` 成功。
   - 新建：`zellij action new-pane -d right --cwd "$dir" --name diffwalk --no-focus --close-on-exit -- "$bin"`；输出新 pane id。
   - 去重：`zellij action list-panes --json` 解析（有 python3 用 python3 -c，无 python3 用 grep/sed 兜底或跳过去重并提示），同 `pane_cwd` 且 `pane_command`/`terminal_command` 含 diffwalk 且存活 → `zellij action focus-pane-id <id>` 并复用。
   - 注意：脚本只调用已被环境变量证明在当前 zellij 会话内的 CLI；`--session` 不自动猜测其他会话（避免误开）。

3. **wezterm**：`$WEZTERM_PANE` 非空且 `command -v wezterm`。
   - 新建：`wezterm cli split-pane --right --cwd "$dir" --percent ${DIFFWALK_PANE_SIZE:-50} -- <bin>`；wezterm 没有 pane 用户选项，使用 OSC 2 标题标记：给新 pane 发送 `printf '\033]2;diffwalk:%s\007' "$dir"`？新 pane 内运行 diffwalk，diffwalk 不设置标题，因此无法从外部设置 pane title（wezterm split-pane 不设 title）。
   - 替代去重：`wezterm cli --no-auto-start list --format json`（或 `list`）列出现有 pane 的 `cwd`/`title`；按 `cwd == dir` 且 `title` 含 `diffwalk` 或同 cwd 已有 pane 时 `activate-pane --pane-id <id>` 复用；否则 split。由于不能可靠区分普通 shell pane 与 diffwalk pane，优先依赖 title 前缀：用环境变量 `DIFFWALK_PANE_TITLE="diffwalk:$dir"` 传给 diffwalk 进程？diffwalk 不读它。改为在 split 命令中用 `sh -c 'printf "\033]2;%s\007" "$1"; shift; exec "$@"' _ "diffwalk:$dir" "$bin"` 先发 OSC 2 设置标题再 exec diffwalk；wezterm 跟踪 pane title 作为 `title` 字段。`wezterm cli list --format json`（v2023+ 支持）解析 title/cwd；无 json 支持时用默认 table 输出 grep。
   - 绝不使用 `wezterm cli` 自动启动 mux server：仅当 `$WEZTERM_PANE` 存在时调用；没有环境变量则视为不在 wezterm 内。

4. **kitty**：`$KITTY_LISTEN_ON` 非空且 `command -v kitten`（或 `kitty` 的 `@`）。
   - 新建：`kitten @ launch --location=vsplit --cwd "$dir" --title "diffwalk:$dir" --keep-focus -- "$bin"`；kitty 需要 `allow_remote_control`（或 password）；失败则回退到无后端指引。
   - 去重：`kitten @ ls --match ...`？kitty `ls` JSON 包含 `tabs[].windows[].title`/`cwd`；用 `kitten @ focus-window --match 'title:^diffwalk:'` 在尝试前探测，若匹配成功则复用（`focus-window` 成功即表示存在）。若无匹配则 launch 并设置 `--title diffwalk:<dir>`；同目录区分用 title 内目录匹配 `title:diffwalk:<escaped dir>$` 不可靠（regex 转义），简化为任意 `diffwalk:` 标题 pane 复用并提示；或按 cwd + title 两个条件（`cwd:^<dir>$ and title:^diffwalk`）。实现中保持 escape 安全。
   - 只有 `KITTY_LISTEN_ON` 存在且 `kitten @ ls` 成功才视为可用；否则不尝试（错误会被吞掉并打印指引）。

5. **无后端**：`info "no split-pane backend detected..."` 打印：
   - `cd '<dir>' && diffwalk`（单引号安全引用，便于复制）
   - 说明支持的终端后端（tmux/zellij/wezterm/kitty）与要求
   - `exit 0`。

## 现有行为保留

- diffwalk 未找到：打印 `go install ...` 指引，exit 0。
- 显式目录参数不存在：stderr `not a directory: ...`，exit 1。
- tmux split 失败：原行为输出 `tmux split failed; run diffwalk in <dir> instead`，exit 0。
- 命令 Markdown 取消 `"$ARGUMENTS"` 拼入 `!` shell（避免注入/引号问题）：改为脚本无参执行；可选目录通过环境变量 `DIFFWALK_PROJECT_DIR` 或命令文本中说明 `$ARGUMENTS` 由模型注入不安全？Claude Code 的命令参数展开在 `!` 前会替换 `$ARGUMENTS` 字符串到 shell 命令中，存在命令注入风险。安全方案：`commands/open.md` 不再携带 `$ARGUMENTS`；只提供 `/diffwalk:open`，使用当前会话的 `$PWD`/git 根/`$CLAUDE_PROJECT_DIR`；文档说明需要指定目录时先 `cd` 或 `CLAUDE_PROJECT_DIR`。保留脚本首个参数支持用于直接调用与测试。
- 命令文件移除 `argument-hint` 或改为 `(uses current workspace)`。

## 测试策略

- `internal/plugin/plugin_test.go`：fake `tmux`、`zellij`、`wezterm`、`kitten` 可执行脚本，分别根据参数记录到各自的 args 文件并输出伪造 JSON/ID。
  - tmux：同目录已有标记 pane → 不调用 split-window，调用 select-window/select-pane，输出 `reused`；`DIFFWALK_PLUGIN_NEW=1` 强制 split；原 attached client 回退仍通过。
  - zellij：`ZELLIJ=0`+fake zellij new-pane 参数校验；list-panes 返回匹配 cwd 的 diffwalk pane → focus-pane-id 复用。
  - wezterm：`WEZTERM_PANE=1` + fake wezterm split-pane/list/activate-pane；list 返回同 cwd diffwalk 标题 pane → activate 复用。
  - kitty：`KITTY_LISTEN_ON` + fake kitten launch/ls；无 backend 时打印 `cd '<dir>' && diffwalk`。
  - 无 diffwalk / 无效目录 / 有空格目录路径 / tmux 失败保留。
- shell 语法检查与插件校验（`bash -n`、`claude plugin validate --strict claude-plugin`）。

## 风险与取舍

- [kitty/zellij 的 JSON 解析依赖 python3] → 仅在检测到后端时尝试；无 python3 时退化到不解析或者不使用后端去重但仍可 split（zellij 用 `list-panes` 纯文本/JSON 字段，可用 grep 回退；wezterm 用 `--format json` 输出也需解析）。优先用 shell 字符串匹配避免强依赖 python3：wezterm json 用 grep -o `"cwd": *"<dir>"` 不够精确但可用；或在 Go? 插件脚本保持 POSIX-ish，使用 python3 若存在，否则用简单 grep 匹配 cwd+title 组合；模块内测试覆盖有/无 python3 不必。
- [zellij `--close-on-exit` 关闭 pane 后下次 open 新建] → 正常语义：diffwalk 退出即关闭 pane，避免残壳。
- [wezterm `--format json` 旧版本不支持] → 失败时退回 `wezterm cli list` 文本匹配或直接 split。
- [对未检测的后端自动探测会产生副作用（如 wezterm auto-start mux）] → 只对 `$TMUX`/attached client、`$ZELLIJ`/当前 session list-panes、`$WEZTERM_PANE`、`$KITTY_LISTEN_ON` 明确表明所在终端才调用，不自动启动新终端/mux。
