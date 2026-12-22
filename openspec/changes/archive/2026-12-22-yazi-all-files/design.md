# Design

## Context

全量文件浏览做成内建文件树与预览页需要自建懒加载树、预览渲染、只读约束与大量测试。用户选择把这一能力委托给终端文件管理器 yazi：yazi 自带文件树、惰性目录加载、忽略规则与语法高亮预览，diffwalk 只需提供入口键并在退出后恢复原页面。

## Decisions

- **入口键 `v`**：加入 `keymap` 表（`ctxTree` 与 `ctxDiff` 各一条绑定），自动进入帮助页、`--help` 与 README 键位块；不占 `f`（整文件 diff 上下文）、`b`/`h`、`c`、`y`/`Y`、`n`/`N`、`I` 等已有键。两个页面的处理函数共用同一动作：`openYazi`。
- **启动方式**：`exec.LookPath("yazi")` 先检查；缺失时设置状态栏 notice `yazi not found · install yazi to browse all files` 并返回 nil 命令。存在时返回 `tea.ExecProcess(exec.Command("yazi", repo.Dir), callback)`；`ExecProcess` 会 `ReleaseTerminal`（退出 alt screen、关闭鼠标上报、恢复输入态）后运行 yazi，再 `RestoreTerminal` 重进 alt screen 并重绘。`cmd.Dir` 设为仓库根目录。
- **路径与前缀处理**：`exec.Command` 使用 LookPath 得到的可执行路径（显式传入 `exec.Command(path, repo.Dir)`），避免执行期 PATH 变化导致失败。
- **终端键盘与鼠标协议**：diffwalk 在 `main` 启动时打印 `ui.KeyboardEnable`，退出时打印 `ui.KeyboardDisable`。yazi 用 kitty 协议的 push/pop（`\x1b[>29u` / `\x1b[<1u`）管理自己的键盘标志，退出后 diffwalk 原先 push 的标志仍保留，且不重置 xterm modifyOtherKeys，因此无需重发 `KeyboardEnable`。鼠标模式由 `WithMouseAllMotion()` 的启动选项决定；`RestoreTerminal` 不会重新发送鼠标开启序列（`ReleaseTerminal` 已关闭鼠标上报），callback 返回后补发 `tea.EnableMouseAllMotion()` 以保证点击/滚轮继续可用；tmux `pipe-pane` 抓取原始输出确认返回后出现 `?1003h` 与 `?1006h`。
- **退出消息**：callback 返回 `yaziDoneMsg{err}`；`Update` 收到后若 `err != nil` 设置状态栏 notice（`yazi failed: <err>`），否则清空 notice 并保持原页面与状态。不修改任何评论/审阅/diff 字段。
- **测试**：`v` 在 PATH 缺失时走 notice 路径（可注入 PATH 或用 `exec.LookPath` 变量），`keymap` 绑定与 `KeymapUsageText`/README 由既有 keymap 测试覆盖；`ExecProcess` 的真实终端行为不在单测中启动 yazi，用一次手动 tmux/script 验证。

## Risks / Trade-offs

- `ExecProcess` 期间终端鼠标上报被 `ReleaseTerminal` 关闭，`RestoreTerminal` 不恢复，因此由 `applyYaziDone` 补发 `tea.EnableMouseAllMotion()`；键盘协议经原始输出验证无需补发。
- yazi 作为可选外部依赖：未安装时只给状态栏提示，不影响 diffwalk 其他功能。
- 不提供内建全量文件树；yazi 内的键位与配色由用户自己的 yazi 配置决定。
