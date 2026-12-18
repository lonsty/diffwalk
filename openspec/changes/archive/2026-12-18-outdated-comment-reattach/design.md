# Design

## Context

现状与约束见 proposal.md 的 Why；行为契约见 `specs/review-comments/spec.md` 与 `specs/terminal-ui/spec.md`。

- 评论当前存于 `.git/diffwalk/state.json` 的 `comments` 区段，结构为 `rangeKey -> path -> anchorKey -> Comment`（`internal/ui/store.go`）；`Comment` 只有 `Old/New/Quote/Text/Resolved`，`Quote` 来自 delta 渲染后的行文本（并排布局会被截断/折行）。
- 评论查找依赖 `anchorKey(old,new)`（`new` 侧优先，否则 `old`）；展示、折叠高亮、`x`/`d`/`i`/`}`/`{` 都以行锚点直接匹配。
- diff 加载 `FileDiff()` 返回原始 unified diff，再经 delta 渲染为 `diffLines`；`parseDiffMeta` 解析渲染行得到行号与（可能截断的）`quote`。
- 比较两端：`source.Rev()` 与 `target.Rev()`，`target` 为空表示 worktree 工作区；文件列表由 `m.files` 给出。
- 用户明确：不做历史评论迁移（旧数据可丢弃）；本次不引入 SQLite；后续可能提供 diffwalk CLI 更新评论状态/回复，本次只预留稳定评论 ID 与导出标题格式。

## Goals / Non-Goals

**Goals:**

- 评论拥有仓库内稳定的评论 ID 与完整行原文；加载时按当前内容派生 active/outdated，outdated 不渲染卡片、不进入导出/发送，并能在树页/diff 页被发现。
- 提供 `m` 人工重新挂载流程与 `r` 刷新当前文件，让 outdated 评论被重新挂到当前 diff 的可评论行并恢复 active。
- 导出/发送只含 active 未解决评论，导出标题带评论 ID，为后续 CLI 留接口。

**Non-Goals:**

- 不实现自动重定位、模糊匹配或“自动判定已修复”；outdated 不自动 resolve。
- 不实现 outdated 评论专属列表面板；只用树页 `!N`、页脚计数与状态栏提示发现，用 `m` 逐条处理。
- 不实现 SQLite 存储、不实现 diffwalk CLI 命令、不实现 agent 回执解析；不做旧评论数据迁移。
- 不改变审阅标记、比较范围隔离与现有 active 评论的编辑/折叠/解决/删除语义。

## Decisions

### 1. 评论模型与存储结构

`Comment` 增加 `ID string`（`json:"id"`）字段；`Quote` 语义改为**完整代码行原文**（不含行号前缀/ANSI/diff 标记，保留原始 tab 与尾部空白），不再因终端宽度或并排折行截断。

存储改为按 ID 组织：

```go
type storeFile struct {
    Ranges        map[string]map[string]string                 `json:"ranges"`
    Comments      map[string]map[string]map[string]Comment     `json:"comments,omitempty"` // rangeKey -> path -> id -> Comment
    NextCommentID int                                          `json:"nextCommentId,omitempty"`
}
```

- 评论 ID 形如 `c1`、`c2`…，由 store 持有全局计数器 `nextCommentID` 分配，分配后不复用（删除评论不回收编号）；`SaveComments` 与 `write()` 一并持久化 `NextCommentID`。仓库级唯一，不受 range/mode 影响。
- `LoadComments` 只接受 key 与 `Comment.ID` 匹配且形如 `c<数字>` 的条目；旧格式（`n:42`/`o:40` 锚点键、无 `ID` 字段）直接忽略丢弃；若 `NextCommentID` 为 0 则按已加载的最大数字 ID + 1 推导。
- 备选：继续用 `anchorKey` 作主键并另存 ID——outdated 评论可能与同一行新评论冲突且行号变化会丢身份，拒绝；用 UUID——对导出/CLI 可读性差且测试不便，采用短递增 ID。
- 内存中 `m.comments` 保持 `map[path]map[id]Comment`；行查找改为按文件扫描匹配锚点的 active 评论（每个文件评论数很小，无需额外索引）。`foldedComments` 的键改为 `path::id`。

### 2. 完整行原文的来源

- `FileDiff` 已返回原始 unified diff。新增 `parseRawDiffLineTexts(raw string) map[string]string`（`internal/ui/comment_meta.go`），按 `@@ -a,b +c,d @@` 解析：`+` 行记 `n:<n>`，`-` 行记 `o:<n>`，上下文行两侧都记；值为去掉 diff 前缀后的完整原始行文本（保留 tab、尾部空白，去掉行结束符）。在 `applyDiffLoaded` 时构建并保存到 model（`diffLineText`），打开/关闭文件时清空。
- 创建评论与重新挂载时优先用 `diffLineText[anchorKey(old,new)]` 作为 `Quote`；无法取得（raw 为空、解析失败或并排续行等）回退到 `diffMeta.quote`（去掉尾部 `\r`）。
- 并排布局折行续行仍共享行锚点；hover/点击续行时用该锚点取完整原文，不取续行片段。

### 3. active/outdated 派生状态

状态不持久化，加载/刷新时按当前内容计算，存于 model 的派生集合 `outdatedComments map[string]map[string]bool`（`path -> id -> true`；缺省即 active，便于测试与增量刷新）。

判定规则（对评论 `c`，文件 `path`）：

1. `path` 不在当前变更文件列表 `m.files` 中 → outdated。
2. `c.New > 0`：读取目标侧文件（`target.Rev()`，空为 worktree）第 `c.New` 行，与 `c.Quote` 精确比较（统一去掉行尾 `\r`）；文件缺失、行越界或不相等 → outdated。
3. `c.New == 0 && c.Old > 0`（删除行评论）：读取源侧文件（`source.Rev()`）第 `c.Old` 行比较 `c.Quote`；不可得或不相等 → outdated。
4. 任一文件读取失败按 outdated 处理（保守：宁可不发送，等人工 `m` 重挂）。

- 新增 git 读取辅助（`internal/git`）：`FileLine(rev, path string, line int) (string, bool)` 或一次读取整文件行后缓存；在异步 reload/加载 goroutine 中按「评论涉及的文件」批量读取，避免逐条评论启动 git 进程，也不阻塞 UI。源/目标同 rev 时复用。
- 计算发生在：`reload()`、`reloadCmd()` 的异步结果（`reloadMsg` 增加 `outdated` 字段）、diff 文件加载/`r` 刷新的异步结果（`diffLoadedMsg` 增加 `outdated`）；重新挂载/保存评论后同步更新该条状态为 active。测试中直接构造 model 而不加载时，派生集合为空即全部 active。
- 恢复 active：原锚点行内容与 `Quote` 再次一致时重新加载自然清除 outdated 标记。
- 备选：在 diff 渲染结果 `diffMeta` 中匹配——行移出当前 hunk 后不在 diff 内，且被改行内容只能看到 diff 侧片段，无法可靠判定，拒绝。

### 4. 渲染、计数与提示

- `rebuildDiffDisplay` / `commentOnLine` / `jumpComment` / `toggle*` 只考虑 active 评论；outdated 评论不生成卡片、不产生折叠高亮、`x`/`d`/`i` 不作用于它。
- 计数辅助：`commentCount` 仍统计全部评论（含 outdated）；新增 `activeUnresolvedCount()`（导出/发送用）、`outdatedUnresolvedCount()`（范围级）与 `fileOutdatedCount(path)`（文件级未解决 outdated 数）。现有 `unresolvedCommentCount` 语义明确为 active 未解决，相关调用点（导出、发送、页脚、树页）逐一核对更新。
- 树页状态区：在评论计数 token 后以警告色（`theme.Modified`）追加 `!N`（未解决 outdated 数），作为评论 token 的一部分随同裁剪，不打乱既有 token 顺序与对齐。
- diff 页页脚：评论总数后，存在已解决或 outdated 时在括号中显示 `N comments (U unresolved, K outdated)`（仅其中一项存在时只显示该部分），规则与现有 `N comments (M unresolved)` 兼容扩展。
- 状态栏提示：reload/刷新前后比较派生状态，统计 active→outdated 新增条数，若 `>0` 设置临时提示 `N comment(s) outdated · m reattach`。

### 5. `m` 重新挂载模式

- model 增加 `reattachID string`（空表示未在模式）。diff 页 `m` 键：从当前文件未解决的 outdated 评论中取数字 ID 最小（最早创建）一条进入模式；无则提示 `no outdated comment in this file`。状态栏/提示行显示 `reattach c2 › move to a line and Enter · Esc cancel`（含评论摘要）。
- 模式内键路由在 `updateDiff` 最前方拦截：只放行光标移动键（`j/k/↑/↓/ctrl+d/ctrl+u/pgup/pgdown/空格/g/G/home/end` 及 `[`/`]` 可选）与 `enter`/`esc`；其他键消费并忽略，不触发 `i/x/d/y/Y/z/J/K` 等普通动作，也不打开编辑器。
- `Enter`：当前 `diffCur` 必须是可评论行；若目标行已有另一条评论（按锚点匹配同文件任意评论，含 outdated）则提示并留在模式；否则更新该评论 `Old/New` 为目标行锚点、`Quote` 为当前完整行原文，清除其 outdated 标记，保持 ID 与 `Resolved`，持久化后退出模式并提示 `reattached c2 to new 5`（行号标签规则同卡片：`new N` 或 `old N`）。
- `Esc`：退出模式，不做改动。重新挂载不自动跳到下一条，由用户再次按 `m`。
- 模式状态为纯视图/交互状态，不持久化；切换文件、关闭 diff、打开编辑器等会清零。

### 6. `r` 刷新当前文件

- diff 页新增 `r`：调用现有 `loadCmd(m.diffPath)` 重新取原始 diff/渲染当前文件并重新判定评论状态（在异步结果中带回派生状态）；关闭重挂/搜索/悬停等瞬态。不触发网络，与树页 `r` 语义区分。
- 与现有 `/`、编辑器打开时的按键隔离：`r` 只在普通 diff 模式（含搜索框非输入态？搜索查询输入态下可打印字符进入搜索，沿用现有路由）生效；编辑器或重挂模式下按上述隔离规则处理。

### 7. 导出与发送

- `formatComments` 签名接收编辑后的评论集合（仅 active 未解决）或额外传入 `commentState`；由 `exportText` 统一过滤：跳过 `Resolved` 与 outdated。排序仍按路径、行号、ID。
- 导出标题格式改为 `### [c1] new:42 old:40`（有旧行号才附 `old:`）；正文与原格式保持一致。
- 导出/发送提示补充跳过统计：`exported N comments (M resolved, K outdated skipped) → <path>`；无 active 未解决时：若存在 outdated，提示 `no active comments (K outdated)`，否则沿用 `no comments to export/send`。
- `sendToSelected` / `openClaudePicker` 复用 `exportText` 与 `activeUnresolvedCount()`；只有 outdated 时不打开选择器、不连接会话。

### 8. 帮助与文档

- `help.go` 的 diff 节新增 `m`（reattach outdated comment）、`r`（reload current file）；树页与 diff 页提示说明 `!N` 与页脚 outdated 计数；README 更新评论锚点/outdated 行为、`m`/`r` 键位与导出示例（含 `### [c1] ...`）。

## Risks / Trade-offs

- [完整行原文依赖原始 unified diff 解析] → 保留 raw；解析失败的场景回退 `diffMeta.quote`，并在并排折行/宽字符下用锚点统一取值；测试覆盖统一/并排/raw 三种输入。
- [评论文件不在当前 diff 或行被移出 diff 时仍要读整文件判断] → 仅对当前范围有评论的文件按需读取源/目标侧，在异步 reload/load goroutine 中读取并复用，避免 UI 卡顿；读失败保守标记 outdated。
- [`!N` 与页脚文案变化影响既有测试/布局] → 作为评论 token 的一部分参与既有裁剪顺序；页脚格式在无 outdated 时与现状一致或兼容扩展；更新相关断言。
- [旧 `state.json` 评论段直接丢弃] → 用户已确认未正式使用可丢弃；加载时忽略非 `cN` 键避免旧数据误挂。
- [outdated 状态派生不持久化，可能因测试/构造路径缺失] → 派生集合缺省为空视为 active；所有真实加载路径（reload、diff load、r）都带回计算结果。

## Open Questions

（无）
