## MODIFIED Requirements

### Requirement: 顶部 ref chip 显示语义
系统 SHALL 在单仓库页面的标题栏右侧显示 base 与 head 两个 ref chip，并让 chip 的 `‹›` 内直接表达评论 scope 身份、`‹›` 外的后缀只表达当前观察或工作区状态：`...` 分隔符表示不同分支对 MR（身份为 `base 分支...head 分支`），`..` 分隔符表示精确范围（身份为解析后的端点）；分隔符 MUST NOT 随比较模式变化、MUST NOT 可点击或可悬停。仅 MR 端允许在 `‹›` 外显示暗色 view 后缀 `@short⇣N`（固定到分支上的历史提交）；range 端 MUST 将 `branch@short⇣N` 或纯 `short` 写在 `‹›` 内。head 为 working tree 时 MUST 在 head chip 后显示 `󰉋`（nf-md-folder_open，`DIFFWALK_ICONS=0` 时显示 `wt`）状态后缀，且分支名优先显示（检出分支名，无分支显示 `detached`），MUST NOT 显示 `@HEAD hash`。点击键帽、chip 主体、view 后缀或 WT 后缀 MUST 打开对应端的 ref picker；chips 名称 MUST 使用中性主体色，chips 前方 MUST 分别带有 `b` 与 `h` 快捷键键帽。终端宽度不足时 MUST 先丢弃 `‹›` 外的 view 后缀，再截短分支名，WT 图标/后缀 MUST 尽量保留。

#### Scenario: MR 分支对与 working tree
- **WHEN** base 为 `origin/master`、head 为检出 `yazi-all-files` 的 working tree
- **THEN** chip 显示 `b ‹origin/master› ... h ‹yazi-all-files› 󰉋`（`DIFFWALK_ICONS=0` 时为 `h ‹yazi-all-files› wt`）

#### Scenario: MR 固定历史提交的 view 后缀
- **WHEN** base 为 `origin/master` 的历史提交 `5b914ab`（落后 1 个提交），head 为 `yazi-all-files`
- **THEN** chip 显示 `b ‹origin/master› @5b914ab⇣1 ... h ‹yazi-all-files›`，view 后缀位于 `‹›` 外

#### Scenario: range 精确端点
- **WHEN** 比较为同一分支的固定范围（`HEAD~1..HEAD`）或纯提交对
- **THEN** chip 使用 `..` 分隔并将 `@short⇣N` 或 `short` 写在 `‹›` 内，例如 `b ‹feature/x@F1⇣1› .. h ‹feature/x›` 或 `b ‹M1› .. h ‹F2›`

#### Scenario: range 的 working tree
- **WHEN** 比较为固定 base 提交到工作区
- **THEN** chip 显示 `b ‹origin/master@M2› .. h ‹feature/x› 󰉋`；无检出分支时显示 `h ‹detached› 󰉋`

#### Scenario: 分隔符不可交互
- **WHEN** 鼠标悬停或点击 header 中的 `..`/`...` 分隔符
- **THEN** 不产生 hover 高亮、不切换比较模式，比较模式仍由 `c` 与标题 `[2-dot]`/`[3-dot]` 徽标控制

#### Scenario: 窄宽度回退
- **WHEN** 终端宽度不足以显示完整 chips
- **THEN** 先去掉 `@short⇣N` view 后缀，再截短分支名，`󰉋`/`wt` 后缀尽量保留，header 保持单行且不超过终端宽度

#### Scenario: base 为分支最新提交
- **WHEN** base 选择 `origin/main` 且未固定到历史提交
- **THEN** chip 显示 `origin/main`，不显示 commit hash 或相对位置后缀

#### Scenario: 固定到分支最新提交
- **WHEN** base 选择 `main` 的当前最新提交（无论来自 picker 提交行还是快捷项 `HEAD`）
- **THEN** chip 显示 `main`，不显示 `@hash`、不显示 `⇣N`，且该端规范化为分支引用（不固定到具体提交）

#### Scenario: head 最新且工作区不干净
- **WHEN** head 指向另一分支最新提交，且该分支不是当前工作区分支
- **THEN** MR 形式显示 `b ‹base› ... h ‹branch›`（不显示 `@hash`）；若为 range（同分支）则由精确端点场景决定

#### Scenario: head 最新且工作区干净
- **WHEN** head 指向另一分支最新提交
- **THEN** MR 形式显示 `b ‹base› ... h ‹branch›`（不带 `@hash`）

#### Scenario: 固定到历史提交
- **WHEN** base 固定到 `main` 上比最新提交落后 2 个提交的 `d02eb61`
- **THEN** MR 形式显示 `b ‹main› @d02eb61⇣2`（view 后缀在 `‹›` 外）；range 形式显示 `b ‹main@d02eb61⇣2›`（在 `‹›` 内）

#### Scenario: head 为工作区
- **WHEN** head 保持默认的未提交工作区，检出分支为 `feature/x`
- **THEN** 显示 `h ‹feature/x› 󰉋`（无检出分支时 `h ‹detached› 󰉋`；`DIFFWALK_ICONS=0` 时图标为 `wt`）

### Requirement: 鼠标交互
系统 SHALL 支持点击选择行、再次点击打开文件或折叠目录、点击标题栏的 ref chip 整块打开对应端的选择器（在任何页面均有效），并在 picker 中点击分支加载提交、双击分支选择该分支的默认值（最新提交或 working tree）并关闭选择器、双击提交完成选择。分隔符 `..`/`...` MUST NOT 响应点击或悬停。鼠标悬停 MUST 提供轻高亮、选中行 MUST 使用更深的选中背景高亮，形成两级视觉反馈；悬停高亮 MUST 适用于树行、仓库树行、ref 选择器的分支列/提交列、标题栏 ref chip 以及 diff 页的代码行。悬停 header ref chip 时 MUST 在底部状态栏中间段显示该端说明与完整 scope，格式固定为 `角色 值 · 状态 · click to open picker · scope <完整键>`（base/head 角色，状态仅用 `branch tip` / `working tree` / `pinned N behind tip` / `commit` / `commit N behind tip`）；该文案优先级 MUST 低于确认提示、页面错误/加载与临时提示，鼠标移出或切换页面 MUST 恢复原页脚。滚轮在所有页面（文件树、diff、ref 选择器、仓库选择器、Claude 会话选择器与帮助页）MUST 只滚动视口，MUST NOT 改变任何光标、选中行或键盘焦点；ref 选择器在提交列滚轮到达已加载底部时 MAY 触发提交分页加载；键盘操作或点击行才移动光标并保持光标可见。ref 选择器中的滚轮 MUST 作用于鼠标指针所在的列（分支列或提交列），而不是键盘当前高亮列。在 diff 页点击代码行 MUST 把当前行光标移到该行，并在无评论编辑器打开时更新该行悬停高亮。

#### Scenario: 点击 ref chip
- **WHEN** 用户在 diff 页面点击 base chip（含 view 后缀）
- **THEN** 打开 base ref picker；点击 head chip 主体或 WT 后缀打开 head ref picker

#### Scenario: 点击范围分隔符切换比较模式
- **WHEN** 历史上点击 header 中两个 ref chip 之间的分隔符
- **THEN** 该行为已移除：分隔符不再响应点击或悬停，比较模式只由 `c` 与标题 `[2-dot]`/`[3-dot]` 徽标切换；点击或悬停分隔符不改变比较模式、页面或任何状态

#### Scenario: 悬停展示完整 scope
- **WHEN** 用户把鼠标悬停在 base chip 上，当前 MR 为 `origin/master...feature/x`
- **THEN** 状态栏中间段显示 `base origin/master · branch tip · click to open picker · scope origin/master...feature/x`

#### Scenario: 悬停 working tree 状态
- **WHEN** 用户悬停在 head 分支 working tree 上
- **THEN** 状态栏中间段显示 `head <branch> · working tree · click to open picker · scope origin/master...feature/x`

#### Scenario: hover 文案让位于提示与错误
- **WHEN** 悬停 chip 期间出现临时 notice、加载状态或错误
- **THEN** 状态栏显示该提示而非 hover 文案，提示结束后若鼠标仍在 chip 上恢复 hover 文案

#### Scenario: 分隔符不响应鼠标
- **WHEN** 用户点击或悬停在 `..`/`...` 上
- **THEN** 比较模式与页面都不变，无 hover 高亮

#### Scenario: 所有页面滚轮只滚动视口
- **WHEN** 用户在文件树、diff、ref 选择器、仓库选择器、Claude 会话选择器或帮助页滚动滚轮
- **THEN** 仅视口按滚轮方向移动（ref 选择器按指针所在列滚动），各页光标与选中行保持滚动前的值不变；随后点击命中的是当前视口中的正确行

#### Scenario: 悬停与选中两级高亮
- **WHEN** 鼠标移到某个列表行或 ref chip 上但不点击
- **THEN** 该行/chip 显示轻高亮背景；随后点击该行被选中时显示更深的选中背景

#### Scenario: 滚轮作用于指针所在列
- **WHEN** 用户在 ref 选择器中将鼠标放在提交列并滚动滚轮，即使键盘焦点在分支列
- **THEN** 提交列视口滚动，提交光标、分支列与键盘焦点不变；鼠标放在分支列滚动时同理只滚动分支列视口，不移动分支光标、不加载提交

#### Scenario: 点击 diff 行移动光标
- **WHEN** 用户在 diff 页点击某条可见的 diff 行
- **THEN** 当前行光标定位到该行，悬停高亮跟随鼠标所在行

#### Scenario: 滚轮不改变选中行的语义
- **WHEN** 用户在文件树中滚动滚轮后再点击可见行
- **THEN** 选中行在滚动后保持原行不变，点击命中的是当前视口中的正确行

#### Scenario: diff 页滚轮不改变当前行光标
- **WHEN** 用户在 diff 页滚动滚轮
- **THEN** 视口按滚轮方向移动，当前行光标仍停留在滚动前选中的行，不因滚轮而跳到可见区域边缘

### Requirement: Header 信息层次与 ref chips
系统 SHALL 使 header 左侧页面信息以页面上下文开头（标题、统计、模式徽标），MUST NOT 再以应用名 `diffwalk` 作为前缀；统计数量 MUST 使用中性/次级样式，比较模式 MUST 以方括号徽标（`[2-dot]` / `[3-dot]`）显示。文件树页标题统计 MUST 包含范围评论汇总（`N comments (X open, Y resolved, Z outdated)`，为零的类型省略，范围无评论时省略该段），并保留既有文件数/已审阅数与低关注隐藏/展开数量。文件树页在存在被过滤的低关注文件时 MUST 显示隐藏数量（`N hidden`），展开低关注文件后 MUST 显示低关注数量。单仓库页面右侧的 ref chips MUST 使用身份分隔符 `...`（不同分支 MR）或 `..`（精确范围），各自前方带可点击的快捷键键帽，键帽、chip、view 后缀与 WT 后缀均属于对应端的点击区，悬停与激活高亮 MUST 覆盖整段键帽加 chip；范围分隔符 `..`/`...` MUST NOT 可点击或可悬停；所有鼠标命中区间 MUST 与渲染列一致；chip 名称 MUST 使用中性主体色而非主题强调色。仓库选择页标题栏右侧 MUST 显示扫描目录概要而 MUST NOT 显示 ref chip；Claude 会话页 MUST 显示当前仓库目录概要而 MUST NOT 显示 ref chip。标题因终端宽度不足而需要裁剪时 MUST 优先省略或截断次级统计与详情段；只要左侧可用列仍足以容纳页面上下文与尾部的比较模式徽标，徽标 MUST 完整保留且 MUST NOT 被从右边缘截掉（极窄宽度下页面上下文与徽标本身放不下时回退为仅保留页面上下文）。标题中的计数名词 MUST 按普通英语单复数显示：数量为 1 时为 `1 file`、`1 repo`、`1 session`，大于 1 或为 0 时使用复数（评论计数沿用既有 `comment`/`comments` 规则）。

#### Scenario: header 标题不带品牌前缀
- **WHEN** 任一页面渲染
- **THEN** header 左侧以页面上下文（如 `tree`、`diff`、`refs`、`repos`、`claude`、`help`）开头，不出现 `diffwalk ›` 前缀；比较模式以 `[2-dot]` 或 `[3-dot]` 徽标呈现

#### Scenario: chips 带快捷键键帽且可点击
- **WHEN** 单仓库页面渲染 header
- **THEN** 右侧依次为 `b` 键帽、base chip（含 view 后缀）、身份分隔符（`..` 或 `...`）、`h` 键帽、head chip（含 view 后缀与 WT 后缀）；点击键帽或 chip 打开对应端 picker，命中列与渲染列一致

#### Scenario: 仓库与 Claude 页无 ref chips
- **WHEN** 仓库选择页或 Claude 会话页渲染
- **THEN** header 右侧显示扫描目录或仓库目录概要，不出现 ref chips

#### Scenario: 窄宽度标题保留比较模式徽标
- **WHEN** 终端宽度不足以显示完整的树页或 diff 页标题（含统计或文件路径段）与右侧 ref chips
- **THEN** 标题先省略或截断次级统计/详情段，在左侧空间足够时页面上下文与 `[2-dot]` / `[3-dot]` 徽标仍完整显示在 header 左侧，header 保持单行且不超过终端宽度

#### Scenario: 树页范围评论汇总
- **WHEN** 当前范围有 4 条 open、1 条 resolved、3 条 outdated 评论
- **THEN** 文件树页标题显示 `8 comments (4 open, 1 resolved, 3 outdated)`

#### Scenario: 树页隐藏数量
- **WHEN** 变更集包含被过滤的低关注文件，且处于隐藏状态
- **THEN** 文件树页 header 显示隐藏数量（如 `1 hidden`）；按 `a` 展开后显示低关注数量

#### Scenario: 标题计数单复数
- **WHEN** 变更集只有 1 个文件、仓库选择页只有 1 个仓库或 Claude 会话页只有 1 个会话
- **THEN** 标题分别显示 `1 file`、`1 repo`、`1 session` 而不是复数形式；数量为 0 或大于 1 时保持复数
