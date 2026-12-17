# Design

## Context

动机见 proposal.md。现状与约束：

- `internal/ui/diff.go` 的 `scrollDiff(n)` 移动 `diffOff` 后调用 `pullCursorIntoViewport(rows)`，当 `diffCur` 对应的显示行离开窗口时把 `diffCur` 改成窗口边缘的 `codeIdx`。`TestDiffCursorHalfPageBoundsAndWheel`（`comment_store_test.go`）目前断言这一回拉行为，需要按新语义更新。
- `parseDiffMeta`（`internal/ui/comment_meta.go`）对并排布局折行续行设置 `old/new = prev.old/prev.new`、`commentable = true`、`continuation = true`。`commentOnLine(idx)` 按 `meta[idx]` 查评论，因此同一被评论代码行的每个折行续行（含首行）都命中同一锚点；`rebuildDiffDisplay` 对每个命中行都生成卡片，导致卡片重复（已用真实 delta 输出复现：一条折成 3 行的代码行产生 3 组卡片）。`diffCodePos` 把每个 `codeIdx` 映射到一个显示行，用于光标可见性。
- ref picker 在 `internal/ui/mouse.go` 的 `pagePicker` 分支处理点击：左列单击设置 `p.bcursor`、记录 `clickRow/clickCol/lastClick` 并调用 `p.loadCommits()`；右列双击提交调用 `finishPick()`。左列没有双击确认。提交列表通过 `commitsLoadedMsg` 异步加载（`picker.go` 的 `loadCommits`/`applyCommits`），缓存命中和 working tree 行同步填充。
- 反馈分散：`model.notice`、`model.reloading`、`model.listErr`、`model.ignoreErr` 在 `viewTree` 中作为主体前缀行显示（`treePrefixLines()` 参与 `treeViewport()` 前缀计数）；`viewDiff` 在 `m.notice != ""` 时用 notice 替换页脚 hint 并在 `diffLoading` 时把 `rendering…` 拼进右尾；`viewRepoPicker` 把 `scanning repositories…`、`scan failed`、`openErr` 插入主体；`viewClaudePicker` 把 `s.err` 插入主体；`picker` 的 `commitsLoading` 未渲染任何提示。`handleKey` 在每个按键时清空 `m.notice`，没有定时自动消失。`scaffold(title, right, body, hint, tail)` 组装每页标题/主体/页脚。
- 通知自动消失需要定时消息：用 `tea.Tick` 返回一个带递增代号的过期消息，`model.Program` 提供 `Send(tea.Msg)` 以便异步命令（加载完成、发送结果、定时器）把消息送回事件循环；测试用 `runCmd` 同步排空命令，可注入一个"记录待处理消息"的发送器避免定时器阻塞。

## Goals / Non-Goals

**Goals:**
- 滚轮只滚动视口，不改变当前行光标；键盘移动仍保持光标可见。
- 被评论的折行代码行只显示一组评论卡片（整个行组之后），折叠高亮覆盖行组内所有显示行，且光标/评论操作（`m`、`x`、`d`、双击折叠、编辑器定位）仍作用于该逻辑行。
- ref picker 单击分支展示提交列表，双击分支直接确认该分支默认项（最新提交，或目标端当前分支的 working tree），异步加载完成后再完成选择。
- 所有加载/操作/错误反馈统一在底部状态栏显示，临时提示约 3 秒自动消失；无反馈时状态栏显示页面键位提示；错误常驻直到被替换；主体行数恒定、鼠标行映射不因反馈出现而错位。

**Non-Goals:**
- 不改变评论存储格式、导出格式、发送协议。
- 不把页脚 hint 改成可配置；不改键盘确认语义（`enter` 在分支列仍选分支）。
- 不改 diff 布局宽度、不引入新依赖。

## Decisions

### 1. diff 滚轮不移动光标

- `scrollDiff(n)` 只执行 `m.diffOff = clamp(m.diffOff+n, 0, max(0, len(m.diffDisplay)-rows))`，删除 `pullCursorIntoViewport` 调用与函数本身。
- 光标保持在原行；它可能暂时滚出视口，但仍继续高亮（行仍在 `diffDisplay` 中），且当用户再次用键盘移动光标时 `moveDiffCursor`/`ensureDiffCursorVisible` 会把视口拉回光标所在行。`j`/`k` 移动时基于当前光标行增减再保证可见。
- 折叠/展开、保存评论等会调用 `rebuildDiffDisplay` + `ensureDiffCursorVisible` 的操作仍把光标带回可见区（这是显式定位，不是滚轮）。
- 搜索匹配与 `[`/`]` 仍通过 `scrollToLine`/`jumpHunk` 把光标带到目标行。
- 更新 `TestDiffCursorHalfPageBoundsAndWheel`：滚轮后断言 `diffOff` 变化且 `diffCur` 保持不变。

### 2. 折行代码行只渲染一组评论卡片

- `diffLineMeta` 增加 `groupEnd bool`（或复用 `continuation`）：在 `parseSideBySideMeta` 解析完成后做一次线性标注——对每个逻辑锚点行组，找该组内最后一个 `commentable` 显示行（首行 + 后续 `continuation` 行），标记 `groupEnd = true`；非折行的普通行天然是 `groupEnd = true`（首行且无后续续行）。可在同一循环后追加第二遍扫描：记录当前行组的 `old/new`，若下一行是相同 `(old,new)` 的 `continuation` 则当前行不是组尾。`groupEnd` 默认为 `commentable` 且非"后面紧跟同一锚点 continuation 行"。
- 第一遍解析时对普通行先默认 `groupEnd = m.commentable`；找到延续行时把上一行的 `groupEnd` 置 `false`。
- `commentOnLine(idx)`：用于"该行是否可以评论/当前光标所在逻辑行是否有评论"的查询保持不变——续行继承锚点便于光标停在任何显示行上都能按 `m`/`x`/`d`。新增 `commentCardAfterLine(idx) (Comment, bool)` 只在 `meta[idx].groupEnd` 时返回评论，`rebuildDiffDisplay` 用它决定是否追加卡片；或者直接在 `rebuildDiffDisplay` 判断 `!meta.continuation` 不足以排除首行（首行也是组首且需要卡片），所以以组尾标志为准。
- 卡片渲染时 `diffDisplay` 行的 `codeIdx` 指向组尾显示行（或仍指向组首 `codeIdx`？显示行索引与 `diffCodePos` 需要一致）。选择：让组内所有折行续行共享逻辑代码行 `codeIdx = 首行索引`（`parseDiffMeta` 不变，`rebuildDiffDisplay` 根据 `groupEnd` 判断：遇到延续行时，其 `codeIdx` 设为该组首行的代码索引，`diffCodePos` 对首行取组首显示位置）。这样：
  - 光标 `diffCur` 是逻辑行索引，选中高亮对该行组所有显示行生效（`d.codeIdx == diffCur`），折叠高亮同样覆盖全部行组。
  - 双击续行、`m`/`x`/`d` 都命中同一逻辑行。
  - `ensureDiffCursorVisible` 使用 `diffCodePos[diffCur]` 指向组首或组尾（选组首，使光标可见时先看到组首）。
  - 卡片只追加在 `groupEnd` 的显示行后。
- 实现细节：`rebuildDiffDisplay` 遍历 `diffLines`，读 `meta := m.diffMeta[i]`。如果 `meta.continuation` 为真，则 `codeIdx` 回溯到组首（维护 `groupStart`），`diffDisplay` 行的 `foldedComment` 由该组评论决定；只有 `meta.groupEnd` 时追加卡片。`diffCodePos[groupStart]` 在组首显示行处记录，后续续行的 `diffCodePos` 可记录组尾或忽略（光标固定在组首，`ensureDiffCursorVisible` 用 `diffCodePos[groupStart]`）。
- 选中高亮：`viewDiff` 现有 `selected := d.codeIdx == m.diffCur`，由于续行 `codeIdx` 也是组首索引，整组都会被高亮，符合预期；悬停仍按显示行索引 `hoverRow == dispIdx+1` 单独行。
- 卡片吸附：`diffDisplay` 卡片行的 `codeIdx` 用组首索引，`d.comment` 指向组评论。
- 测试：构造并排带续行的渲染行（参考 `comment_meta_test.go` 的 `TestParseDiffMetaSideBySide` 行构造），在长行上保存评论，断言 `cardRow==0` 的卡片只出现一次且位于组尾显示行之后；`z` 折叠后整组每个显示行带 `CommentLine`（光标不在组上时）；光标在续行时 `x`/`d`/`m` 作用于该逻辑行评论。

### 3. ref picker 单击分支、双击分支默认确认

- 左列点击处理（`mouse.go` 的 `pagePicker`）：保留单击设置 `p.col=0`、`p.bcursor=idx`、`p.wantCommit=""`、记录 `clickRow/clickCol/lastClick` 并 `p.loadCommits()`。检测双击：`idx == m.clickRow && m.clickCol == 0 && time.Since(...) < doubleClickMs` 时调用新的 `p.pickBranchDefault(idx)` 并 `finishPick`。
- `pickBranchDefault` 语义：双击的分支 `branch := vis[idx].ref`。默认项：
  - 若 `p.editing == targetHead && branch.Branch == p.curBranch`：选择 working tree（`git.Ref{}`）。
  - 否则选择该分支最新提交：`git.Ref{Branch: branch.Branch, Commit: "", Short: ""}`（零值 Commit 表示分支 tip，与 `enter` 在分支行一致，`Ref.Resolved` 会填 Short）。但需求写"双击分支应该默认选中最新提交（或work tree）"——单击分支后再双击同一行也应确认；若双击时提交已加载，也可选中 `commits` 中第一条 `refCommit`（带 `Branch` 与 `Commit`）。为与现有 chip 语义一致（分支 tip 不带 `@hash`），选择分支本身（`ref` 为 `git.Ref{Branch}`，即 tip 语义）而不是固定到 hash。等等：现有键盘 `enter` 在分支列选择的就是分支本身（tip），而双击提交选 `Branch+Commit`。用户说"双击分支应该默认选中最新提交（或 work tree）"，即等同于在该分支上选中最新提交，行为等价于 `enter` 于分支行（tip 语义）。目标端编辑当前分支时，右列首行是 working tree；双击该分支应选中 working tree 行（与右列首行默认一致）。
  - 异步提交加载中的处理：双击时若 `p.commits` 为空/加载中（缓存未命中），分支的 `curBranch` 判断不需要等提交加载（可同步知道）。对于非当前分支，选择分支 tip 也不需要等提交列表，直接设置 `m.source`/`m.target` 并 `finishPick()`。但为保证与"最新提交"语义在异步返回一致，直接选择分支 tip（`Commit=""`）即可，不需要等待。若当前分支/目标端则 `target = git.Ref{}` 直接完成。这样不存在 pending-pick 复杂度。
  - 注意：双击会先触发第一次单击的 `loadCommits`（异步），第二次点击检测到 double 后直接 `finishPick` 忽略该命令；`finishPick` 返回 `m, nil`，不再执行提交加载命令，避免加载结果落入已离开的 picker 状态。`loadCommits` 在第一次点击时可能设置 `p.commitsLoading = true` 且返回 cmd；双击处理分支需丢弃该 cmd（返回 `m, m.finishPick()` 的 cmd 为 nil）。`applyCommits` 在 `pagePicker` 外到达时会走 `m.update` 的 `commitsLoadedMsg` 分支，只在 `m.cur == pagePicker` 时应用（已有此判断），安全。
- 提交列双击提交保持不变。分支列双击不再只做加载。
- 帮助/README 更新 ref picker 鼠标说明：click branch 展示提交、double-click branch 选最新提交/working tree。
- 测试：模型测试模拟分支列单击（不 finish、`p.col==0`、提交加载）与双击（`finishPick`、`m.source`/`m.target` 为目标分支 tip 或 working tree、picker 关闭）；目标端当前分支双击选 working tree；双击非当前分支选分支 tip；双击后不执行未完成的提交加载命令（可选：确认 cur/page 状态）。

### 4. 统一底部状态栏（页脚）与自动消失

- 反馈模型：集中一个状态栏状态，例如 `statusBar struct { notice string; page? }` 还是直接复用 `m.notice` + 新的 `noticeGen`/`noticeKind`。加载/错误是持续状态（由现有 `m.reloading`、`m.diffLoading`、`m.rps.loading`、`m.claudePage.sending`、`m.listErr`、`m.ignoreErr`、`m.rps.err`、`m.rps.openErr`、`m.claudePage.err` 决定），临时操作提示用 `m.notice` + 代号 + 3 秒过期。
- 统一优先级（高到低）：
  1. 错误：`m.listErr`（git failed）、`m.ignoreErr`（ignore config）、`m.rps.err`（scan failed）、`m.rps.openErr`、`m.claudePage.err`——常驻，直到被清除（成功操作或新错误替换对应状态字段）。
  2. 加载状态：`m.reloading` → "reloading…"、`m.diffLoading` → "rendering…"、`m.rps.loading` → "scanning repositories…"、`m.claudePage.sending` → "sending…"。加载状态持续到异步结束。
  3. 临时操作提示 `m.notice`：3 秒自动消失。
  4. 页面默认 key hint + 右侧 tail（diff 页的评论数/搜索/位置在 tail 保留；tail 在状态栏显示反馈时可保留或让位？保持布局：左 hint 被反馈替换，右侧 tail 保留，参考现有 diff 的 `hint=notice` 但 tail 仍显示）。
- 渲染位置：`scaffold` 的页脚行（最后一行）左侧显示状态栏文本：若当前页有上述错误/加载/notice 则显示反馈（错误用 `Deleted`/红色，加载用 `Dim`，notice 用 `Accent` 或现有颜色），否则显示 `hint`。右侧 `tail` 保持不变。`treeView`、`viewRepoPicker`、`viewClaudePicker`、`viewDiff` 不再把 `reloading`/`listErr`/`ignoreErr`/`notice`/`scanning`/`scan failed`/`openErr`/`sending`/`rendering…` 插入主体或 tail：
  - `treePrefixLines()` 回到只计项目根（+ 可能空树中心块说明不占前缀），`viewTree` 去掉前缀提示行；`treeViewport` 仍以根行为 prefix=1。
  - `repoPrefixLines()` 回到 1（扫描根行），去掉 loading/err/openErr 主体行；空仓库说明保留。
  - `viewRepoPicker` 去掉 loading/err/openErr 行；`stats` 的 `sending…` 也由状态栏承载（title 可保留 sessions 数）。
  - `viewClaudePicker` 去掉 `s.err` 主体行（错误走状态栏）。
  - `viewDiff` 去掉 tail 前缀 `rendering…` 与 `m.notice` 替换 hint（改由 scaffold 层统一处理，或 `viewDiff` 传状态栏文本）。
  - `picker` 页的 `commitsLoading` 也显示 "loading commits…" 于状态栏（新增读取点）。
- 状态栏决策集中到一个方法，例如 `m.statusText(fallbackHint string) (text string, color string)` 或在 `scaffold` 内部根据 `m.cur` 选择页面状态并接收默认 hint 参数。因为 `scaffold` 已接收 `hint, tail`，可以在 `layout.go` 新增 `func (m model) statusLine() (text string, style int)`，`scaffold` 在 `hint` 前优先替换为状态反馈（若存在）。为让加载/错误显示在对应页面，`statusLine` 按 `m.cur` 返回该页相关状态（tree: listErr/ignoreErr/reloading/notice；repo: rps.err/rps.openErr/rps.loading/notice；claude: claudePage.err/sending/notice；picker: loading commits/commitsLoading；diff: listErr? diff 无 listErr；diffLoading；notice；help: 无）。
- `m.notice` 自动消失：新增 `noticeGen int`（或 `noticeSeq`）与 `expireNoticeCmd(gen)`，设置 notice 时 `m.noticeGen++` 并返回 `tea.Tick(3*time.Second, func(time.Time) tea.Msg { return noticeExpiredMsg{gen: gen} })`。因为大量现有代码路径直接赋值 `m.notice = ...`（且不返回 cmd），引入统一 setter 工作量较大：更简单做法是在 `Update` 包装层检测：每次 `update()` 返回后若 `mm.notice != m.notice`（新提示出现）则由 `Update` 生成新的 tick 命令并批量合并（`tea.Batch`）— 或者显式封装 `setNotice`。
  - 约束：不要在 `Update` 里为每个页面更改都附加 tick 命令影响测试 `runCmd`（`runCmd` 会执行 cmd() 并阻塞 3 秒）。测试里使用 `tea.Tick` 的 cmd 会真的等待 3 秒。需要可注入的时钟/定时命令：model 增加 `statusTTL time.Duration` 默认 3s 与 `tick func(time.Duration, func(time.Time) tea.Msg) tea.Cmd` 测试可替换；或发送器记录而不执行。更干净：让 `noticeExpireCmd(gen)` 返回一个 `tea.Cmd`，测试中把 `m.scheduleNotice` 替换为记录函数（返回 nil）。或用一个独立 goroutine 发送 `tea.Program.Send`：不依赖 tea.Tick；model 持有 `send func(tea.Msg)`（main 中由 `tea.Program.Send` 注入；测试注入 nil 则用 `runCmd` 捕获消息）。用 `time.AfterFunc` 在设置 notice 时安排发送 `noticeExpiredMsg{gen}` 给 program；测试可通过注入 `noticeAfter func(d time.Duration, f func())` 直接同步触发或记录。
  - 选择最简单且可测的方案：`model` 增加 `statusExpire func(gen int, d time.Duration)` 或 `clock`；实际实现：`setNotice(text)` 递增 `noticeGen`，若 `text != ""` 且 `m.noticeSend != nil` 启动 `time.AfterFunc(statusTTL, func(){ m.noticeSend(noticeExpiredMsg{gen}) })`；`main.go` 在 `tea.NewProgram` 后把 program.Send 赋给初始模型？但初始模型是值类型，`tea.NewProgram(m, ...)` 返回后可拿到 `*tea.Program`，无法回写已复制到 program 内的 model。解决：model 持有指针字段 `send *sendFn`（或用 `m.exit`）。`New`/`NewRepoPicker` 创建时保留一个 `*dispatch` 共享结构，`Update` 的 value receiver 拷贝指针，`main` 在 `p := tea.NewProgram(...)` 后设置 `opts.dispatch.send = p.Send`（`p` 已创建但 `Run` 尚未开始；`Run` 使用我们传入的 model 副本，而 dispatch 是指针共享，所以能生效）。或者更简单：不用外部定时器，用 `tea.Tick` 但测试里提供 `m.tick = func(d, f) tea.Cmd { return nil }`，`Update` 在 notice 变化时返回 batch(cmd, tickCmd)；`runCmd` 只会执行返回的 tick cmd（若测试未禁用则阻塞 3 秒）。因此需设置测试默认定时器为 nil/不等待。可通过 `Options` 或 model 字段：`New` 默认 `tick = tea.Tick`；测试 helper（`newModelRepo`）里设置 `m.tick = func(time.Duration, func(time.Time) tea.Msg) tea.Cmd { return nil }`，但很多测试直接 `model{}` 或 `testModel`。更保险：在 `Update` 中仅在 `m.notice != ""` 改变时生成 tick，而 `runCmd` 只处理第一个消息并会执行 tick → 阻塞。所以必须让默认测试路径不执行真实 Tick。可选：使用 `tea.Batch` 不适用于同步 `runCmd`（runCmd 直接调用 cmd()，BatchMsg 只是返回切片不执行）。
  - 结论：使用 `time.AfterFunc` 方案。`model` 增加 `notify func(tea.Msg)`（可选，nil 时不自动过期，不影响现有测试）。`main` 中在创建 program 前用 `opts.OnReady` 或直接改用指针/闭包：`p := tea.NewProgram(m, ...)` 之后执行 `ui.SetNotifier(&m, p.Send)` 不行，因为 m 副本已被传入 program 之前创建？`tea.NewProgram` 接收 `m` 值（`model` 值实现了 Model 接口），program 持有该值；之后 `Run()` 时 `initialModel` 就是那个值。若 `NoticeSend` 是指针字段（`*func(tea.Msg)`），则 `m` 的拷贝共享指针，main 在 `tea.NewProgram(m,...)` 前后设置指针目标均可。`New`/`NewRepoPicker` 初始化 `notify: &notifyBox{}`。由 `ui.SetNotifier(m, p.Send)` 设置 `*notifyBox = p.Send` 再 `p.Run()`。测试中 `notifyBox` 为空（nil），`setNotice` 不发定时器，测试手动注入 `noticeExpiredMsg{gen}` 验证状态栏优先级与过期清理。另外可用 `tea.Tick` 的测试替代：新增直接测试 `noticeExpiredMsg` 处理逻辑即可覆盖过期。
  - `setNotice` 作为方法：由于大量现有赋值 `m.notice = "..."`，可以在 `Update` 外层检测 notice 变化并更新时间戳与定时器（不含 cmd）：在 `Update(msg)` 调用 `m.update` 得到 `nm` 后，比较 `oldNotice` 与 `newNotice`；若不同且非空则 `gen++`，启动 afterFunc（如果 `notify` 已设置）。这避免改 30 多处赋值。但某些地方需要设置消息后返回（比如 `handleKey` 一开始清空 `m.notice=""`）——每次按键清空 notice 会取消旧计时（通过 gen 递增或直接清空）。`handleKey` 现有逻辑 `m.notice = ""`（按键即清空）与"提示显示 3 秒后自动消失，无需按键"并不冲突：用户按键时新操作自然替换或清除提示；保留"按键清空"行为？需求说操作反馈显示 x 秒后消失；用户按其他键时旧提示消失是常见 TUI 行为（现有测试 `ignore_ui_test` 断言 next key clears notice）。保留按键清空，同时增加 3 秒自动消失。在 `Update` 检测 notice 变化触发定时：`noticeExpiredMsg{gen}` 到达时若 `gen == m.noticeGen` 则 `m.notice = ""`。`handleKey` 清空 notice 也会递增 gen 防止旧 timer 清掉新提示：通过 `Update` 检测到 `newNotice != oldNotice` 时 `m.noticeGen++`（无论清空还是设置）；仅当 `newNotice != ""` 且 `notify != nil` 时启动定时器发送带新 gen 的过期消息。
  - 注意 diff 的 `notice` 显示条件 `m.cur == pageDiff` 去掉，统一由 `m.notice` 全局显示于当前页脚（保留按键清空）。
- `scaffold` 的 `hint` 参数含义改为默认键位提示；新增 `m.statusBar(defaultHint)` 返回 `(text, color)`：若当前页有持续状态/错误/notice，返回反馈文本；否则返回 `defaultHint`（`Dim`）。`scaffold` 内部调用它（或在各 view 调用 `m.scaffoldWithStatus(...)`）。由于 `scaffold` 已接收 `hint`，可让 `scaffold` 直接把 `hint` 作为回退并查询 `m.currentStatus(pageHint)`。为保持 test `m.scaffold(" title", "", body, "hint", "")`（`ui_test.go:138`）可用 `m.cur` 为默认 pageTree 时若无状态返回 `hint` 即可。因此 `scaffold` 内部：`text, style := m.statusFor(hint)`；若反馈存在用对应样式，否则 `fg(Dim, " "+hint)`。
- 保留右侧 tail：`tree` 的位置统计、`diff` 的评论数/搜索/位置仍显示 tail。加载状态在左侧状态栏；`viewDiff` 的 tail 不再拼 `rendering…`。`viewClaudePicker` 的 `stats` 保留会话数（sending… 改由状态栏）。`viewTree` 可能把文件统计放 title（已有）。
- 空树/空仓库说明块：`viewTree` 空列表时的 `centerBlock(m.emptyTreeLines(), w, bodyH-1)` 需要按去掉前缀后的高度 `bodyH - 1`（root 行占 1）修正；`viewRepoPicker` 空仓库说明保持。
- 页面鼠标前缀：`treePrefixLines` 回到 1，`repoPrefixLines` 回到 1；`viewport_test` 应仍通过。
- 测试更新：`TestReloadErrorIsShown` 仍断言 `viewTree()` 含 `git failed`（现在在页脚）可通过；`TestModelIgnoreConfigUnreadableShowsError` 断言 `ignore config` 在 `m.View()` 中可见（页脚）——保留。`TestGenerateIgnoreConfigOnDemand` 仍断言 `m.notice` 与 `View()` 含文本，去掉"next key clears"?现有断言保留（按键清空仍生效）。`ignore_ui_test` 中初始视图不含 notice 前缀行不做断言；但 `treePrefixLines` 相关无直接测试。新增测试：`TestStatusBarShowsLoadingAndErrors`（reloading / diffLoading / listErr / ignoreErr / scan failed / sending 在底部状态栏而不是主体前缀行，主体第一行仍是根/数据行，`treePrefixLines()==1`、`repoPrefixLines()==1`）、`TestNoticeAutoExpires`（设置 notice 后注入过期消息清除，错代号不清除，新 notice 重置代数）。
- 文档：`help.go` 的 mouse 段更新 ref picker 双击分支、diff 滚轮不改变光标；`README.md` 键位/鼠标/ref picker 说明与状态栏说明；`cmd/diffwalk/main.go` usage 不需大改（鼠标行为在 README/help）。

### 5. 折行组逻辑行光标

- 选中高亮已通过 `sameCommentLine` 覆盖整组（编号首行 + 续行），代价极低；遗留的不一致在键盘 `j`/`k`/半页与点击：`diffCur` 会停在续行上，看起来光标没移动。增加 `logicalLine`/`logicalLineByDelta`（`comment_meta.go`），`moveDiffCursor` 每次按逻辑行步进并跳过续行，点击、`G`、hunk/搜索定位和加载后都调用 `logicalLine` 规范化到组首。
- 不新增单独的视觉光标指示器（如行首符号）：整组高亮已经表达了"当前选中这条逻辑行"，单独标记会增加宽度与渲染复杂度，性价比低。

### 6. 所有页面滚轮只滚动视口

- `viewport` 新增 `clamp(offset,total)`（纯偏移夹取，不跟随光标）与 `scroll(offset,total,delta)`（`clamp(offset+delta)`）。所有列表页的渲染与鼠标命中测试改用 `clamp`/`treeTop()`/`diffTop()`；键盘移动仍走 `top(offset,cursor,total)` 保持光标可见。
- `Update` 包装层：滚轮消息只调用 `clampViewports()` 夹取各页偏移，不调用 `sync*Viewport()`；其余消息沿用原同步逻辑，因此键盘/点击移动光标时会把视口拉回光标。
- 各页滚轮处理：树滚动 `m.offset`，仓库选择器滚动 `rps.offset`，Claude 选择器滚动 `claudePage.offset`，帮助页滚动 `helpOff`，diff 滚动 `diffOff`，ref 选择器按指针列滚动 `boffset`/`coffset`；均不改变光标、焦点或触发提交加载。删除 `wheelBranch`。

## Risks / Trade-offs

- [diff 滚轮后光标可能不可见，用户继续按 `j` 时视口跳回光标] → 这是预期：滚轮是浏览模式，键盘移动才会带光标；如需定位可点击行或按 `g`/`G`/`[`/`]`。若后续觉得不便，可在首次键盘移动时令光标从当前视口顶部继续，但当前按规格保持"光标不因滚轮改变"。
- [折行组 `codeIdx` 复用组首索引可能影响 `diffCodePos` 唯一性] → `diffCodePos` 长度仍为 `len(diffLines)`，续行索引指向组首位置或组尾位置均可；需保证 `ensureDiffCursorVisible`（用 `diffCodePos[diffCur]`，`diffCur` 为逻辑行索引=首行索引）落在组首；测试覆盖。`diffCur` 由点击续行设置为 `d.codeIdx`=组首索引，所以始终是组首。
- [picker 双击分支时提交列表异步加载] → 直接选择分支 tip（`Commit=""`）无需等加载；若未来要求固定 hash 则需 pending 机制，当前不采用。`finishPick` 丢弃第一次单击产生的 cmd 即可（返回 nil，不执行加载）；`applyCommits` 只在 `pagePicker` 页面生效。
- [状态栏自动消失定时器依赖 program.Send] → `dispatch` 指针在 program 创建后绑定 `p.Send`；测试中未绑定则仅支持手动过期消息，避免 3 秒阻塞。若绑定发生在 `Run` 前、`p.Send` 在运行前调用会阻塞到运行（在定时回调 3 秒后发生，program 已运行）。使用 `time.AfterFunc` 的 goroutine 调用 `p.Send` 安全。
- [按键清空 notice 与自动消失并存] → 现有测试断言按键清空保留；自动过期仅影响无操作时。`noticeGen` 保证旧定时器不会误清较新的提示。
- [状态栏显示错误常驻可能让用户误以为页面坏了] → 错误在成功操作后被清除（如 reload 成功清 listErr；`rescanRepo` 清 err/openErr；`openPicker` 清 claudePage.err）；与现有字段清除逻辑一致。
