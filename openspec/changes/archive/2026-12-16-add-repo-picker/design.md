# Design

## Context

现状：`cmd/diffwalk/main.go` 调用 `git.Discover()`，失败即输出 `not inside a git work tree` 并 `os.Exit(1)`。`internal/ui.New(repo, base, opts)` 构建单仓库模型（`repo *git.Repository`），页面枚举 `pageTree/pageDiff/pagePicker`，`View()` 与 `handleMouse`/`handleKey` 以 `m.cur` 分派；标题栏由 `headerChips()` 渲染两个 ref chip。`internal/git` 的 `Repository` 已提供 `Open(dir)`（见 `internal/git/git.go`），可在已知目录重建句柄。`internal/ui` 的 `ReviewStore` 以 repo 的 git 目录存放审阅状态（`.git/diffwalk/state.json`），每个仓库天然独立。

约束：在 git 仓库内启动的行为与键位保持兼容；不新增外部依赖；渲染仍要满足每行宽度稳定与固定框架高度；`preview` 构建标签下的 `dev_preview.go` 需继续可用。

## Goals / Non-Goals

**Goals:**
- 非 git 目录启动进入仓库选择页面，发现最多 `group/subgroup/repo` 层级的仓库。
- 仓库行显示名称、分支与 p10k/starship 风格的着色状态摘要。
- 可选中进入现有单仓库 UI，并可返回列表（保留各仓库审阅进度）。
- 仓库发现与状态读取有独立可测的 API。

**Non-Goals:**
- 不做「在未进入仓库时对所有仓库做合并 diff」——本方案只做仓库选择入口，进入某仓库后仍是现有的单仓库 diff。
- 不改变仓库内启动的参数/环境变量语义。
- 不做仓库的克隆、拉取或远程操作。

## Decisions

### 1. 非 git 目录 → 仓库选择页，而不是报错

`main` 中 `git.Discover()` 失败时，不再退出，而是构造仓库选择模型并以 `startDir` 为根扫描；`git.Discover()` 成功时仍直接 `ui.New(repo, base, opts)`。

依据：用户明确选择了「当前目录非仓库时，只打开文件树，选中目标仓库后进入现有 ui 操作界面」的方向，避免多项目审阅时反复 cd/退出。备选（一次启动直接展示所有仓库聚合 diff）被放弃，因为它需要重新定义顶部 ref 的跨仓库语义且复杂度高；仓库选择页把 ref 语义留在进入后的单仓库模型里，无需改动 `Ref` 模型。

### 2. 仓库发现：朴素目录遍历，不调用外部工具

在 `internal/git`（或 `internal/repo`）新增 `DiscoverRepos(root string, maxGroupDepth int) []RepoInfo`：从 `root` 用 `os.ReadDir` 做广度/深度受限遍历，最多向下两层 group（仓库相对 root 的段数 ≤ 3），遇到含 `.git` 的目录立即记录并停止深入；跳过隐藏目录（`.` 开头）、`node_modules`、`vendor`、`target`、`dist`、`build` 等常见目录。`.git` 可以是目录或文件（worktree 场景），两者都识别。相对 `root` 的路径用于展示，绝对路径用于构造 `git.Repository`。

依据：层级小（≤3 层），直接 `ReadDir` 比 shell 调 `find` 更可控、可单测、不依赖平台 `find` 参数；遇到 `.git` 停止递归防止嵌套仓库重复与 Git 子模块爆炸。备选：`git submodule`/`find -maxdepth 3 -name .git`——外部命令在测试与路径含特殊字符时更脆弱。

### 3. 仓库状态：解析 `git status --porcelain=v2 --branch -z`

在 `internal/git` 新增 `StatusSummary(dir string) RepoStatus`，运行 `git -C dir status --porcelain=v2 --branch -z`（并沿用 `gitCmd` 的环境：`--no-pager`、`core.quotepath=false`、`GIT_TERMINAL_PROMPT=0`）。解析：
- `# branch.oid <hash>` 或 `(initial)` → 空仓库标记；
- `# branch.head <name>` 或 `(detached)` → 分支名 / detached；
- `# branch.ab +N -M`（仅当有上游）→ ahead/behind；
- 每条 `1`/`2` 记录的首字段 XY：X 为暂存状态、Y 为工作区状态；
- `?` 记录 → 未跟踪；`u` → 冲突（归入修改）。

返回结构：`RepoStatus{Branch string, Detached bool, DetachedShort string, Empty bool, Staged int, Modified int, Untracked int, Ahead, Behind int}`。字段为计数而非 bool，便于显示数量与颜色判定。

依据：porcelain v2 带 `-z` 是为机器解析设计的（NUL 分隔、明确字段），避开人类可读 `git status` 的本地化与颜色问题；备选解析 `git status --short` 在不同 git 版本与 locale 下不够稳定，`git status -sb` 难以区分 staged/unstaged。

「类似 p10k/starship」的语义映射到现有主题：干净（无任何计数且 ahead=behind=0）用 `theme.Added`（或中性）；修改/删除 `theme.Modified`；未跟踪 `theme.Dim` 或 `theme.Accent`；暂存 `theme.Added`；领先 `theme.Added`；落后 `theme.Deleted`；空仓库 `theme.Dim`；detached `theme.Modified`。具体色值在 `Theme` 新增字段（不写死），默认与现有 dark/light 调色板一致。

### 4. 仓库选择页面的模型状态与路由

在 `internal/ui` 新增 `pageRepo`（或 `pageRepoPicker`），`model` 增加：
- `startDir string`、`mode string`（`single` / `picker`）；
- `repoModel *repoPickerState`（独立结构，持有发现的 `[]repoNode` 树、可见行、光标、offset、扫描函数引用）；
- `fromPicker bool`：记录当前单仓库模型是否由仓库选择进入，决定 `Esc`/返回键是回列表还是保持原语义。

页面分派：`View()` 在 `m.cur == pageRepo` 时调用 `viewRepoPicker()`；`handleKey`/`handleMouse` 前置分派与现有 `pagePicker` 类似。进入仓库：用 `git.Open(path)`（或 `Open` 复用一个只持有 Dir 的 `Repository`）构造新的单仓库 `model`（`ui.New(repo, base, opts)` 当前会同步 `reload`，在仓库较少时可直接调用；若仓库大，可复用现有异步 `reloadCmd` 路径，保证第一次渲染后加载）。返回：把当前单仓库模型保存于 `m.repoM` 的缓存中（按绝对路径缓存 `model` 或在返回时重建并依赖 `ReviewStore` 恢复标记——后者更简单且不引入模型拷贝问题），切换 `m.cur = pageRepo` 并重建列表。

依据：`model` 已有 `cur` 页面枚举与 `showHelp` 等覆盖页，沿用这一路由比引入嵌套 tea.Model 更小改动；审阅标记已持久化到各仓库的 `.git/diffwalk/state.json`，返回再进入天然保留进度，无需在内存里维护多份模型。备选：把仓库选择做成独立的 `tea.Model` 再切回，会改变现有 `Update` 的顶层结构且共享状态（theme、options、width/height）传递更繁琐。

**单仓库返回键**：用户希望在仓库内能返回列表。现有 `Esc` 在 tree 页是退出、在 diff 页是返回 tree。设计：仅当 `fromPicker` 为真时，tree 页的 `Esc`（或专门的 `b` 键，待实现时定并写入帮助/README）返回列表；`q` 仍退出。为避免与现有功能冲突，使用 `Esc` 返回（与其它返回/退出语义一致）：树的 `Esc` 在 `fromPicker` 为真时回到仓库列表；在 diff 页 `Esc` 先清搜索再返回仓库列表；直接启动时 `Esc` 保持原有退出行为。需在 help 与 README 记录。

### 5. 仓库选择页的树结构与渲染

把发现的仓库路径按 `/` 拆成 `group/subgroup/repo`，复用/仿照 `internal/diff.BuildTree` 的结构生成目录树（中间节点为 `IsDir: true` 的 group 目录，叶子为仓库节点）。为区分「普通目录」与「叶子仓库」，新增 `repoNode` 结构（或给 `TreeNode` 增加 `Repo *RepoRow` 字段）。目录节点显示 `name/` 与折叠标记，仓库节点显示：图标 + 仓库名 + 分支（detached 时显示 `@hash` 或 `(detached)`）+ 状态摘要符号（用字母/数字与颜色，如 `±2 !1 ?3 ↑2 ↓1` 或更紧凑的 `2 1 3` 体系）。摘要必须对所有状态有明确图例（可放帮助页或在列表上方一行）。

宽度稳定：沿用 `lineBuilder`、`rightAlign`、`fitWidth` 以及对选中/未选中的整行 pad，保证点击与重绘稳定；大列表避免每帧重算状态（扫描一次并缓存，`r` 重新扫描）。

### 6. 目录深度与扫描边界

`maxGroupDepth = 2`（用户明确“最多两层 group”）：从 root 出发，root 下的目录为 group，下一层为 subgroup，再下一层若是 git 仓库则为 repo。等价于仓库根目录相对 root 的路径不超过 3 段（`a/b/repo`）。仓库位于 `root/a/repo`（一层 group）与 `root/repo`（0 层 group）也都包含。遇到 `.git` 后停止递归，不继续向下寻找嵌套仓库。

依据：用户需求原话「/group/subgroup/repo 这种层级的 diff，最多两层 group，并只 diff 底层的项目仓库」；上限避免在 monorepo 或巨大目录树下遍历过深。备选无限递归——会意外扫到非常深的依赖目录，且性能不可控。

## Risks / Trade-offs

- [非 git 目录下的仓库扫描可能较慢（大量目录）] → 限制深度 ≤3、跳过隐藏与常见依赖目录、遇到仓库即停；扫描在启动时同步执行或异步进行并可 `r` 刷新；测试目录小不影响。
- [仓库很多时列表很长] → 沿用树形折叠/展开、`g`/`G` 跳转与视口裁剪；必要时后续可加模糊过滤（不在本变更必需范围内）。
- [`git status` 对每个仓库逐一调用在大批仓库下有成本] → 仅在列表首次加载时对可见/发现的仓库各跑一次；对无效/无权限目录忽略错误并显示为不可用或跳过；后续可做并发（`tea.Cmd` 批量）。
- [返回列表后的模型状态] → 以 ReviewStore 恢复标记代替缓存整个 model，避免拷贝 `tea.Model`/指针共享问题；但重新进入大仓库会重新 `ListChanged`（可接受，和重新打开 diffwalk 一致）。
- [键位冲突（`b` 与现有键）] → 先确认现有 tree 页未占用 `b`（现有键位见 README）；若冲突则选备用键并在帮助/README 标注。
- [在直接启动模式误出现返回操作] → 用 `fromPicker` 门控，单仓库直接启动时返回键不生效或保持原语义；加模型测试覆盖。

## Migration Plan

无数据迁移，无破坏性变更。新增页面与 git 能力为增量；非 git 目录行为由「报错退出」变为进入选择页，符合目标。回滚即 revert 该提交。

## Open Questions

- 仓库选择页是否需要 `/` 模糊过滤（与 ref picker 类似）？可后续按需添加；本变更先做树形导航与刷新。
- 仓库状态摘要的具体符号/图例形式（字母数字组合 vs 图标）在实现时定稿并同步到帮助页与 README。
