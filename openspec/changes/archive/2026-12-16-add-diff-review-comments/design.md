# Design

## Context

动机见 proposal.md。实现现状与约束：

- diff 页目前只有视口偏移 `diffOff` 与基于它的滚动（`internal/ui/diff.go`: `scrollDiff`、`jumpHunk`、`scrollToLine`），没有“当前行”概念；渲染行是 delta 输出的 ANSI 文本数组 `diffLines`，纯文本缓存为 `diffPlain`，hunk 起始行为 `diffHunks`。搜索与 `n/N`、`f` 切换、相邻文件切换都直接改 `diffOff`。
- delta 参数由 `deltaArgs(width)` 生成：统一布局带 `--line-numbers`（`{nm:^4}⋮{np:^4}│` 前缀），宽度 ≥150 时加 `--side-by-side`（左侧 `│{nm:^4}│`、中间分隔 `│` 在列 `floor(width/2)`、右侧 `│{np:^4}│`，代码后接填充；折行续行用 `↵` 结尾且两侧行号为空）。无法安装 delta 时 `renderWithDelta` 回退为原始 unified diff。
- 持久化在 `internal/ui/store.go`：`.git/diffwalk/state.json` 的结构 `{ "ranges": { rangeKey: { path: fingerprint } } }`，`rangeKey(mode, source, target)` 已按比较模式隔离；写入失败静默忽略。
- 键位：diff 页已占用 `j/k/↑↓/space/ctrl+d/ctrl+u/pgup/pgdown/g/G/n/N/J/K// [? 等与 `esc`、`q/h/left`、`c`、`f`、`[`/`]`；树页占用 `y` 以外的单字母（`a/i/c/s/t/r` 等）。`m` 与 `y` 在 diff 页与树页均未占用。
- 剪贴板：已有直接依赖 `github.com/charmbracelet/x/ansi` 提供 `SetSystemClipboard`（OSC 52），tmux 需要 `\x1bPtmux;\x1b…\x1b\\` 包装；bubbletea 在 alt screen 下会吞掉 `tea.Println`，不能用它输出序列。`x/ansi` 无 tmux 包装辅助函数，需按 `go-osc52` 的格式自行拼接。
- 输入循环：`model.update` 会把多 rune 的 `tea.KeyMsg`（按键重复合并/粘贴）拆分后逐字符重放；评论编辑器需要先于该拆分接管输入。
- 不引入新依赖；保持固定框架高度与每行宽度稳定；`dev_preview` 可继续离线验证。

## Goals / Non-Goals

**Goals:**
- 在 diff 页用行光标定位到具体代码行并添加/编辑/删除多行评论。
- 评论与审阅标记共存于现有状态文件并按范围+模式隔离，重启恢复。
- 一键把当前范围全部评论导出为结构化的 Markdown 到剪贴板（OSC 52，含 tmux 包装）并保存 `.git/diffwalk/comments.md` 副本。
- 行号锚点在重渲染（宽度变化/整文件切换/并排与统一）后保持正确。

**Non-Goals:**
- 不实现按状态筛选显示或排序（已解决评论仍会显示，只是导出/发送时跳过）。
- 不实现评论同步到远端、PR 平台或多人协作。
- 不实现评论的全文搜索或跳转列表。
- 不新增外部依赖（不引入 bubbles/textarea 或 clipboard 命令行工具）。
- 不改变审阅标记的语义与指纹失效规则。

## Decisions

### 1. 行号元数据：解析已渲染文本而不是重新调用 git

`diffLoadedMsg` 到达时，对渲染后的纯文本 `diffPlain` 一次性解析出与 `diffLines` 等长的 `[]diffLineMeta`：`{old, new int; commentable, continuation bool; quote string}`。不需要再次调用 git 或重新解析 raw diff。

- **统一布局**：识别带 `⋮` 与 `│` 的行号前缀（`<old> ⋮ <new> │<code>`），左侧去空白为旧行号（空为 0），右侧为新行号；`@@` hunk 头、`\ No newline at end of file`、空行与不匹配前缀的行 `commentable=false`。
- **并排布局**：识别行首 `│` 且第 5 列与列 `floor(width/2)` 为 `│` 的行，左编号为旧行号、右编号为新行号；两侧编号都为 0 且代码段以 `↵` 结尾的折行续行记为 `continuation=true` 并继承上一条可评论行的锚点（不可单独评论）；`↵` 由 delta 标记，因此纯对齐空白行不会被误认。
- **原始 unified diff 回退**（无 delta）：按 `@@ -a,b +c,d @@` 维护新旧行计数，`-`/`+`/空格行得到 `commentable=true` 与行号，`\` 行不可评论。
- `quote` 取去掉 ANSI 后的代码内容：统一布局取 `│` 之后；并排布局有新行号取右侧代码段，只有旧行号取左侧代码段，并去掉填充与末尾 `↵`。
- 行号格式由 `deltaArgs` 的默认 `--line-numbers` 输出决定，设计上不改写这些格式（实测显式覆盖格式会破坏并排布局的分栏）；解析失败的行保守地视为不可评论，不影响阅读。
- 备选：比对 raw diff 与 delta 输出逐行对齐——并排布局的顺序重排与折行使对齐复杂且脆弱，故不采用。

### 2. 评论模型与锚点

评论结构放在 `internal/ui/comment.go`：

```go
type Comment struct {
    Old   int    `json:"old,omitempty"`   // 旧行号，新增行为 0
    New   int    `json:"new,omitempty"`   // 新行号，删除行为 0
    Quote    string `json:"quote,omitempty"` // 评论时代码行原文（去除 ANSI 与行号前缀）
    Text     string `json:"text"`            // 评论正文，可多行
    Resolved bool   `json:"resolved,omitempty"` // 是否已解决（标记已解决后导出/发送跳过）
}
```

- 锚点键 `anchorKey(old, new)`：有新行号用 `"n:<new>"`，否则 `"o:<old>"`。上下文行（旧、新行号都有）锚到新行号；删除行锚到旧行号。每行最多一条评论（`map[string]Comment`，按文件路径再按锚点键组织），保存空文本即删除该键。
- 行号在相同比较范围与模式内稳定，因此重渲染、`f` 切换整文件/hunk（只要该行仍出现在渲染结果中）与并排/统一切换都能按 `anchorKey` 找回同一行；某行不在当前视图（例如整文件视图中的非 hunk 行切回 hunk 视图）时评论仍保留在存储与导出中，只是不显示。
- 上下文行的旧/新行号在同一范围内固定，不随宽度变化；用新行号作键避免同一行在并排布局左右两侧重复计账。
- 备选：按渲染行索引或渲染行偏移存储——宽度变化/整文件切换/并排切换即错位，拒绝。

### 3. 状态存储扩展

`storeFile` 增加可选字段：

```go
type storeFile struct {
    Ranges   map[string]map[string]string  `json:"ranges"`
    Comments map[string]map[string]map[string]Comment `json:"comments,omitempty"`
}
```

即 `rangeKey -> path -> anchorKey -> Comment`。`ReviewStore` 内存中同时持有 `ranges` 与 `comments`，`write()` 一次写回两者，保证保存审阅标记不丢评论、保存评论不丢标记。新增：

- `LoadComments(mode, source, target) map[string]map[string]Comment`：按当前范围键整体返回（不检查内容指纹，符合“内容变化后评论保留”）。启动 `New`/`reload()` 与 `reloadCmd` 完成时加载到 `model.comments`，`reloadMsg` 增加 `comments` 字段。
- `SaveComments(mode, source, target, comments)`：替换该范围键下的评论并写盘；范围下无评论时删除该键。
- 写入失败静默（与现有行为一致），内存状态仍更新，当前会话可导出。

### 4. diff 页行光标与显示列表

- 用 `diffCur int`（渲染代码行索引，0..len(diffLines)-1）替代“视口中心”，`diffOff` 保留为显示行偏移。`j/k`/↑↓ 移动 `diffCur` 1 行，`ctrl+d/u`/pg 移动半页，`g/G` 首尾，`[/]` 跳到 hunk 头并把 `diffCur` 设为该行，搜索定位同步 `diffCur`，打开文件重置为 0（或首行）。视口通过 `scrollCursorIntoView` 调整，保证光标行的显示行落在可见窗口内。
- 显示列表 `diffDisplay []displayRow` 在加载完成或评论变动时重建：遍历代码行，产出代码行项，若该行锚点有评论则紧接着产出评论卡片的各行（顶边框、标题、换行正文、底边框；折叠时一行摘要）。`diffDisplay` 缓存，`View` 只对可见切片做渲染。卡片与编辑器从 diff 左边缘开始、总宽等于终端宽度 `m.width`（与页面分隔线右端对齐）；折叠后的评论不产生显示行，代码行用 `CommentLine` 背景标示（光标/悬停时仍用 `SelBg`/`HoverBg`）；已解决评论默认折叠，`z` 对当前文件全部评论折叠/展开（有任一展开则全部折叠，否则全部展开），双击带评论的代码行或卡片只切换单条评论的折叠状态（`foldedComments` 覆盖默认状态）；双击无评论的代码行仍打开编辑器，编辑已有评论用 `m`。
- 行光标行用 `SelBg` 背景并补齐到 diff 渲染宽度 `diffWidth()`（`width-1`，与 delta 输出等宽，避免比 diff 多出 1 列），鼠标悬停行用 `HoverBg`；delta 自身 SGR 中的背景参数在整行高亮时被移除、在每个包含 reset 的 SGR 后重新套用背景，并丢弃 delta 的擦行到尾 `CSI K` 填充，保证高亮等宽覆盖整行且不会擦到终端边缘。其余行保持 `trimWidth` 不补齐。光标移动只重绘两行，满足渲染性能约束。
- 滚动键仍保持语义：滚轮滚动视口 3 行后把 `diffCur` 夹回可见窗口内；点击可见代码行把 `diffCur` 设为该行并清除悬停。`mouse.go` 的 diff 页分支用 `listIndexAt` 同类的屏幕行 → 显示行映射，再映射到代码行。
- 页脚尾部显示 `c<N>` 评论数（有评论时）与 `m comment  y export` 提示；`m.notice` 在 diff 页显示在提示行（非空时替换 hint），显示“该行不可评论”或导出结果。

### 5. 多行编辑器

不新增依赖，在 `comment.go` 实现精简多行编辑器状态：

```go
type commentEditor struct {
    open       bool
    path       string
    old, new   int
    quote      string
    lines      []string
    curLine, curCol int
    off        int // 垂直滚动
}
```

- 触发：diff 页 `m` 或双击代码行。光标行 `meta.commentable` 为真时打开，取该行 `anchorKey` 的已有评论预填（否则空内容一行），否则设置提示并返回。
- 键位（对齐 GitHub 评论框习惯）：可打印字符插入；`Enter` 保存；`Shift+Enter` 换行（`Ctrl+J` 也可换行；终端上报的 kitty CSI-u / xterm modifyOtherKeys 的 Shift+Enter 经 `decodeExtraKey` 解码，启动时发送键盘增强序列并在退出时还原）；`Ctrl+S` 作为回退保存；Backspace 合并/删字符；←/→/↑/↓/Home/End 移动（跨行）；`Esc` 取消；`Ctrl+C` 保持全局退出。保存时去除首尾空白，空文本删除该键评论，非空写入/替换，更新 `model.comments`、重建 `diffDisplay`、调用 `SaveComments`。取消不修改状态。
- 输入接管：`model.update` 的 `tea.KeyMsg` 分支在拆分多 rune 之前判断 `m.commentEditor.open`，把整条消息（含一次多 rune 的粘贴文本，按 `\n` 拆行）交给编辑器；不再走 `handleKey` 的拆分重放，也不触发页面快捷键。`showHelp` 打开时先关闭或忽略编辑器（`?` 在编辑器打开时作为普通字符输入）。
- 渲染：编辑器作为圆角框占据 diff 主体底部，总宽等于终端宽度，高度随文本软换行行数增长 `editorH = clamp(wrappedRows+2, 3, min(12, max(3, bodyH/2)))`（顶边框含标题 `✎ comment  <path> · new <n>`、软换行输入行、底边框），左右边框完整、内部背景填满两边框之间；键位提示只在页脚显示，不在框内重复。输入行按内容宽度（总宽 - 6：左侧 2 列留白 + 左右边框 + 左右内边距）软换行，优先在空格处断行，超长单词硬断；光标按视觉行映射，超宽时截断保留光标格。编辑器打开时上方 diff 区域只渲染 `bodyH-editorH` 行，并确保光标行仍可见；框架总高度不变。

### 6. 导出与剪贴板

- 触发：diff 页与树页 `y`。从 `model.comments`（当前范围）取全部文件与未解决评论（`Resolved == false`），按路径字典序、再按行号（有 New 用 New，否则 Old）排序；当前范围没有未解决评论时不写剪贴板、不写副本，提示 `no comments to export`。
- 已解决/删除：diff 页 `x` 切换光标所在行评论的 `Resolved`（`toggleCommentResolved` 立即保存并在页脚/卡片显示状态），`d` 删除该行评论（`deleteCommentAtCursor` 同时清理折叠状态并保存）；编辑器保存空文本也删除评论。`formatComments` 跳过 `Resolved` 评论且头部 `comments` 为实际导出的未解决数；导出/发送提示包含跳过数，发送复用同一文本。编辑已有评论时保留其 `Resolved` 状态。
- 输出格式（同一文件只输出一次路径标题，每条评论只保留行号锚点，精简 token；单个函数 `formatComments(repoName string, source, target git.Ref, mode git.CompareMode, comments map[string]map[string]Comment) string`，精确断言测试）：

```markdown
# diffwalk review comments
repo: <仓库目录名> | source: <source.Label()> | target: <target.Label()> | compare: <two-dot|three-dot> | comments: <N>

## <path>

### new:<new> old:<old>
> <Quote>

<Text>
```

每条评论一行定位信息、引用一行原始代码与正文，方便 LLM 定位并修复。
- 剪贴板：`clipboardSequence(text)` 用 `ansi.SetSystemClipboard(text)` 生成 OSC 52；当环境变量 `TMUX` 非空时按 tmux 透传包裹为 `\x1bPtmux;\x1b` + OSC 52 序列 + `\x1b\\`（与 go-osc52 的 TmuxMode 一致，需要 tmux 开启 `allow-passthrough` 或 `set-clipboard`）。序列直接写入 `model.clipOut`（默认 `os.Stdout`，测试注入 buffer）；OSC 52 是不可见控制序列，插入在帧之间不会破坏 bubbletea 渲染器。不使用 `tea.Println`（alt screen 下被丢弃），也不依赖 `xclip`/`wl-copy`。
- 副本：同文本写入 `<GitDir>/diffwalk/comments.md`（`MkdirAll` + 原子改名，同 store 写盘方式）。导出在选择 `y` 时同步完成（同步写文件很小，不阻塞输入）：成功提示 `exported N comments → <短路径>`；副本写入失败仍写剪贴板并提示 `clipboard ok, copy failed: ...`。
- 备选：调用系统剪贴板命令——SSH/容器/无桌面环境常缺失且引入平台分支；仅 OSC 52 同时覆盖本地与远程终端，符合“远程 review”场景。

### 7. 帮助、文档与预览工具

- `helpLines` 的 diff 节新增 `m`（comment on current line）、`z`（fold）、`x`（resolve）、`d`（delete）、`y`（export unresolved comments）、`Y`（send unresolved comments），编辑器键位小节包含 `enter` 保存、`shift+enter` 换行、`esc` 取消以及换行/按词编辑键；树节新增 `y`/`Y`；`--help` usage、README 键位表与“Reviewing”章节更新导出格式示例与剪贴板/multiplexer 说明。
- `dev_preview.go` 支持逐键驱动评论编辑器（普通字符、`enter`、`ctrl+s`、`esc`、`alt+enter` 已可由现有 `keyMsg` 发送；补充 `tab` 等无需新增），`DW_RAW=1` 可查看 OSC 52 输出。

## Risks / Trade-offs

- [解析 delta 行号前缀依赖 delta 的默认 `--line-numbers` 输出格式] → 固定参数并保留统一/并排两种前缀的解析与测试夹具；解析不匹配的行保守视为不可评论，不崩溃、不影响阅读。delta 缺失时回退解析原始 unified diff。
- [并排布局折行续行与对齐行无行号] → 以 `↵` 判定续行并继承上一条锚点；非续行的无编号行不可评论。
- [alt screen 下直接写 OSC 52 与渲染器输出交错] → OSC 52 零宽度、不改光标与颜色状态，写在 Update 阶段帧之间；测试断言序列内容与 tmux 包装，不依赖真实终端。
- [终端或 tmux 不支持/限制 OSC 52（如 iTerm2、tmux 默认关闭）] → 始终同时写 `.git/diffwalk/comments.md` 副本并在提示中给出路径；README 说明需要 tmux `set-clipboard on` 或 `allow-passthrough on`。
- [光标高亮补齐整行导致每键帧字节增加] → 仅光标行与悬停行补齐，其余行保持 `trimWidth`；行光标移动只改变两行。
- [编辑面板压缩可见 diff 行数] → 编辑器高度随内容软换行增长但有上限且不改变框架总高度；光标行在面板上方仍保持可见。
- [现有测试直接构造 `diffLines`/`diffOff`] → 兼容：元数据解析对无行号行返回不可评论项；旧测试中 `diffOff` 断言改为同时检查视口/光标（更新受影响断言，并新增光标测试）。
- [状态文件新增字段被旧版本读取] → 旧版只解析 `ranges` 并重写会丢失 `comments`；属于可接受的双向版本限制，README 说明状态文件由当前版本管理。

## Migration Plan

无需数据迁移：`state.json` 仅新增可选的 `comments` 段，旧数据保持不变。升级后旧审阅标记照常加载；删除评论或清空范围时该范围评论键自动移除。回滚即 revert 本变更提交，已写入的 `comments` 段会被旧版本忽略。

## Open Questions

- 无。已解决评论保留显示但导出/发送跳过、评论保留策略均按用户确认的范围确定。
