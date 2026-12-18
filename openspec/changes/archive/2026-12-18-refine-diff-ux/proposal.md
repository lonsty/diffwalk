# Proposal

## Why

体验 `delta tui` 等成熟工具后发现几处差距：delta 调用没有隔离用户 `~/.gitconfig` 的 `[delta]` 配置（实测 `line-numbers-*-format` 会覆盖 diffwalk 传入的 `--line-numbers` 默认格式，导致整页行号解析失败、评论锚点全部失效）；评论快捷键用 `m`（delta 用 `i`）、在 diff 内没有评论间快速导航、编辑器输入内容后按 `Esc` 直接丢弃无二次确认；主题写死 dark/light 不能随终端背景自适应。

## What Changes

- **delta 渲染隔离**：调用 delta 时固定传 `--no-gitconfig` 隔离用户 gitconfig（行号格式/并排/配色等不得影响 diffwalk 的行号解析），并把当前主题映射为 `--dark`/`--light` 显式 pass 给 delta。
- **评论快捷键**：diff 页打开/编辑当前行评论的快捷键由 `m` 改为 `i`（与 delta 的 `write_comment` 一致；`m` 不再触发评论）；帮助页、`--help`、页脚提示同步更新。
- **评论编辑器退出二次确认**：在编辑器内有未保存修改时按 `Esc` 不直接丢弃，而是进入确认态（状态栏提示再次按 `Esc` 确认丢弃、其他键继续编辑）；内容未修改时 `Esc` 直接关闭；`Ctrl+C` 仍保持退出语义。
- **diff 内评论导航**：diff 页新增 `}` / `{` 在文件内跳到下一个/上一个评论所在代码行；已折叠（含已解决的）评论被跳到时自动展开（`折叠→展开`），并保持该评论可编辑/可见。
- **主题自适应**：`DIFFWALK_THEME` 增加 `auto` 值：依据终端默认背景色（OSC 11 查询）选择 dark 或 light 主题，检测不到时回退 dark；`dark`/`light` 仍可显式指定。

## Capabilities

### New Capabilities

- `adaptive-theme`: 主题选择支持 `auto` 自动检测终端背景（深/浅）、检测失败回退 dark，并可显式用 `dark`/`light` 覆盖。

### Modified Capabilities

- `diff-viewer`: delta 调用隔离用户配置（`--no-gitconfig`）并按主题传 `--dark`/`--light`；diff 内评论导航键。
- `review-comments`: 评论快捷键由 `m` 改为 `i`；编辑器未保存退出需二次确认；文件内评论导航（含折叠自动展开）。
- `terminal-ui`: 评论与导出键位、帮助页、`--help` 与页脚提示随 `i` 与评论导航键更新；确认态涵盖编辑器未保存二确。

## Impact

- 代码：`internal/ui/diff.go`（`deltaArgs` 增加 `--no-gitconfig` 与主题标志；`renderWithDelta` 传主题；评论导航；编辑器取消二确）、`internal/ui/comment.go`（编辑器 dirty 判定与确认态）、`internal/ui/style.go`（`OptionsFromEnv` 支持 `auto` 与终端背景检测）、`internal/ui/pagespec.go`、`internal/ui/help.go`、`cmd/diffwalk/main.go`、`README.md`。
- 兼容性：`m` 改为 `i`（**BREAKING**，`m` 不再打开评论编辑器）；`DIFFWALK_THEME` 新增 `auto` 作为默认值（检测失败回退 dark）；`--no-gitconfig` 后用户 `[delta]` 自定义配色/行号格式不再影响 diffwalk 的 diff 渲染。
- 测试：delta 参数含 `--no-gitconfig` 与主题标志；评论快捷键 `i` 与旧 `m` 不再触发；编辑器 dirty 二确与未修改直关；评论导航与折叠自动展开；主题 auto 判定与显式覆盖。
