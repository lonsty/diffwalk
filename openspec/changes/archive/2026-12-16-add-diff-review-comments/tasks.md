# Tasks

## 1. 行号元数据与 diff 行光标（internal/ui）

- [x] 1.1 在 `internal/ui` 新增行号元数据解析（`diffLineMeta{old, new int; commentable, continuation bool; quote string}` 与 `parseDiffMeta(plain []string, width int)`）：统一布局解析 `<old> ⋮ <new> │` 前缀、并排布局解析左右 `│<old>│…│<new>│` 栏位并按 `↵` 判定折行续行继承上一条锚点、原始 unified diff 回退按 `@@ -a,b +c,d @@` 计数、`@@`/`\ No newline`/无编号行标记不可评论；`diffLoadedMsg` 到达时一次解析并缓存到 model；验证：新增 `internal/ui/comment_meta_test.go` 覆盖统一/并排（含长行折行与仅删除/仅新增行）/原始 diff 三种输出与 hunk 头、标记行、空行的可评论性
- [x] 1.2 diff 页用 `diffCur` 当前行光标替代纯视口偏移：`j/k`/↑↓/半页（`space`/`ctrl+d`/`pgdown`/`ctrl+u`/`pgup`）/`g`/`G` 移动光标并保持可见，`[`/`]` hunk 跳转与搜索定位同步光标，打开文件/切换 `f` 重置光标，滚轮滚动后夹回可见窗口，`closeDiff`/`openDiff` 清理；`dev_preview` 验证键盘移动；验证：更新 `internal/ui/ui_test.go` 中受影响的滚动/hunk/搜索断言并新增行光标移动、搜索与 hunk 同步、半页边界测试；`go test ./internal/ui` 通过
- [x] 1.3 diff 页渲染光标行：当前行用 `SelBg` 补齐整行宽度（其余行保持 `trimWidth`），悬停行用 `HoverBg`；`mouse.go` 的 diff 页点击代码行移动 `diffCur`、点击评论摘要行选中其代码行、悬停映射到可见代码行并忽略不可见/面板区域；验证：新增模型测试断言光标行渲染含 `SelBg`、悬停行含 `HoverBg`、宽度稳定，点击与悬停坐标映射正确

## 2. 评论模型与状态持久化（internal/ui）

- [x] 2.1 新增 `internal/ui/comment.go` 的 `Comment{Old, New, Quote, Text}` 与 `anchorKey(old, new)`、按行锚点查找/写入/删除的辅助函数，以及 `model.comments map[string]map[string]Comment` 字段与打开文件/重载时按当前 range 加载；验证：新增 `internal/ui/comment_store_test.go` 覆盖锚点键（新增/删除/上下文行）、上下文行与新行锚定、空文本删除、未匹配行不创建
- [x] 2.2 扩展 `internal/ui/store.go`：`storeFile` 增加可选 `Comments map[string]map[string]map[string]Comment`，`ReviewStore` 持有并一次写回 `ranges` 与 `comments`，新增 `LoadComments(mode, source, target)` 与 `SaveComments(mode, source, target, comments)`，`reload`/`reloadCmd` 传入当前范围评论；验证：扩展 `internal/ui/store_test.go` 新增重启恢复评论、范围隔离、two-dot/three-dot 隔离、保存评论不丢审阅标记且相反亦然、内容变化后评论保留、只读目录不 panic；`go test ./internal/ui` 通过

## 3. 评论编辑器与行内展示（internal/ui）

- [x] 3.1 在 `internal/ui/comment.go` 实现 `commentEditor` 多行编辑状态与键处理：可打印字符插入、Enter 换行、Backspace 跨行合并、←/→/↑↓/Home/End 移动、`Enter` 保存、`Shift+Enter` 换行（`Ctrl+S`/`Ctrl+J` 回退）、`Esc` 取消；`model.update` 在拆分多 rune 按键前把 `tea.KeyMsg` 整体交给已打开的编辑器（多 rune 粘贴按换行拆行），`Ctrl+C` 保持退出；保存时去首尾空白，空文本删除评论，非空写入并调用 `SaveComments`；验证：新增 `internal/ui/comment_editor_test.go` 覆盖输入隔离（`q/c/y/?` 作为文本）、多行编辑、粘贴换行、保存、空保存删除、Esc 取消保持原状、`m` 在不可评论行给出提示不打开编辑器
- [x] 3.2 diff 页展示与编辑器渲染：加载或评论变化后重建显示列表 `diffDisplay`（代码行后插入一行评论摘要，正文换行折叠为 ` ↵ ` 超宽截断加 ` …`），`viewDiff` 仅渲染可见切片；编辑器打开时主体底部占固定 `editorH` 行（标题、输入行光标、保存/取消提示）且上方光标行仍可见，框架总高度不变；页脚显示评论数与 `m comment  y export` 提示；验证：新增模型测试断言评论摘要行内容与样式、删除后消失、页脚评论数、编辑器打开时框架行数恒为 `height` 与光标可见
- [x] 3.3 更新帮助页与 `--help`/README 的 diff 键位（`m` 评论、`y` 导出、编辑器键位）与树页 `y`；同步 `dev_preview.go` 说明；验证：模型测试断言 `helpLines` 包含 `m`、`z`、`y`、`shift+enter`、`enter save`、`esc`，`gofmt -l .` 与 `go vet -tags preview ./...` 通过

## 4. 一键导出与剪贴板（internal/ui、cmd）

- [x] 4.1 实现 `formatComments(repoName, source, target, mode, comments)`：按路径与行号排序，头部含仓库名、两端标签、比较模式与评论总数，每条含路径、新旧行号（缺失省略）、`Quote` 原文与完整正文；验证：新增 `internal/ui/comment_export_test.go` 对完整输出做精确断言，覆盖多文件排序、仅删除行、仅新增行、上下文行、多行正文
- [x] 4.2 实现 `clipboardSequence(text)`：默认 `ansi.SetSystemClipboard`，`TMUX` 非空时按 tmux 透传包装；导出动作在 diff 页与树页 `y` 触发，把序列写入 `model.clipOut`（默认 `os.Stdout`，测试注入 buffer）并把同文本原子写入 `.git/diffwalk/comments.md`，设置 `m.notice`（成功含条数与短路径、无评论不改写剪贴板与副本并提示、副本失败仍写剪贴板并提示原因）；验证：新增测试断言 OSC 52 序列内容与 tmux 包裹、副本文件内容与路径、空评论不变更输出/不建文件、副本写入失败提示
- [x] 4.3 更新 README（评论工作流、导出 Markdown 示例与格式说明、`m`/`y` 键位、剪贴板 OSC 52 与 tmux `set-clipboard`/`allow-passthrough` 说明、状态文件 `comments` 段）与 `--help` usage；验证：帮助页/usage/README 的键位与导出说明一致，`go test ./...` 通过

## 5. 发送到运行中的 Claude 会话（internal/claude、internal/ui）

- [x] 5.1 新增 `internal/claude` 包：发现运行中的 Claude Code 会话——读取 `$CLAUDE_CONFIG_DIR/sessions`（回退 `~/.claude/sessions`）下的 `<pid>.json`，过滤 `spare`、校验 pid 存活与 `procStart`、要求 `messagingSocketPath` 套接字存在，读取 `<pid>.<sha256(socketPath)>.key` 的 `peerToken`；返回名称、cwd、status、sessionId、socket、token，按当前仓库 cwd 优先、最近更新降序排序；登记目录缺失/不可读返回空列表；验证：新增 `internal/claude/sessions_test.go` 用临时登记目录（伪造存活/过期/备用/缺 key/缺 socket 记录与假 pid）覆盖过滤、排序、空目录与不可读目录
- [x] 5.2 实现 `claude.Send(session, text)`：连接 `unix` 套接字并按行发送 `{"type":"auth","token":...}` 与 `{"type":"user","message":{"role":"user","content":...}}` JSON，带连接/写入超时，失败返回可读错误；绝不启动或恢复 Claude 进程；验证：新增 `internal/claude/send_test.go` 启动临时 Unix 监听 socket，断言收到的两行 JSON 顺序与内容、换行转义、缺失 token、连接拒绝与超时路径
- [x] 5.3 UI 接入：新增 `pageClaude` 会话选择器页面（`internal/ui/claude_sessions.go`：列表渲染、标题/页脚、空列表说明、`↑↓/j/k/g/G`、`⏎/l/→` 或双击发送、`Esc/q` 取消、`r` 重扫、滚轮与点击/悬停、选中/悬停背景宽度稳定）；diff 页与树页 `Y` 打开选择器（无评论时提示且不打开、不连接）；确认后作为异步 `tea.Cmd` 先保存 `.git/diffwalk/comments.md` 再调用 `claude.Send`，完成返回 `claudeSentMsg` 并在当前页 `notice` 显示成功/失败原因、关闭选择器；`Esc` 从选择器返回原页面；验证：新增模型测试覆盖 `Y` 无评论提示、打开/排序/空列表、取消不发送、确认后发出命令并收到成功/失败消息、选择器键位与鼠标；`dev_preview` 可驱动
- [x] 5.4 更新帮助页、`--help`、README 的 `Y` 键位、Claude session 选择器说明与运行中会话发送协议/兼容性边界（本地跨会话消息 socket，不启动或恢复会话）；验证：帮助/usage/README 一致，`go vet -tags preview ./...` 与 `go test ./...` 通过

## 6. 集成验证

- [x] 6.1 运行全量检查：`gofmt -l .`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 与 `-tags preview` 构建全部通过；用 `dev_preview` 验证：打开 diff 移动光标、`m` 输入多行评论保存并显示、再次 `m` 编辑、清空保存删除、`f` 与终端宽度变化后评论仍锚定、tree/diff 页 `y` 导出到剪贴板序列与 `.git/diffwalk/comments.md`、切 `c` 到 three-dot 不显示 two-dot 评论、切回恢复；在不发送到真实会话的前提下验证 `Y` 选择器页面与临时假 socket 的完整发送链路；运行 `openspec validate --changes --strict` 通过；必要时补充 README 限制说明

## Workflow follow-up

- [x] 6.2 评审反馈与 UX 改进：全行高亮按 delta 渲染宽度（`diffWidth`）补齐并丢弃 `CSI K` 填充；评论卡片/折叠摘要/编辑器完整左右边框与满背景；编辑器去掉框内提示行（只在页脚显示），软换行按词断行并自动增高，补齐 Claude Code 输入键（Ctrl+A/E、Ctrl+←/→、Alt+←/→、Ctrl+W、Alt+Backspace、Alt+Delete、Ctrl+U/K、Ctrl+Y、Ctrl+D）与带修饰功能键解码；验证：`gofmt -l .`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...` 及 `dev_preview` 驱动通过
- [x] 6.3 评论已解决/删除与未解决导出：`Comment` 增加 `Resolved` 并持久化（编辑保留状态）；diff 页 `x` 切换已解决/重新打开（卡片与页脚显示已解决样式/计数），`d` 删除评论；`formatComments`/导出/树页与 diff 页 `y`/发送 `Y` 只处理未解决评论并在提示中报告跳过数；退出后清理 tty 输入队列（`flushTTYInput`，Linux `TCFLSH/TCIFLUSH`、BSD/macOS `TIOCFLUSH`），避免鼠标报告如 `35;60;48M` 泄漏到 shell；验证：新增解析/删除/持久化/导出跳过测试，更新帮助/README/OpenSpec，`go test ./...`、`go vet`、`gofmt`、`openspec validate --changes --strict` 通过
- 完成实现后按项目流程审查、sync 并归档、合并到 master。
