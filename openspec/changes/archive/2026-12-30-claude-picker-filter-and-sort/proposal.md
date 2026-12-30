# Proposal: Claude 会话选择器支持 / 过滤

## Why

`Y` 打开的 Claude 会话选择器列出所有运行中的会话，按“同目录优先、最近更新”排序（`internal/claude.Sessions`）。机器上同时在跑的会话常有几十个（多项目、多窗口），选择器只有 `↑↓`/`g G` 移动与 `r` 重扫，没有过滤输入，也没有按当前项目分组或区分“不可发送”的视觉；在成熟应用里（VS Code window picker、tmux choose-tree、Claude Code 自己的 `/resume` 列表）都提供输入过滤与按项目/最近活动分组。

同时会话选择器是唯一没有过滤输入的列表页（tree/repo/ref picker/help 都有 `/` 过滤），键位不一致。

## What Changes

- `claudeState` 增加 `filterMode`、`filter` 与过滤前锚点字段；`/` 进入过滤输入（`claude-filter` 键位，`ctxClaude`），键入对 `DisplayName`/`CWD`（含展示用 `~` 路径）/`SessionID` 做大小写不敏感子串过滤，`Enter` 保留过滤、`Esc` 清空过滤并恢复过滤前选中的会话；空过滤时 `Esc` 才返回上一页，与 tree/repo 过滤器一致。
- 可见会话在 `claudeState` 层过滤：`m.claudeVisibleSessions()`（无过滤返回全部）；`cursor`/`offset`/尾行计数/标题计数/鼠标命中/发送目标全部走可见列表；不可发送的会话在过滤时仍显示（带 `(not sendable)`），发送时由既有检查拒绝。
- 不改 `claude.Sessions` 的发现与排序规则；改为**标题/尾行**显示过滤状态（`Badge`: `filter` / `filter <query>`；尾行显示过滤后分子/可见总数），空结果居中显示 `no sessions match "<q>"` + `Esc clear filter · r rescan`，并恢复 `Esc` 返回上一页行为（过滤清空后再 Esc 退出）。
- 键位表 `claude-filter`（`/`，Short `filter`，Long 描述），Claude 页 `Hint` 默认提示加 `claude-filter`（过滤输入中显示 `filter-type/filter-backspace/filter-keep/filter-clear` 提示与已有过滤状态时说明）；`keymap`/README 键位表通过 `UPDATE_README=1 go test ./internal/ui -run TestReadmeKeymapUpToDate` 同步。
- `keymap` `claude-cancel` Long 更新为“back to the previous page (clears a kept filter first) without sending”；`claudeState` 在 `openClaudePicker`/`rescanClaude` 保留 filter（重新扫描不丢过滤），关闭选择器时清空 filter（`closeClaudePicker`）。
- `internal/claude/sessions.go` 补充：`Session.Sendable` 已存在；新增 `MatchQuery(s Session, q string) bool`（小写子串匹配 DisplayName/CWD/SessionID）供 ui 过滤与测试。
- 测试 `claude_picker_filter_test.go`：过滤输入与匹配（名称（含 fallback id）、CWD、SessionID、大小写）、上下移动/发送目标按可见列表、过滤后空态与 Esc 清空、尾行/标题计数、鼠标点击命中可见行、关闭后再打开过滤已清空而 rescan 保留过滤、键位表与 hint 状态。`internal/claude` 测试 `MatchQuery`。

## Assumptions

- 过滤只作用于展示与发送目标选择，不改变 `claude.Sessions` 排序与发现规则。
- 过滤输入激活时不触发 `q`/`r`/`Enter` 发送等键（沿用 `textInputKind` 统一文本输入框架，新增 `inputClaudeFilter`）。
