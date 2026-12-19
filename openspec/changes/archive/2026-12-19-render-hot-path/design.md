# Design

## Context

四个热点来自 profile（`BenchmarkTreeView` 2000 文件：`renderRow` 68.8% cum，其中 `ansi.StringWidth`/`uniseg` 37.7%，`widthOf` 10.9%）和代码事实：`pageSpec()` 15 处调用点（`layout.go` 3、`mouse.go` 5、`quickpick.go` 5、`model.go` 1、`pagespec.go` 自身）每次新建带闭包的 `pageSpec` 字面量；`WindowSizeMsg` 每次触发 `rerenderCmd()` 起一个 delta 子进程；`reload()`/`reloadCmd()` 两份近重复的加载管道；`reloadMsg` 落地后 `loadCmdMode` 再次执行 `comment.ComputeOutdated`（对每个有评论文件执行 `git show`）。

## Goals / Non-Goals

**Goals:**
- 页面声明值在包级预构造一次，`pageSpec()` 返回共享值，不改变声明 API 与测试。
- `vw()` 对纯 ASCII+本项目 SGR 输入走 `widthOf` 的 O(n) 单遍扫描，非 ASCII 仍用 `ansi.StringWidth`；结果必须与现有 `widthOf` 测试一致。
- 终端连续缩放防抖：只对最后一次尺寸启动一次 delta 重渲染；旧代际/过期消息丢弃。
- `reload()` 与 `reloadCmd()` 共用同一加载管道函数，逻辑只写一处。
- reload 后的 diff 刷新复用该次 reload 已计算的 outdated 快照，不重复 `ComputeOutdated`。

**Non-Goals:**
- 不改任何键位、文案、布局或持久化格式。
- 不重写 delta 调用方式或 diff 渲染缓存结构。
- 不优化 comment_editor/diff 渲染的其它热点（单独评估）。

## Decisions

### 包级预构造 pageSpec
`treePageSpec()` 等构造函数目前零参数、返回结构体字面量，闭包只捕获 `m` 参数不捕获外部状态。改为包级 `var treePage = pageSpec{...}` 等 5 个值；`underlyingPageSpec()` 按 `m.cur` 返回这些变量；`pageSpec()` 对 help 覆盖层仍调 `helpPageSpec(m)`（它需要继承底层 `Right/Chips/Badge`，但其余字段可复用包级 help 值 + 覆写继承字段）。`pageSpec` 值复制便宜（一组函数指针），`helpPageSpec` 每帧一次可接受；主要省掉 5 个普通页每次调用分配 11 个闭包。

### vw 快速路径
`vw(s)` 改为：先用 `widthOf` 扫描（它对 ASCII、SGR、PUA、CJK 宽字符有处理），但 `widthOf` 目前对非 ASCII 私有区/组合字符可能与 `ansi.StringWidth` 有差异（ui_test.go TestWidthOfMatchesANSI 覆盖了一批样本）。最小风险做法：`vw` 检测是否包含非 ASCII（`r > 0x7f` 或 ANSI 中的非 ASCII）；纯 ASCII 用 `widthOf`，否则退回 `ansi.StringWidth`。加一个 fuzz/表驱动一致性测试覆盖 ASCII+ANSI 和混合字符串。

备选：直接让 `vw = widthOf`——风险是 `widthOf` 对 emoji/组合字符的边界与 uniseg 不完全一致（虽然现有测试样本通过），保守起见保留混合回退。

### 缩放防抖
`WindowSizeMsg` 处理：更新宽高后，如果 diff 页有原始 diff，不立即 `rerenderCmd()`，而是 `m.diffGen++` 并返回一个延迟命令 `debounceRerenderCmd(gen, d)`：`tea.Tick(60ms, ...)` 生成 `rerenderTickMsg{gen}`；只有 `msg.gen == m.diffGen` 时才调用 `rerenderCmd()`。期间新的 `WindowSizeMsg` 递增 `diffGen` 使旧 tick 失效（drop）。`rerenderTickMsg` 不改变 `diffLoading` 状态直到真正开始渲染；为避免用户看到旧宽度的闪烁，`diffLoadedMsg` 的 gen 校验已存在。测试：连续发送 3 个不同 width 的 `WindowSizeMsg`，只产生一个 `rerenderCmd` 调用（通过 delta 命令/tick 消息模拟）。

备选：直接 throttle——但无法在 Update 里阻塞，tick 是最简单的 bubbletea 方式。为让测试不依赖时间，`debounceRerenderCmd` 拆成纯函数返回 `tea.Cmd`，测试用直接调用 `rerenderTickMsg` 推进。

### reload 管道去重
提取 `type reloadInput struct{...}` 与 `func performReload(in reloadInput) reloadMsg`（或返回结果结构），`reload()` 调用它并应用结果到 model，`reloadCmd()` 的闭包调用它返回 `reloadMsg`。`applyReloadResult(m *model, res reloadMsg)` 共享落地逻辑（同步路径在主 goroutine 直接应用，异步在 `case reloadMsg` 中调用）。注意：测试 `m.Reload()` 是同步入口，必须保持同步行为与错误返回。

### outdated 复用
`reloadMsg.outdated` 已经是计算好的结果。`reloadMsg` 分支里 `m.diffShowing()` 时调用 `m.loadCmdMode(m.diffPath, m.diffOpened)`，其中闭包再算 `ComputeOutdated`。增加 `loadCmdModeWithOutdated(path, opened, outdated)` 或给 `loadCmdMode` 一个 `reuseOutdated` 参数：当值为非 nil 时 `diffLoadedMsg.outdated = nil` 并在 `diffLoadedMsg` 处理时不覆盖（或直接填入该值）。`diffLoadedMsg` 处理里 `if msg.outdated != nil { m.applyOutdated(msg.outdated) }`，传 nil 就保留 `m.outdatedComments`（已经由 reload 的 `applyOutdated` 设好）。`rerenderCmd` 本来就返回 nil outdated，无需改。

## Risks / Trade-offs

- **预构造 pageSpec 与 helpPageSpec 继承**：help 页每帧构造一次；可接受。需确保 `pageSpec()` 对 `cur` 未知的 fallback 仍返回 tree。
- **vw 快速路径与 ANSI 混排**：用 `containsNonASCII` 判断后回退 `ansi.StringWidth`；测试表驱动。
- **缩放防抖延迟 60ms**：用户感知轻微延迟；只在 delta 重渲染（大文件）时有用；单次缩放仍会渲染一次。测试需避免 sleep。
- **同步 reload 与异步 reload**：保持 `New()`/`Reload()` 同步返回 error；共享函数返回结果+err。
- **outdated 复用**：如果 `loadCmdMode` 在 reload 之外被调用（openDiff、r 刷新、f 整文件切换）仍要正常计算；只在 reload 路径传入已算结果。

## Migration Plan

1. `pagespec.go` 包级声明 + `pageSpec()` 适配。
2. `style.go` `vw` 快速路径 + 一致性测试。
3. `model.go` 提取 `performReload`/`applyReloadResult` 并让 `reload`、`reloadCmd` 共用。
4. `model.go` `WindowSizeMsg` 防抖 + `diff.go` tick 消息。
5. `diff.go` `loadCmdMode` 接受可选 outdated 快照；reload 后 diff 刷新传入。
6. 新增 `render_hot_path_test.go`，全量测试 + benchmark 对比。
