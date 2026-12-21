## MODIFIED Requirements

### Requirement: ref picker 页面
系统 SHALL 提供双列选择器：左列为分支（本地在前、远端在后，远端前缀以不同样式显示），右列为所选分支的最近提交，并在head 为当前分支时提供 working tree 行。选择器打开时 MUST 默认高亮提交列（current focus 位于 commit 列）；仍 MUST 支持模糊匹配过滤分支（按匹配的早与紧排序）、切换列、记住某端所选的分支与提交组合、标记当前端所指向的值以及标记当前检出分支。分支过滤输入 MUST 遵循统一文本输入规则（见「统一文本输入」）。在分支行确认 MUST 选择该分支，在提交行确认 MUST 选择该提交；鼠标单击分支行 MUST 只选中分支并在右列展示其提交，鼠标双击分支行 MUST 直接选中该分支的默认项（最新提交；head编辑当前分支时为 working tree 行）并关闭选择器。选择器页脚 MUST 在右侧显示当前聚焦列的位置/总数（`cursor/total`），并在分支列处于 `/` 过滤时于列头显示匹配数与总数（`matched/total`）。页脚主提示 MUST 包含切换编辑端（`b/h`）的提示。
#### Scenario: 模糊搜索分支
- **WHEN** 用户在 picker 中按搜索键并输入 `rtw`
- **THEN** 列表只保留按序包含这三个字符的分支，且更早、更连续的匹配排在前面

#### Scenario: 搜索只接收可打印字符
- **WHEN** 搜索模式下用户输入 `s`、`t` 或 `?`
- **THEN** 字符进入查询串，不切换base/head，也不打开帮助页

#### Scenario: 搜索接受查询与选择
- **WHEN** 搜索输入态下用户按下 `Enter`
- **THEN** 第一次 `Enter` 退出输入态并保留过滤与列表；再次 `Enter` 选中当前行并关闭选择器

#### Scenario: 在分支上确认
- **WHEN** 用户在分支列对某分支按下确认键
- **THEN** 该端被设为该分支的末端提交并关闭选择器

#### Scenario: 记忆分支与提交
- **WHEN** 用户从某分支选择了其中某个提交后再次打开该端的选择器
- **THEN** 选择器打开在该分支上且光标位于该提交

#### Scenario: 默认高亮提交列
- **WHEN** 用户打开任一端的选择器
- **THEN** 提交列处于当前高亮/键盘焦点，分支列保持可见且可点击或按切换列键切换过去

#### Scenario: 单击分支展示提交列表
- **WHEN** 用户在分支列单击某个分支
- **THEN** 该分支被选中，右列显示该分支的提交列表（head编辑当前分支时首行为 working tree），选择器保持打开

#### Scenario: 双击分支默认选中最新提交
- **WHEN** 用户在分支列双击某个分支
- **THEN** 该端被设为该分支的最新提交（head编辑当前分支时为 working tree 行）并关闭选择器，即使该分支的提交列表仍在异步加载也 MUST 在选择完成后生效

#### Scenario: 位置读数与过滤计数
- **WHEN** 用户在 ref picker 中移动光标或输入分支过滤
- **THEN** 页脚右侧显示当前列 `cursor/total`；过滤时分支列头显示 `matched/total`

### Requirement: 鼠标交互
系统 SHALL 支持点击选择行、再次点击打开文件或折叠目录、点击标题栏的 ref chip 打开对应端的选择器（在任何页面均有效），并在 picker 中点击分支加载提交、双击分支选择该分支的默认值（最新提交或 working tree）并关闭选择器、双击提交完成选择。鼠标悬停 MUST 提供轻高亮、选中行 MUST 使用更深的选中背景高亮，形成两级视觉反馈；悬停高亮 MUST 适用于树行、仓库树行、ref 选择器的分支列/提交列、标题栏 ref chip 以及 diff 页的代码行。滚轮在所有页面（文件树、diff、ref 选择器、仓库选择器、Claude 会话选择器与帮助页）MUST 只滚动视口，MUST NOT 改变任何光标、选中行、键盘焦点或加载状态；键盘操作或点击行才移动光标并保持光标可见。ref 选择器中的滚轮 MUST 作用于鼠标指针所在的列（分支列或提交列），而不是键盘当前高亮列。在 diff 页点击代码行 MUST 把当前行光标移到该行，并在无评论编辑器打开时更新该行悬停高亮。

#### Scenario: 点击 ref chip
- **WHEN** 用户在 diff 页面点击base chip
- **THEN** 打开base ref picker

#### Scenario: 所有页面滚轮只滚动视口
- **WHEN** 用户在文件树、diff、ref 选择器、仓库选择器、Claude 会话选择器或帮助页滚动滚轮
- **THEN** 仅视口按滚轮方向移动（ref 选择器按指针所在列滚动），各页光标与选中行保持滚动前的值不变；随后点击命中的是当前视口中的正确行

#### Scenario: 滚轮不改变选中行的语义
- **WHEN** 用户在文件树中滚动滚轮后再点击可见行
- **THEN** 选中行在滚动后保持原行不变，点击命中的是当前视口中的正确行

#### Scenario: diff 页滚轮不改变当前行光标
- **WHEN** 用户在 diff 页滚动滚轮
- **THEN** 视口按滚轮方向移动，当前行光标仍停留在滚动前选中的行，不因滚轮而跳到可见区域边缘

#### Scenario: 悬停与选中两级高亮
- **WHEN** 鼠标移到某个列表行或 ref chip 上但不点击
- **THEN** 该行/chip 显示轻高亮背景；随后点击该行被选中时显示更深的选中背景

#### Scenario: 滚轮作用于指针所在列
- **WHEN** 用户在 ref 选择器中将鼠标放在提交列并滚动滚轮，即使键盘焦点在分支列
- **THEN** 提交列视口滚动，提交光标、分支列与键盘焦点不变；鼠标放在分支列滚动时同理只滚动分支列视口，不移动分支光标、不加载提交

#### Scenario: 点击 diff 行移动光标
- **WHEN** 用户在 diff 页点击某条可见的 diff 行
- **THEN** 当前行光标定位到该行，悬停高亮跟随鼠标所在行

### Requirement: 仓库选择页面框架
系统 SHALL 为仓库选择页面使用与其它页面相同的框架（标题栏、分隔线、固定行数主体、页脚），标题栏右侧 MUST 不显示单仓库的 source→target ref chip，而是显示当前扫描目录或仓库数量等概要信息。页面切换时框架高度与分隔线位置 MUST 保持不变。仓库选择页正文 MUST 直接以仓库树开始，MUST NOT 以单独一行重复显示标题栏已显示的扫描根路径；没有发现仓库时，空状态说明 MUST 说明扫描根路径与可达深度。

#### Scenario: 仓库选择页面框架稳定
- **WHEN** 用户从仓库选择页面进入某个仓库再返回
- **THEN** 标题栏、两条分隔线与页脚位于相同屏幕行，主体高度不变

#### Scenario: 仓库选择页标题栏
- **WHEN** 仓库选择页面显示
- **THEN** 标题栏显示当前目录路径/仓库数量概要，而不是 base/head ref chip

#### Scenario: 仓库树直接起于正文首行
- **WHEN** 仓库选择页面显示有仓库的列表
- **THEN** 正文第一行即为第一条仓库或分组目录行，不重复显示扫描根路径

### Requirement: 顶部 ref chip 显示语义
系统 SHALL 在单仓库页面的标题栏右侧显示base 与 head两个 ref chip，并让用户可以直观判断该端指向分支最新提交、某个相对位置的历史提交，还是工作区：仅指向分支时 MUST 只显示分支名（代表该分支最新提交）；指向的提交就是该分支最新提交时 MUST 同样只显示分支名（不显示 `@hash` 与 `~N`）；指向更早的历史提交时 MUST 显示 `branch@short ~N` 形式（`~N` 为落后该分支最新提交的提交数）；head默认为工作区时 MUST 显示 `working tree`；head指向当前检出分支最新提交且工作区不干净（有暂存、未暂存或未跟踪改动）时 MUST 显示 `branch@short` 以提示改动不在比较范围内，工作区干净时 MUST 省略 hash。点击 chip 仍 MUST 打开对应端的选择器。chips 名称 MUST 使用中性主体色，chips 前方 MUST 分别带有 `b` 与 `h` 快捷键键帽显示可交互入口。

#### Scenario: 源端为分支最新提交
- **WHEN** base选择 `origin/main` 且未固定到历史提交
- **THEN** chip 显示 `origin/main`，不显示 commit hash 或相对位置后缀

#### Scenario: 固定到分支最新提交
- **WHEN** base选择 `main` 的当前最新提交（无论来自 picker 提交行还是快捷项 `HEAD`）
- **THEN** chip 显示 `main`，不显示 `@hash`、不显示 `~N`，且该端规范化为分支引用（不固定到具体提交）

#### Scenario: 目标端最新且工作区不干净
- **WHEN** head指向当前检出分支最新提交且工作区有未提交或未跟踪改动
- **THEN** chip 显示 `branch@short`（不带 `~N`）

#### Scenario: 目标端最新且工作区干净
- **WHEN** head指向当前检出分支最新提交且工作区干净
- **THEN** chip 显示 `branch`（不带 `@hash`）

#### Scenario: 固定到历史提交
- **WHEN** base固定到 `main` 上比最新提交落后 2 个提交的 `d02eb61`
- **THEN** chip 显示 `main@d02eb61 ~2`

#### Scenario: 目标端为工作区
- **WHEN** head保持默认的未提交工作区
- **THEN** chip 显示 `working tree`

### Requirement: Header 信息层次与 ref chips
系统 SHALL 使 header 左侧页面信息以页面上下文开头（标题、统计、模式徽标），MUST NOT 再以应用名 `diffwalk` 作为前缀；统计数量 MUST 使用中性/次级样式，比较模式 MUST 以方括号徽标（`[2-dot]` / `[3-dot]`）显示。文件树页标题统计 MUST 包含范围评论汇总（`N comments (X open, Y resolved, Z outdated)`，为零的类型省略，范围无评论时省略该段），并保留既有文件数/已审阅数与低关注隐藏/展开数量。文件树页在存在被过滤的低关注文件时 MUST 显示隐藏数量（`N hidden`），展开低关注文件后 MUST 显示低关注数量。单仓库页面右侧的 ref chips MUST 在各自前方带可点击的快捷键键帽（`b ‹base› → h ‹head›`），键帽与 chip 均可点击打开对应端的 ref picker，且鼠标命中区间 MUST 与渲染列一致；chip 名称 MUST 使用中性主体色而非主题强调色。仓库选择页标题栏右侧 MUST 显示扫描目录概要而 MUST NOT 显示 ref chip；Claude 会话页 MUST 显示当前仓库目录概要而 MUST NOT 显示 ref chip。标题因终端宽度不足而需要裁剪时 MUST 优先省略或截断次级统计与详情段；只要左侧可用列仍足以容纳页面上下文与尾部的比较模式徽标，徽标 MUST 完整保留且 MUST NOT 被从右边缘截掉（极窄宽度下页面上下文与徽标本身放不下时回退为仅保留页面上下文）。标题中的计数名词 MUST 按普通英语单复数显示：数量为 1 时为 `1 file`、`1 repo`、`1 session`，大于 1 或为 0 时使用复数（评论计数沿用既有 `comment`/`comments` 规则）。

#### Scenario: header 标题不带品牌前缀
- **WHEN** 任一页面渲染
- **THEN** header 左侧以页面上下文（如 `tree`、`diff`、`refs`、`repos`、`claude`、`help`）开头，不出现 `diffwalk ›` 前缀；比较模式以 `[2-dot]` 或 `[3-dot]` 徽标呈现

#### Scenario: 树页范围评论汇总
- **WHEN** 当前范围有 4 条 open、1 条 resolved、3 条 outdated 评论
- **THEN** 文件树页标题显示 `8 comments (4 open, 1 resolved, 3 outdated)`

#### Scenario: 树页隐藏数量
- **WHEN** 变更集包含被过滤的低关注文件，且处于隐藏状态
- **THEN** 文件树页 header 显示隐藏数量（如 `1 hidden`）；按 `a` 展开后显示低关注数量

#### Scenario: 标题计数单复数
- **WHEN** 变更集只有 1 个文件、仓库选择页只有 1 个仓库或 Claude 会话页只有 1 个会话
- **THEN** 标题分别显示 `1 file`、`1 repo`、`1 session` 而不是复数形式；数量为 0 或大于 1 时保持复数

#### Scenario: chips 带快捷键键帽且可点击
- **WHEN** 单仓库页面渲染 header
- **THEN** 右侧依次为 `b` 键帽、base chip、箭头、`h` 键帽、head chip；点击键帽或 chip 打开对应端 picker，命中列与渲染列一致

#### Scenario: 仓库与 Claude 页无 ref chips
- **WHEN** 仓库选择页或 Claude 会话页渲染
- **THEN** header 右侧显示扫描目录或仓库目录概要，不出现 ref chips

#### Scenario: 窄宽度标题保留比较模式徽标
- **WHEN** 终端宽度不足以显示完整的树页或 diff 页标题（含统计或文件路径段）与右侧 ref chips
- **THEN** 标题先省略或截断次级统计/详情段，在左侧空间足够时页面上下文与 `[2-dot]` / `[3-dot]` 徽标仍完整显示在 header 左侧，header 保持单行且不超过终端宽度

### Requirement: diff 页重新挂载与刷新键位
系统 SHALL 在 diff 页提供 `m` outdated 评论处理、`r` 刷新当前文件与 `b`/`h` 打开 base/head ref picker 的快捷键。`m` 进入模式后 MUST 只响应光标移动、`}`/`{`、`Enter`、`x`、`d`、`Esc`/`q` 与模式内鼠标；`r` MUST 重新加载并重新渲染当前文件并重新判定评论状态；`b`/`h` 打开 ref picker 后确认或取消均返回文件树。帮助页与 `--help` MUST 列出 `m`、`r`、`b`/`h`；diff 页页脚 MUST 显示当前文件的三类型评论计数，存在 outdated 时显示 `K outdated`。
#### Scenario: 重新挂载键与模式隔离
- **WHEN** 当前文件存在 outdated 评论，用户在 diff 页按 `m` 后按 `i` 或 `z`
- **THEN** 进入模式，`i` 与 `z` 不打开编辑器也不切换折叠；按 `Esc` 或 `q` 退出模式且不改变状态

#### Scenario: diff 页刷新当前文件
- **WHEN** 用户在 diff 页按 `r`
- **THEN** 重新加载并渲染当前文件，评论按最新文件内容重新判定为 active 或 outdated，状态栏在产生新 outdated 时给出数量提示

#### Scenario: 帮助与页脚提示
- **WHEN** 用户打开帮助页或在 diff 页查看页脚且当前文件存在 outdated 评论
- **THEN** 帮助页列出 `m` 处理模式、`r` 刷新键位与 `b`/`h` 选择 ref，diff 页页脚显示当前文件的评论计数与 `K outdated`

#### Scenario: 模式内处置键
- **WHEN** 模式打开时用户按 `}`、`x` 或 `d`
- **THEN** 分别执行切换到下一条 outdated 评论、resolve 或删除当前 outdated 评论，不触发普通模式的页面操作

#### Scenario: diff 页切换比较端
- **WHEN** 用户在 diff 页按 `s` 或 `t`
- **THEN** 打开对应端的 ref picker；确认选择后变更列表按新 ref 重载，或按 `Esc` 取消，均停留在文件树页面

#### Scenario: 未跟踪文件标题状态
- **WHEN** 用户打开未跟踪文件的 diff 页
- **THEN** 标题显示 `? <path>`，而非 `A <path>`

### Requirement: 键位重估后的跨页一致性
系统 SHALL 保证跨页面同类动作使用同一键位：选择 base/head ref 的 `b`/`h` 在 tree 与 diff 页均可用；全展开/全折叠在文件树与仓库树均使用 `Shift+↓`/`Shift+↑`；`i` 在 diff 页表示评论编辑、在 tree 页不再表示生成忽略配置（改为 `I`）；outdated 模式的上下一条使用 `}`/`{`，与 diff 页评论导航同义，不再占用 `s`/`S`/`Tab`；tree 页未审阅文件跳转使用 `n`/`N`，与 diff 页 `n`/`N` 的“下一个/上一个目标”语义一致，不再使用 `u`。

#### Scenario: 跨页键位一致
- **WHEN** 用户在 tree 页或 diff 页按 `b`/`h`，或在文件树/仓库树按 `Shift+↓`/`Shift+↑`
- **THEN** 同一动作在不同页面使用相同键位并产生对应效果

#### Scenario: 移除的旧键位不再触发动作
- **WHEN** 用户在 outdated 模式按 `s`、`S`、`Tab`，在 tree 页按 `u` 或 `i`
- **THEN** 这些键不再触发跳过、未审阅跳转或生成忽略配置（按普通页面键规则处理；`i` 在 tree 页无动作）
