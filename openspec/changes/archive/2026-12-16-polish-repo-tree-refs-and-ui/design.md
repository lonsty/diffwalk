# Design

## Context

现状见 proposal.md。与本次设计直接相关的实现状态：

- `internal/diff/diff.go` 的 `IsNoisy(path)` 用硬编码的 `noisySuffixes` / `noisyNames` 判定噪声文件；`internal/git.ListChanged` 在列变更时直接调用它填充 `FileEntry.IsNoisy`；UI 用 `Noisy` 主题色与 `a` 键控制显隐，文案为 “generated files / 生成文件”。
- `internal/git/git.go` 的 `Ref{Branch, Commit, Short}` 只记录分支与提交 hash；`Ref.Resolved` 只补全 `Short`；`internal/ui/layout.go` 的 `refChip` 渲染 `name@hash`，零值目标端回退为 `m.headName + @m.headHash`。
- `internal/ui/picker.go` 的 `newPicker` 把 `p.col` 留在分支列（除非 `wantCommit` 命中）；`internal/ui/mouse.go` 的滚轮只移动 `p.cursor()` 即当前高亮列。
- 鼠标只开启 `tea.WithMouseCellMotion()`（只发送按下/释放/滚轮，不发送单纯移动），`mouse.go` 不处理 `MouseActionMotion`；所有选中行都使用同一个 `Theme.SelBg`。
- 仓库叶子行 `renderRepoRow` 调用 `iconFor(e.Info.Path, m.opts.Icons)`，仓库目录路径通常没有扩展名，回退到 `iconDefault`（普通文件图标）。

约束：保持每行宽度稳定与固定框架高度（标题栏、分隔线、主体行数不随状态变化）；不引入新的外部依赖；不改变既有键位语义（`a` 仍切换显示，`s`/`t` 仍打开选择器）；`preview` 构建设施可继续驱动所有新交互。

## Goals / Non-Goals

**Goals:**
- 低关注文件规则可配置（全局 `~/.config/diffwalk/ignore`），类 `.gitignore` 语法，内置默认，按需生成带注释配置。
- 顶部 ref chip 通过 `~N` 位置与分支名语义，让分支最新提交、历史提交、工作区一望而知。
- 选择器默认高亮提交列；滚轮按鼠标指针所在列生效且不抢键盘焦点。
- 树/仓库树/选择器/chip 具备悬停轻高亮 + 选中深高亮的两级鼠标反馈。
- 仓库树叶子使用专用仓库图标。

**Non-Goals:**
- 不实现每仓库独立的 `.diffwalkignore`（本次为全局配置；未来可扩展查找顺序）。
- 不实现自定义主题或配置文件热重载。
- 不改变 `git` 比较范围、审阅状态持久化与 diff 渲染逻辑。
- 不实现仓库选择页的远程克隆或 git 操作。

## Decisions

### 1. 低关注规则：独立解析器 + 全局配置文件

在 `internal/diff` 新增规则类型与解析/匹配：
- `type IgnoreRules struct { rules []ignoreRule }`，`ignoreRule{pattern, negate, dirOnly, anchored}`；
- 语法对齐 `.gitignore` 的常用子集：去空白与 `#` 注释；`!` 否定（仅对同一规则集中有效）；去尾 `/` 标记仅匹配目录；含 `/`（首或尾）则相对仓库根锚定，否则匹配任意层级的文件名；`*`、`?`、`**` 通配；后出现的规则覆盖先出现的（从后往前匹配，命中即返回，含否定）。匹配对象是仓库相对路径（`/` 分隔），目录规则匹配路径段前缀。
- `DefaultIgnoreRules()` 返回与现有默认列表等价的规则集；`DefaultIgnoreFile()` 返回带注释的默认配置文件文本。
- `LoadIgnoreRules(path string)`：文件不存在返回默认规则 + nil 错误；存在则读取并解析，得到**替换**默认的规则集；不可读时返回默认规则与错误（调用方把错误显示出来）。

配置路径：`IgnoreConfigPath()` 读 `$XDG_CONFIG_HOME/diffwalk/ignore`，为空用 `~/.config/diffwalk/ignore`。`WriteDefaultIgnoreFile(path)`：父目录 `MkdirAll`；文件已存在返回 `os.ErrExist` 包装的错误（不覆盖）；否则写入 `DefaultIgnoreFile()`。

接入点：`model` 在创建（`New`/`NewRepoPicker`/`openRepo`）时加载忽略规则到 `m.ignore *diff.IgnoreRules` 与 `m.ignoreErr string`；`git.ListChanged` 改为接收 `Exclude func(path string) bool`（nil 表示不过滤），不再内部调用 `diff.IsNoisy`；`FileEntry` 的低关注标记字段统一命名为 `LowAttention`，替换旧的硬编码判定。

快捷键：文件树页新增 `i`（不在搜索/帮助态）调用 `WriteDefaultIgnoreFile`，结果通过 `m.notice`（一行提示，显示在树页面 prefix/error 区并随下一次按键或刷新清除）反馈：成功 “ignore rules written to ~/.config/diffwalk/ignore”，已存在 “ignore rules already exist: …”，失败显示错误。`ignoreErr` 在树页面显示为一行错误提示（不阻塞继续使用）。`a` 键仍切换低关注文件显示；统计/空状态文案改为 “low-attention / 低关注文件”，`--debug-diff` 输出同步。

备选：每仓库 `.diffwalkignore`（用户明确选择全局配置）；配置与内置规则合并（用户明确选择“用户规则整体替换默认”，替换更可预测且用户可复制默认内容后修改）；CLI 子命令生成配置（TUI 内快捷键更贴近使用场景，且用户选择了“快捷键按需生成”）。

### 2. Ref 相对位置：在 git 层解析并缓存在 Ref

`git.Ref` 增加 `Behind int`（相对该分支/引用最新提交落后多少提交；0 表示最新或未知）。`Ref.Resolved(repo)` 在补全 `Short` 后，当 `Branch != "" && Commit != ""` 时，通过 `git rev-list --count <Commit>..<Branch>` 得到 `Behind`（失败或不是祖先时保持 0）。`ListBranches` 的 `BranchEntry` 增加 `Tip`（完整或短 hash）以便判断“固定提交是否就是分支最新提交”：若 `Short == Tip` 或 `Commit == rev-parse Branch`，视为最新（Behind=0，不显示 `~N`）。

渲染（`layout.go` 的 `refChip`）：
- 仅分支（`Branch != "" && Commit == ""`）：`‹main›`（无 hash、无 `~N`），零值 target 仍 `‹working tree›`（由 `headName/headHash` 支持，但不再显示 hash）；
- 固定提交：`‹main@1c13fce›`，若 `Behind > 0` 追加 ` ~N`（`‹main@d02eb61 ~2›`）；若提交即分支 tip，则只显示 `‹main@1c13fce›`；
- 仅 commit 无分支：`‹1c13fce›`；
- `emptyTreeLines` 与 `Ref.Label()` 同步：分支标签不再拼 hash（`Label()` 保持可读：branch 或 branch@short，但 chip 用专用函数 `refChipText(ref)`）。

点击区域仍由 `refChipZones` 按渲染宽度计算，新增 ` ~N` 会自动纳入宽度。`--debug-diff` 打印 `Behind` 信息可选。

### 3. 选择器默认高亮提交列 + 滚轮按指针列

- `newPicker`：默认 `p.col = 1`（提交列）；若 `wantCommit` 命中则光标定位该提交；若正在编辑 target 且默认 working tree 是首个提交行，光标默认落在 working tree 行（索引 0）。分支列的 `bcursor` 仍定位到当前端分支/检出分支，用于加载右侧提交。
- `updatePicker`：`tab/left/right/h/l` 仍切换 `p.col`；`/` 搜索时 `p.col = 0`（搜索作用于分支列，因为要输入分支名，切回后可再选）；确认键按 `p.col` 选择。
- 滚轮（`mouse.go`）：根据 `msg.X` 相对 `leftW` 判定指针所在列（`onLeft := msg.X < leftW`，已有 `pickerColumns`）：
  - 指针在分支列：移动 `p.bcursor`（不改变 `p.col`），`wantCommit=""`，调用 `p.loadCommits()`（异步/缓存）；分支列视口自动滚动。
  - 指针在提交列：移动 `p.ccursor`，不改变 `p.col` 与分支列；提交列视口滚动。
  - 滚轮不改变键盘焦点 `p.col`，也不改变另一列光标；`handleMouse` 的滚轮分支按 `onLeft` 分流，点击仍切换 `p.col`（点击行为保持既有）。
- 需要每列独立视口偏移（已有 `boffset`/`coffset`）和 `syncPickerViewport`（已同步两列，继续生效）。

备选：滚轮作用于“当前高亮列”（用户指出不符合直觉）；滚轮作用于指针列并切换焦点（被拒绝，保留键盘焦点独立）。

### 4. 两级鼠标反馈与全移动事件

- `cmd/diffwalk/main.go` 从 `WithMouseCellMotion()` 改为 `WithMouseAllMotion()`（bubbletea 的 all-motion 传递悬停，文档注明终端不支持时回退 X10/cell；仍发送点击/滚轮）。
- `model` 增加 `hoverRow int`（当前悬停的列表行索引，-1 表示无）与 `hoverChip int`（0 无、1 source、2 target），以及 `hoverCol int`（选择器悬停列，-1 无）。
- `handleMouse` 在最前处理 `msg.Action == tea.MouseActionMotion`：按当前页面把 `msg.X/Y` 映射为行索引或 chip 区域，更新 hover 状态并返回（不触发点击逻辑）。任何按键/点击/页面切换/离开时清除或重算 hover。`MouseActionRelease` 等默认忽略。
- 渲染：选中行使用 `Theme.SelBg`（深），悬停但未选中行使用新增 `Theme.HoverBg`（浅，dark 用比 SelBg 亮的灰，light 用比 SelBg 略深的灰，颜色互不相同且与 SelBg 区分）；标题栏 ref chip 悬停时用 `HoverBg`，选中/激活的 picker 侧仍用 `SelBg`。悬停高亮仅作用于该行整行（保持宽度稳定，不改变布局宽度）。
- 树、仓库树、选择器两列都使用同一 hover 判定：hover 为屏幕 0-based 行 → `listIndexAt(msg.Y, vp, top, total)`，并需与当前 focus 列的选中逻辑一致（选择器悬停列内行）。
- `dev_preview.go` 增加 `hover:X,Y`（转换为 `MouseActionMotion`，`Button: MouseButtonNone`），便于离线验证悬停渲染。
- 选择 `WithMouseAllMotion` 后终端原本的本地文本选择需 Shift（README/帮助已说明 shift+drag）。

备选：不用鼠标追踪而靠点击后才显示；或仅对可点击行做下划线提示（不满足“悬停轻高亮、选中深高亮”的要求）。

### 5. 仓库树图标

`style.go` 增加 `iconRepo = "\uea62"`（nf-cod-repo，通用仓库图标而非 GitHub 品牌图标；位于 BMP 私有区，与现有 `iconDirOpen/Shut`、`iconDefault` 同属宽度 1 的单列字形，不会命中 `isWide` 的宽字符区间）。`renderRepoRow` 对仓库叶子改用 `repoIcon()`：`opts.Icons` 为真返回 `iconRepo`，否则返回 `" "` 保持 1 列。目录节点继续用文件夹图标；`DIFFWALK_ICONS=0` 时仓库行不出现 PUA 字形。

### 6. 术语统一与兼容

代码与文档中的 “Noisy/generated/自动生成/噪声文件” 统一改为 “low-attention/低关注文件”；`diff.FileEntry` 字段改为 `LowAttention`（同步 `git.ListChanged`、`model.rebuild`、`tree.go` 与测试），`Theme.Noisy` 改名 `LowAttention`。`--debug-diff` 输出格式保持字段但文案改为 low-attention。帮助页与 README 更新 `a` 说明、`i` 生成配置、悬停/滚轮/ref chip 说明。

## Risks / Trade-offs

- [全移动鼠标事件增加事件量与重绘] → 仅更新 hover 行时重绘该行（宽度稳定行缓存仍生效）；`MouseActionMotion` 在没有 hover 变化时直接返回，不触发 viewport 同步。
- [部分终端不支持 all-motion / 悬停事件被吞] → bubbletea 会回退到 X10/cell 模式，点击与滚轮仍可用；悬停只是增强反馈。
- [终端 Shift 选择文本与鼠标追踪冲突] → README/帮助已有 Shift 绕过说明；不改变默认启用鼠标的行为。
- [`git rev-list --count Commit..Branch` 对每个渲染/刷新调用成本] → 只在 `Resolved`（刷新/选择器打开）时对两个 ref 各调用一次，并在 `Ref` 上缓存 `Behind`；分支列表不逐个计算，仅当需要判断 tip 时用已取到的短 hash 比较。
- [全局配置文件语法错误/不可读] → `ignoreErr` 显示错误并回退默认规则；解析采用宽容策略（无效行忽略），不会崩溃。
- [生成默认配置覆盖用户改动] → 文件存在即拒绝写入（`os.ErrExist`），仅提示路径；父目录创建失败显示错误。
- [测试依赖旧文案/旧字段] → 同步更新现有断言；补充新测试覆盖配置、位置、滚轮、悬停、图标。

## Migration Plan

无数据迁移。旧版本没有忽略配置文件，升级后行为与原来一致（内置默认规则）。用户按 `i` 生成配置后可自行修改；删除该文件即回到内置默认。若字段/文案改名，一次性完成并保持对外行为兼容；回滚即 revert 本变更提交。

## Open Questions

- 配置中是否需要在未来支持每仓库覆盖（`.diffwalkignore`）与多路径查找顺序？本次不做，但解析器与加载函数按可复用设计。
