# Design

## Context

当前实现要点（见 proposal.md 的动机）：

- 文件树根行 `internal/ui/tree.go` 的 `viewTree` 只渲染 `项目名/`；仓库状态摘要 `git.StatusSummary`（`internal/git/repos.go`）与渲染 `repoBranchLabel`/`repoStatusSegments`（`internal/ui/repo_picker.go`）已存在但只用于仓库选择页；`m.head`（`git.HeadInfo`）随 `refreshQuickPicks` 更新，未渲染到根行。
- 快捷栏 `internal/ui/quickpick.go`：`computeQuickPicks` 生成 `¹` 基线、`² HEAD~1→wt`、`³ last n` 三项；`²`/`³` 在干净工作区解析出相同 diff（`²` 的 target 为 working tree，`³` 的 target 为 `HEAD` 固定哈希）。编辑态 `quickBarSegments` 在值后追加 `▏`；`handleQuickMouse` 对可编辑按钮单击只进编辑态。
- ref chip `internal/ui/layout.go` 的 `refChipParts`：`Commit != ""` 一律显示 `branch@short`（`Behind>0` 加 `~N`），tip 也显示 `@hash`；picker 确认提交行（`picker.go`）与 `computeQuickPicks` 的 `headRef` 都把最新提交固定成 hash。
- `git.Repository.Cmd` 设置 `GIT_TERMINAL_PROMPT=0`，但没有任何 fetch 或 context 超时；`internal/ui/model.go` 的 `reload()`/`reloadCmd()` 加载变更列表但不读取仓库状态摘要。
- 键位：tree 页 `updateTree` 已有 `r` 重载；`R` 未绑定。

## Goals / Non-Goals

**Goals:**
- 文件树根行显示当前分支/分离 HEAD + 完整状态摘要（与仓库选择页同语义），异步/随重载读取。
- `R` 键在树页触发异步非交互 `git fetch --all`（带超时），完成后刷新状态/HEAD/快捷项并按需重载。
- 快捷栏精简为 `¹` 基线、`²` last n；编辑态选中当前值、首键覆盖、退格清空显示默认占位；双击 `²` 直接应用当前值。
- ref chip：tip 只显示分支名（除非 target 为当前分支 tip 且工作区脏时显示 `branch@short`）；picker 与快捷项确认 tip 时规范化为分支引用；历史提交仍 `branch@short ~N`。

**Non-Goals:**
- 不做启动时自动 fetch；不 fetch 仓库选择页的多个仓库。
- 不新增 `HEAD→working tree` 快捷项（`²` 保持 `HEAD~n..HEAD` 语义）。
- 不改动 tree 文件行状态区、diff 页、评论、导出与 Claude 会话逻辑。
- 不改变 working tree 行在 picker 中的固定位置（仍在目标列顶部、永远最“新”）。

## Decisions

### D1：根行状态摘要复用 `StatusSummary` 并随 reload 异步读取

- `model` 增加缓存字段 `status git.RepoStatus`（以及 `statusOK`/零值表示未读到）。
- 读取时机：`reload()`（同步，仅 `New()`/`Reload()` 用）与 `reloadCmd()`（异步 goroutine 内）各自在完成 `ListChanged` 后调用 `repo.StatusSummary(repo.Dir)`（一次 `git status --porcelain=v2 --branch -z`），结果放入 `reloadMsg.status`，应用结果时写入 `m.status`。渲染路径只读缓存，MUST NOT 运行 git。`StatusSummary` 失败时 `Err=true`，根行不显示状态计数、页面照常显示。
- 渲染：`viewTree` 根行改为 `lineBuilder`：
  - `" " + bold(fg(Body, projectName)) + fg(Dim, "/")`
  - 有状态时追加 `"  " + repoBranchLabel(status) + (若 repoStatusSegments 非空) "  " + segs`。
  - 复用 `repoBranchLabel`/`repoStatusSegments` 保持与仓库选择页一致（分离 HEAD `@short`、`(no commits)`、`+ ! ? ⇡ ⇣`；干净同步时无后缀）；`?N` 沿用其现有样式，不新增主题色。
  - 用 `clip`/`trimWidth` 裁剪到行宽：仓库名不够时按行宽裁剪状态（状态整体或尾部裁剪由行宽决定），保证行宽不超 `width` 且不换行。
- 备选：单独起一个 `statusCmd`——会与 reload 并发且需要另一套 gen/过期逻辑，状态与文件列表天然同属一次刷新，放进 reload 更简单。

### D2：`R` 异步 fetch（带超时、非交互）

- `internal/git/git.go` 新增 `func (r *Repository) FetchAll(timeout time.Duration) error`：用 `exec.CommandContext(ctx, "git", "--no-pager", "fetch", "--all")`，`cmd.Dir = r.Dir`，环境与 `Cmd` 一致（`GIT_TERMINAL_PROMPT=0`、`GIT_PAGER=cat`、`core.quotepath=false`），另设 `GIT_SSH_COMMAND` 仅在未设置时追加 `-o BatchMode=yes` 以阻止 SSH 交互；超时由 `context.WithTimeout` 控制（默认 10s），超时返回 `fetch timed out`；调用 `OnCommand` 以便测试计数。失败返回 stderr 摘要（沿用 `Out` 的 `fatal: ` 去前缀风格），成功只更新远端跟踪引用、不改工作区与本地分支。
- UI：
  - tree 页 `updateTree` 增加 `case "R":`：若 `m.fetching` 则忽略；否则 `m.fetching=true`、`m.fetchErr=""`，返回 `m, m.fetchCmd()`。`fetchCmd` 在 goroutine 调用 `repo.FetchAll(10s)`，返回 `fetchMsg{gen, err}`（用 `fetchGen` 丢弃过期结果）。
  - `treePageSpec().Status`：`fetching` 时返回 `"fetching…"`（Dim）；`fetchErr != ""` 时返回 `"fetch failed: "+err`（Deleted），错误在下次 `R`/`r` 或 reload 成功时清空；`updateTree` 的 `r`（重载）也清 `fetchErr`。
  - `fetchMsg` 成功处理：清 `fetchErr`、刷新 `m.head` 与 `refreshQuickPicks()`、刷新 `m.status = repo.StatusSummary(repo.Dir)`；比较 fetch 前后 source/target 通过 `canonicalRev` 解析出的提交：若 source/target 是分支引用且解析结果变化（例如 `origin/master` 前进），返回 `m.reloadCmd()` 重载；否则只需更新状态与快捷项（并刷新状态栏）。
  - 非树页不响应 `R`：`R` 只在 `updateTree`（树页 `Keys` 调用）绑定；diff/picker/help/repo/claude 页没有绑定保持原行为（help 是 overlay，不触发）。
- 备选：`git fetch --all --prune`——会删除远端已删分支的跟踪引用，超出“追齐状态”所需；仅用 `--all`。
- 备注：`⇡/⇣` 相对 upstream（`@{u}`），与默认 source（`AutoBase`）可能不是同一分支，这与仓库选择页语义一致，不在本 change 修正。

### D3：快捷栏两个按钮与 `last n` 编辑态/双击

- 常量改为 `quickBaseline = 1`、`quickLastN = 2`（删除 `quickHead1WT`）。`computeQuickPicks` 移除 `HEAD~1→wt` 条目，保留基线只用于去重；`last n` 的 target 改为**规范化分支引用**：当前分支非空时 `git.Ref{Branch: cur}.Resolved(repo)`（不含 Commit），detached 时退回 `git.Ref{Commit: head.Hash, Short: head.Short}.Resolved(repo)`。快捷项可用性、去重、激活态逻辑不变（激活比较按 `canonicalRev`）。
- 编辑态状态模型：`model.quickN` 保存当前输入，新增 `quickNSelected bool`。`enterHeaderMode(key)` 时把 `quickN = strconv.Itoa(m.lastN)`、`quickNSelected = true`（初值来自当前按钮的值，不一定是 1）。`handleQuickNKey`：
  - 数字键：`quickNSelected` 为真时先置 `quickN = digit` 并清 selected；否则在长度 <3 时追加。
  - Backspace：先清 `quickNSelected`；`quickN` 非空时删除末位，变空后保留空串（渲染显示默认占位）。
  - Enter：`quickN` 为空时用 `a.Default`（1）校验/应用；保持现有 `runLastN`。
  - 其他键：`leaveHeaderMode()` 并透传。
- 渲染：把 `quickBarSegments(actions, editKey, typed)` 改为带模型主题的渲染器或给 `quickBarSegment` 增加预渲染的 `styled` 字段：
  - 编辑态且 `quickNSelected`：`val` 用 `bgc(m.theme.SelBg, val)` 显示（整值选中背景），前缀 `last ` 正常 Dim；无 `▏`。
  - 编辑态未选中且 `quickN == ""`：显示 `a.Default`（`fg(m.theme.Faint, "1")`）作为占位；非空时显示 `quickN`。
  - 宽度计算仍用纯文本 `text = key + " " + label`（`bgc` 不占宽），`quickZones()` 与渲染一致。
- 双击：`model` 加 `quickClickKey int`、`quickClickAt int64`（与列表的 `clickRow/lastClick` 分开，避免与行点击冲突；`resetTransient` 清零）。`handleQuickMouse` 左键按下命中的按钮 `btn != 0`：
  - 若与上次同一 `btn` 且 `time.Since(quickClickAt) < doubleClickMs`：清 `quickClickKey/At`，`leaveHeaderMode()`，取当前 `quickPick` 的值（`m.lastN`）调用 `runLastN(strconv.Itoa(m.lastN))`（可编辑项）或直接 `runQuickAction(btn)`（非编辑项），不进入/退出编辑态后直接应用。
  - 否则记录 `quickClickKey=btn, quickClickAt=now`，走现有 `runQuickAction(btn)`（`¹` 立即应用，`²` 进入编辑态）。
  - 双击只对可编辑项有差异：`¹` 单击即应用，双击第二次等同再次应用（无额外语义）。
- 键位提示/帮助/README/`--help` 同步为 `¹ ²`、`² last n`（可双击直接应用，编辑态首键覆盖）。

### D4：ref chip 最新提交判定与规范化

- `git.Ref` 增加 `AtTip bool`（解析后填充：`Commit != "" && Branch != ""` 且该提交等于分支最新提交）；`Resolved` 在 `Commit != "" && Branch != ""` 时判断：`merge-base --is-ancestor` 成立后 `rev-list --count Commit..Branch == 0` → `AtTip = true`；否则若 count>0 填 `Behind`。仍只做必要的 git 调用：先尝试 `rev-parse Branch` 与 Commit 比较，相等则 AtTip 且跳过 merge-base/rev-list；不等再走原逻辑。
- picker 确认规范化：`normalizePick(chosen git.Ref) git.Ref`——若 `chosen.Commit != "" && chosen.Branch != ""` 且 `chosen` 是该分支最新提交（用 `p.commits` 中该分支首条 refCommit 或后端的 tip 查询判定），返回 `git.Ref{Branch: chosen.Branch, Short: chosen.Short}`（丢弃 Commit）；否则原样返回。应用点：键盘 Enter 提交列（`p.col == 1`）、鼠标双击提交行、双击分支默认值（已是分支引用）。分支行确认本来就是分支引用。
- chip 显示（`refChipParts` 改为可访问 `m.status`/`m.head` 的方法或参数）：
  - `Branch=="" && Commit==""` → `unset`/`working tree`。
  - `Branch==""` → 短 hash（detached 提交）。
  - `Commit==""` → 分支名。
  - `Commit!="" && Branch!=""`：
    - 若 `AtTip`（或 commit == 该分支 tip）：**源端**只显示分支名；**目标端**若该分支是当前检出分支（`ref.Branch == m.head.Branch`）、`m.head.Hash == ref.Commit` 且 `!m.status.Clean()`，显示 `branch@short`；否则只显示分支名。
    - 否则（历史提交）：`branch@short ~N`（Behind>0 时加 `~N`）。
  - 目标端为分支引用且工作区脏：target 被规范化为 `{Branch: cur}`（Commit 为空），需要显示 `branch@short` 时使用 `m.head.Short`（当前分支 tip 的短 hash）作为 hash；条件：`ref.Branch == m.head.Branch && ref.Commit == "" && m.head.Branch != "" && !m.status.Clean()`。干净时不显示 hash。detached HEAD 的目标（Commit 非空、Branch 为空）按 detached 短 hash 显示。
- `computeQuickPicks` 的 `headRef` 已在 D3 规范化为分支引用，因此 `² last n` 的 target 自动符合上述规则；`refChipParts` 不再输出 tip 的 `@hash`（脏 target 例外）。
- 备选：仅隐藏 tip 的 hash 而不规范化——分支前进后 chip 与行为不一致（仍固定在旧提交）；规范化使显示与“跟随分支最新”语义一致，采纳规范化。

## Risks / Trade-offs

- [fetch 网络慢/离线挂住] → `FetchAll` 使用 10s context 超时且 `GIT_TERMINAL_PROMPT=0`；SSH 追加 `BatchMode=yes`（不覆盖用户已设的 `GIT_SSH_COMMAND`）；失败只显示状态栏错误。
- [`git status` 在大仓库耗时影响 reload 延迟] → 状态摘要与变更列表在同一个异步 `reloadCmd` 里串行获取；启动同步路径仍是一次 `git status`（与仓库选择页现有做法一致），不进入按键/渲染热路径。
- [根行状态宽度挤占窄终端] → 根行先按当前宽度 clip（超宽时截断状态尾部/仓库名），不换行不改变 body 高度；测试覆盖窄宽度行宽等于终端宽。
- [tip 规范化让“固定最新提交”无法再表达“停在此刻的提交”] → 这是预期语义（分支引用跟随最新）；需要固定旧提交时在 picker 选历史 commit 即可。
- [双击按钮与单击进编辑态的时序] → 400ms 内两次按下同一按钮才触发双击；第一次点击进入编辑态后第二次点击仍命中同一按钮，先退出编辑态再应用当前值；记录用独立字段并在 `resetTransient` 清零。
- [picker 的提交列表可能尚未加载完成时无法判定 tip] → `normalizePick` 在未取得该分支任何 commit 行时保守地保持原提交（不规范化），加载完再确认即可走规范化路径。

## Migration Plan

无数据迁移；纯界面与显式按键行为变化。`HEAD~1→wt` 与 `³` 键移除，`last n` 改为 `²`。

## Open Questions

（无）
