## MODIFIED Requirements

### Requirement: 顶部 ref chip 显示语义
系统 SHALL 在单仓库页面的标题栏右侧显示base 与 head 两个 ref chip，并让用户可以直观判断该端指向分支最新提交、某个相对位置的历史提交，还是工作区：仅指向分支时 MUST 只显示分支名（代表该分支最新提交）；指向的提交就是该分支最新提交时 MUST 同样只显示分支名（不显示 `@hash` 与 `~N`）；指向更早的历史提交时 MUST 显示 `branch@short ~N` 形式（`~N` 为落后该分支最新提交的提交数）；head 默认为工作区时 MUST 显示 `working tree`；head 指向当前检出分支最新提交且工作区不干净（有暂存、未暂存或未跟踪改动）时 MUST 显示 `branch@short` 以提示改动不在比较范围内，工作区干净时 MUST 省略 hash。点击 chip 仍 MUST 打开对应端的选择器。chips 名称 MUST 使用中性主体色，chips 前方 MUST 分别带有 `b` 与 `h` 快捷键键帽显示可交互入口。

#### Scenario: base 为分支最新提交
- **WHEN** base 选择 `origin/main` 且未固定到历史提交
- **THEN** chip 显示 `origin/main`，不显示 commit hash 或相对位置后缀

#### Scenario: 固定到分支最新提交
- **WHEN** base 选择 `main` 的当前最新提交（无论来自 picker 提交行还是快捷项 `HEAD`）
- **THEN** chip 显示 `main`，不显示 `@hash`、不显示 `~N`，且该端规范化为分支引用（不固定到具体提交）

#### Scenario: head 最新且工作区不干净
- **WHEN** head 指向当前检出分支最新提交且工作区有未提交或未跟踪改动
- **THEN** chip 显示 `branch@short`（不带 `~N`）

#### Scenario: head 最新且工作区干净
- **WHEN** head 指向当前检出分支最新提交且工作区干净
- **THEN** chip 显示 `branch`（不带 `@hash`）

#### Scenario: 固定到历史提交
- **WHEN** base 固定到 `main` 上比最新提交落后 2 个提交的 `d02eb61`
- **THEN** chip 显示 `main@d02eb61 ~2`

#### Scenario: head 为工作区
- **WHEN** head保持默认的未提交工作区
- **THEN** chip 显示 `working tree`

### Requirement: Header 信息层次与 ref chips
系统 SHALL 使 header 左侧页面信息以页面上下文开头（标题、统计、模式徽标），MUST NOT 再以应用名 `diffwalk` 作为前缀；统计数量 MUST 使用中性/次级样式，比较模式 MUST 以方括号徽标（`[2-dot]` / `[3-dot]`）显示。文件树页标题统计 MUST 包含范围评论汇总（`N comments (X open, Y resolved, Z outdated)`，为零的类型省略，范围无评论时省略该段），并保留既有文件数/已审阅数与低关注隐藏/展开数量。文件树页在存在被过滤的低关注文件时 MUST 显示隐藏数量（`N hidden`），展开低关注文件后 MUST 显示低关注数量。单仓库页面右侧的 ref chips MUST 为 `b ‹base› .. h ‹head›`（three-dot 模式用 `...` 分隔），各自前方带可点击的快捷键键帽，键帽与 chip 均可点击打开对应端的 ref picker，且鼠标命中区间 MUST 与渲染列一致；chip 名称 MUST 使用中性主体色而非主题强调色。仓库选择页标题栏右侧 MUST 显示扫描目录概要而 MUST NOT 显示 ref chip；Claude 会话页 MUST 显示当前仓库目录概要而 MUST NOT 显示 ref chip。标题因终端宽度不足而需要裁剪时 MUST 优先省略或截断次级统计与详情段；只要左侧可用列仍足以容纳页面上下文与尾部的比较模式徽标，徽标 MUST 完整保留且 MUST NOT 被从右边缘截掉（极窄宽度下页面上下文与徽标本身放不下时回退为仅保留页面上下文）。标题中的计数名词 MUST 按普通英语单复数显示：数量为 1 时为 `1 file`、`1 repo`、`1 session`，大于 1 或为 0 时使用复数（评论计数沿用既有 `comment`/`comments` 规则）。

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
