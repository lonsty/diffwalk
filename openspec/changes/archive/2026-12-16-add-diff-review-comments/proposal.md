# Proposal

## Why

在 diff 审阅时，用户目前只能阅读或标记文件已读，无法针对某一行写下评审意见，也无法把意见连同“服务/仓库、文件、行号、代码原文”一起交给 LLM 或协作者修复。需要让审阅者在 diff 页对具体行添加行内评论，并在最后一步一键导出为结构化的评论文本到剪贴板。

## What Changes

- **diff 页行光标与行内评论**：diff 页增加可移动的当前行光标（键盘上下移动、半页滚动、首尾跳转、hunk 跳转与搜索定位同步光标、鼠标点击/hover）。光标停在可评论的行（有旧行号或新行号的行）上，`m` 打开评论编辑器；hunk 头、`\ No newline` 标记与无行号续行不可评论。
- **多行评论编辑器**：底部弹出固定高度的编辑器面板，`Enter` 保存、`Shift+Enter` 换行（`Ctrl+S`/`Ctrl+J` 为回退）、`Esc` 取消、方向键/退格编辑，支持粘贴多行文本；双击代码行也可打开评论；保存空内容表示删除该行评论；再次按 `m` 编辑已有评论。编辑期间所有可打印字符与快捷键进入编辑器（`Ctrl+C` 仍按原语义退出）。
- **行内显示**：已评论的行下方显示 GitHub 风格评论卡片（圆角边框、行号标签、换行正文），可按 `z` 或双击折叠为一行摘要；光标行与非光标行样式区分；diff 页页脚显示当前范围评论数。
- **一键导出**：在 diff 页与文件树页按 `y`，把当前比较范围的未解决评论按文件和行号顺序导出为便于 LLM 修复的 Markdown 文本，复制到系统剪贴板（OSC 52，SSH 与 tmux 可用），并同时保存副本到 `.git/diffwalk/comments.md`；界面提示导出条数与副本路径。没有评论时不写剪贴板并给出提示。
- **发送到运行中的 Claude Code 会话**：在 diff 页与文件树页按 `Y` 打开 Claude session 选择器，列出本机**正在运行**的 Claude Code 会话（`~/.claude/sessions` 中存活的进程，排除备用会话，当前仓库优先，显示名称/目录/状态）；选中会话后把同一份导出文本保存副本并通过该会话的本地跨会话消息 socket（Unix 域套接字，逐行 JSON：auth + user message）发送过去。**不启动、不恢复（不使用 `--resume`/`--continue`/`-p`）任何 Claude 进程**；没有可用会话或发送失败时给出可见提示并保留 `.git/diffwalk/comments.md` 副本。
- **评论持久化**：评论存入仓库 `.git/diffwalk/state.json` 的 `comments` 字段，与审阅标记共存，按比较范围与比较模式隔离；每条评论记录文件路径、行号锚点（旧/新行号）、被评论行的代码原文与评论正文。文件内容之后变化时保留评论，不自动删除。
- **文档与键位**：帮助页、`--help`、README 更新 `m`、`y`、`Y` 以及编辑器内键位说明。

## Capabilities

### New Capabilities

- `review-comments`: diff 页行级评论的完整行为：行锚点与可评论行判定、评论编辑与保存/删除、行内渲染、导出 Markdown 格式与剪贴板写入及副本保存。
- `claude-session-send`: 把导出文本发送到本机已经运行中的 Claude Code 会话：运行中会话发现与过期/备用记录过滤、session 选择器、本地跨会话消息 socket 协议与错误处理、协议兼容性边界。

### Modified Capabilities

- `diff-viewer`: diff 页滚动定位改为带当前行光标并同步搜索/hunk/相邻文件切换；新增注释行内行与编辑面板在主体内的布局与高度约束。
- `terminal-ui`: diff 页/树页新增 `m`、`z`、`x`、`d`、`y`、`Y` 键位，新增 Claude session 选择器页面及键位/鼠标行为，编辑器内输入隔离，帮助页与页脚提示更新，鼠标点击与悬停作用于 diff 行，导出与发送结果提示。
- `review-state`: 状态存储同时持久化评论，与审阅标记共用范围键和存储文件；写入失败保持会话内可用且不阻塞界面。

## Impact

- 代码：`internal/ui/diff.go`（行光标、渲染行与行号元数据映射、评论行内显示、编辑面板、导出入口）、新增 `internal/ui/comment.go`（评论模型、锚点解析、编辑器状态、Markdown 导出、剪贴板序列）、新增 `internal/claude`（运行中会话发现、会话记录读取、UDS 跨会话消息发送）、`internal/ui/claude_sessions.go`（session 选择器页面与发送状态）、`internal/ui/model.go`（评论状态与加载/保存、键位路由与批量输入）、`internal/ui/mouse.go`（diff 页点击与悬停）、`internal/ui/tree.go`（树页 `y`/`Y` 导出）、`internal/ui/store.go`（`comments` 持久化）、`internal/ui/help.go`、`cmd/diffwalk/main.go`（usage）、`README.md`。
- 依赖：不新增外部依赖；剪贴板使用现有直接依赖 `github.com/charmbracelet/x/ansi` 的 OSC 52 序列；会话消息使用标准库 `net` 的 Unix 域套接字与 `crypto/sha256`。
- 兼容性：现有 diff 页 `↑/↓`、`j/k` 从“滚动视口”变为“移动行光标并保持光标可见”，滚动行为语义基本一致；`c` 仍切换比较模式；新增键位 `m`（评论）、`z`（折叠）、`x`（已解决/重新打开）、`d`（删除）、`y`（剪贴板导出）、`Y`（发送到运行中 Claude 会话）；未评论时的 diff 渲染与搜索行为不变。状态文件只新增可选 `comments` 字段，旧版本忽略即可。
- 测试：新增行号元数据解析（delta 统一/并排与原始 unified diff）、行光标移动、评论编辑/保存/删除/重启恢复、范围与模式隔离、导出格式精确断言、空评论导出、OSC 52 序列与副本文件、会话发现（存活/过期/备用过滤、当前仓库优先）、UDS 认证与消息帧、发送失败与超时测试。
