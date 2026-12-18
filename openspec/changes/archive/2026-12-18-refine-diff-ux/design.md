# Design

## Context

动机见 proposal.md。现状与约束：

- **delta 渲染**：`internal/ui/diff.go` 的 `deltaArgs(width)` 固定传 `--paging=never`、`--file-style=omit`、`--hunk-header-style=raw`、`--line-numbers`、`--line-fill-method=ansi`，宽度 ≥150 时加 `--side-by-side`。未传 `--no-gitconfig`，也未传 `--dark`/`--light`。用户 `~/.gitconfig` 的 `[delta] line-numbers-left/right-format` 会覆盖命令行默认行号格式（已实测：`1 ⋮ 1 │…` 变成 `1 1 package…`），导致 `comment_meta.go` 的 `parseUnifiedMeta` 全页失配、评论不可用。
- **行号解析**：`parseDiffMeta(plain, width)` 先扫描全页判定 `sideBySide`（任一行以 `│` 开头）否则统一布局；统一布局再判定有无 `⋮` 行号（delta 输出）否则回退原始 unified diff。并排解析 `parseSideBySideMeta` 依赖中心分隔 `│` 位于 `width/2` 列，折行续行继承上一条可评论行；统一布局 `parseUnifiedMeta` 解析 `old ⋮ new │code`。
- **评论**：diff 页 `m` 打开/编辑当前行评论（`diff.go:517`），`Esc` 直接丢弃（`updateCommentEditor` → `editor.handleKey` 返回 cancelled），`openCommentEditor` 预填已有评论文本。`commentEditor` 不记录打开时的原文。
- **确认态**：`model.pendingConfirm`（`confirmNone`/`confirmDeleteComment`/`confirmIgnoreConfig`）在 `handleKey` 中优先处理，按 `confirmKey()` 二次确认、其他键取消并消费该键；`statusBarText()` 把确认提示置于页面状态与临时提示之前。编辑器打开时 `dispatchKey` 先路由到 `updateCommentEditor`，不经过 `handleKey`。
- **键位占用**：diff 页 `[`/`]`=上/下 hunk，`n`/`N`=搜索匹配，`J`/`K`=上/下文件，`/` 搜索，`m` 评论，`z` 折叠，`x` 解决，`d` 删除，`i` 未被占用（tree 页 `i` 为生成忽略配置，互不冲突）。tree 页 `m` 未占用。
- **主题**：`style.go` 的 `themes` 固定 `dark`/`light` 两套 256 色表；`OptionsFromEnv` 仅识别 `light` 与 `dark`（空串=`dark`），未知值落回 dark。`bubbletea` 的 `tea_init.go` 在包初始化时已调用 `lipgloss.HasDarkBackground()`（内部经 termenv 查询 OSC 11 背景色，非 TTY/`screen`/`tmux`/`dumb` 或超时时回退 `COLORFGBG` 或默认黑色），结果缓存于 lipgloss 默认 renderer；`lipgloss` 已是 bubbletea 的间接依赖。
- OpenSpec 严格校验：MODIFIED requirement 须与主 spec 文本一致且保留全部既有 scenario 名；需求描述 ≤500 字符。

## Goals / Non-Goals

**Goals:**
- delta 输出不受用户 `[delta]` gitconfig 影响，行号格式与布局只由 diffwalk 参数决定，主题与 diffwalk 解析出的主题一致。
- 评论快捷键改为 `i`；编辑器脏内容 `Esc` 二次确认，未修改直接关闭。
- diff 页 `}`/`{` 在文件内上下跳转到评论，折叠（含已解决默认折叠）的自动展开。
- `DIFFWALK_THEME` 支持 `auto` 并按终端背景自适应；`dark`/`light` 可显式覆盖。

**Non-Goals:**
- 不改变 delta 作为可选依赖的回退路径（无 delta 时 raw unified diff 仍可用）。
- 不把用户 delta 自定义配色透传到 diffwalk（`--no-gitconfig` 后用户 `[delta]` 配色不生效；由 `DIFFWALK_THEME` 统一主题）。
- 不引入新的第三方模块（主题检测用已有间接依赖 `lipgloss`）。
- 不实现跨文件评论导航（`J`/`K` 仍切文件）。
- 不修改评论存储格式与导出格式。

## Decisions

### 1. delta 参数隔离：`--no-gitconfig` + 显式主题

- `deltaArgs(width int, themeName string) []string`：基础参数追加 `--no-gitconfig`，并按 `themeName` 追加 `--light`（light）或 `--dark`（dark）。宽度 ≥150 时保持整页 `--side-by-side`（不采用 `--side-by-side=hunk`：混合 hunk 会让同一文件里统一行与并排行并排出现、列宽不齐，更难阅读）。
- `renderWithDelta(rawDiff, width, themeName)` 由 `loadCmd`/`rerenderCmd` 传入 `m.theme.Name`（在构造 Cmd 时捕获当前主题，与宽度一致）。
- **为什么用 `--no-gitconfig` 而不是显式传 `--line-numbers-left-format/right-format`**：实测显式 `--line-numbers-left-format='{nm:^4}⋮'` 会破坏并排布局的分栏（delta 的并排分区宽度/分隔符与默认格式联动，覆盖后 middle 栏错位），不能当隔离手段；`--no-gitconfig` 一次性隔离行号格式、`side-by-side`、`syntax-theme`、配色等所有用户覆盖。代价是用户自定义 delta 主题不再生效，改由 `--light/--dark` 选 delta 内置配色且与 diffwalk 主题一致。

### 2. 评论快捷键 `i` 与编辑器未保存二确

- `updateDiff` 把 `case "m"` 改为 `case "i"`（`m` 不再打开评论编辑器）；`pagespec.go` 的 diff Hint、`help.go`、`cmd/diffwalk/main.go` usage 与 `README.md` 同步改为 `i comment`。
- `commentEditor` 增加 `orig string`（`setText` 时保存清理后的原文）与 `confirmDiscard bool`。
  - `dirty()`：`strings.TrimSpace(e.text()) != strings.TrimSpace(e.orig)`。仅空白变化不算脏；编辑已有评论后清空文本算脏（保存会删除评论）。
- `Esc` 处理在 `updateCommentEditor` 中先于 `editor.handleKey`：
  - 不脏：直接走原有取消路径（关闭编辑器、保持评论不变、提示 `comment cancelled`）。
  - 脏且未确认：设置 `confirmDiscard=true`，编辑器保持打开，状态栏显示 `discard unsaved comment? Esc confirm · any other key keep editing`（`statusBarText` 在 `pendingConfirm` 之后、页面 Status 之前检查）。
  - 已确认再按 `Esc`：丢弃并关闭（提示 `comment cancelled`）；确认态下按其他任意键：取消确认态并消费该键（不写入文本、不触发其它动作），与 `pendingConfirm` 的「取消键被消费」惯例一致。
- `Ctrl+C` 仍保持全局退出语义（不弹确认）。
- 编辑器打开时（diff 页）`update` 对 `tea.MouseMsg` 直接忽略：否则滚轮/点击会经由 `handleMouse`→`resetTransient` 清掉 `confirmDiscard`，点击 ref chip 或快捷按钮还会在编辑器开着时切页，未保存文本跨页泄漏。
- `openCommentEditor` / `saveEditor` 清空 `confirmDiscard`；`commentEditor{}` 复位自然清除。
- 备选：复用 `pendingConfirm` 枚举——但编辑器打开时 `dispatchKey` 先把按键交给 `updateCommentEditor`，`handleKey` 的 `pendingConfirm` 分支不可达；且 `Esc` 确认需要留在编辑器输入循环内（其它键要写入编辑器而非取消），独立于 `confirmKind` 更清晰。

### 3. diff 内评论导航键 `}` / `{`

- `updateDiff` 新增 `case "}": m.jumpComment(1)`、`case "{": m.jumpComment(-1)`。与 `]`/`[`（下一个/上一个 hunk）成对：同一组括号键分别跳 hunk 与评论，`n`/`N` 留给搜索。
- `jumpComment(dir int)`：
  1. 收集当前文件在已渲染 `diffMeta` 中带评论的代码行索引（升序；评论锚点按 `commentAnchor(old,new)` 匹配 `m.comments[m.diffPath]`）。未渲染的行（如 hunk 视图外的行）不参与。
  2. 无评论：`setNotice("no comments in this file")`，不移动光标。
  3. 以 `m.diffCur`（规范化为逻辑行）为基准找严格后/前的下一个索引；到达边界回绕（与 `n`/`N` 和 `jumpMatch` 一致，`jumpMatch` 用取模回绕）。
  4. 光标移到目标代码行；若该评论折叠（`commentFolded` 为真，含已解决默认折叠），写入 `foldedComments[key]=false` 展开，再 `rebuildDiffDisplay()`、`ensureDiffCursorVisible`。
- 已解决评论同样可被跳到并展开（与 `z` 展开已解决评论一致）；不修改其 resolved 状态。
- 备选：`n`/`p`——`n` 已被搜索匹配占用；`Alt+j/k`——部分终端不可上报且与文本编辑习惯冲突；选用 `}`/`{` 无冲突且可用普通 rune 上报。

### 4. 主题自适应 `auto`

- `DIFFWALK_THEME` 取值（大小写不敏感）：`auto`（默认，空串等价）、`dark`、`light`；未知值回退 `dark`。
- `auto`：调用 `lipgloss.HasDarkBackground()`（变量 `terminalIsDark` 可注入测试）——结果为真选 `dark`，否则选 `light`。该查询已由 bubbletea 的 `tea_init.go` 在程序接管终端前完成并缓存，不增加启动延迟、不与 raw mode 竞争；非 TTY / `screen` / `tmux` / `dumb` / 超时时 termenv 依次回退 `COLORFGBG` 与默认黑色（→ `dark`）。
- `OptionsFromEnv` 改为经 `themeForValue(os.Getenv("DIFFWALK_THEME"))` 解析；`DefaultOptions()` 仍返回 dark（显式构造不查询终端）。
- 解析出的 `Theme.Name` 同时用于 diffwalk 渲染与 `deltaArgs` 的 `--dark`/`--light`。
- 局限：tmux/screen 下 termenv 不做 OSC 查询，`auto` 依赖 `COLORFGBG`（未设置则判为 dark）；用户可用 `DIFFWALK_THEME=light` 显式覆盖，写入 README。
- 备选：默认保持 `dark`、只把 `auto` 作为可选项——但暗色终端判为 dark 与现状一致，浅色终端默认即可读，默认 `auto` 风险仅限 tmux 等回退场景（与当前默认 dark 相同），故默认 `auto`。备选：自己实现 OSC 11 原始查询——与 bubbletea 抢终端、超时难控，且已有 `lipgloss.HasDarkBackground()` 现成且已被调用。

## Risks / Trade-offs

- [用户自定义 delta 配色/语法主题在 diffwalk 中失效] → 文档说明 `DIFFWALK_THEME` 控制整体主题；`--no-gitconfig` 是行号解析可靠性的必要代价。
- [编辑器确认态与原有 `pendingConfirm` 语义重复] → 编辑器内独立 `confirmDiscard` 字段，消费取消键的规则与 `pendingConfirm` 一致；状态栏优先级把确认提示放在页面状态之前。
- [tmux/screen 下 `auto` 无法查询背景] → 回退 dark（与旧默认一致），文档给出 `DIFFWALK_THEME=light` 覆盖方式。
- [`i` 替换 `m` 破坏旧键位] → 在 proposal/README/帮助/`--help` 中明确标注；tree 页 `i` 语义不变（不同页面）。

## Migration Plan

- 无数据迁移；状态文件与评论格式不变。
- `m` 改为 `i` 为可见键位变更：README「Keys」表、帮助页、`--help` 同步更新。
- 回滚：还原 `deltaArgs`/`renderWithDelta` 签名、`updateDiff` 的 `i`/`m` 分支、`jumpComment` 与 `commentEditor` 字段即可，无持久化影响。
