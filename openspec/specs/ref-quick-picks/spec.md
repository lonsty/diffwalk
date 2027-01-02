# ref-quick-picks Specification

## Purpose

为所有单仓库页面提供一条统一的顶部快捷栏（点击或上标数字键），让用户无需打开 ref picker 就能一键切换默认基线、`HEAD~1` 到工作区与最近 n 个提交；快捷栏固定在顶部区块中，切换页面不跳动，并正确处理可用性、激活态与 `n` 输入。

## Requirements

### Requirement: 顶部区块快捷栏
系统 SHALL 把 ref 快捷按钮作为文件树页页面声明中的通用快捷动作组（见 `page-spec`）渲染于文件树页的单行 header：header 从左到右分为三块——页面信息（标题、统计与 `[2-dot]`/`[3-dot]` 模式徽标，不带 `diffwalk` 品牌前缀）、快捷动作块、带快捷键键帽的 ref chips，块之间用分隔符隔开；header 下方为分隔线，然后才是页面主体。头部高度 MUST 在所有页面恒定，切换页面 MUST NOT 使分隔线或正文起点跳动。文件树页声明该动作组，其余页面 MUST NOT 声明 ref 快捷动作，因此 MUST NOT 显示快捷按钮块（但保留相同的 header 高度与 ref chips）；仓库选择页与 Claude 会话页没有 refs，header 右侧只显示扫描目录或仓库目录概要，不显示快捷按钮块。终端宽度不足时 MUST 按以下顺序回退：快捷动作块从右到左逐个消失，然后整个快捷动作块消失，最后才省略左侧页面信息；ref chips MUST 保留到最后一刻，且任何阶段 MUST NOT 换行或破坏固定框架高度。

#### Scenario: 文件树页 header 含三块
- **WHEN** 用户位于文件树页
- **THEN** header 行依次包含左侧页面信息（无 `diffwalk` 前缀，含 `[2-dot]`/`[3-dot]` 徽标）、ref 快捷动作块和带 `b`/`h` 键帽的 ref chips，分隔线与正文位于相同的屏幕行

#### Scenario: 其他页面不显示快捷按钮
- **WHEN** 用户在 diff、ref picker 或帮助页
- **THEN** header 不显示快捷按钮块，但 header 高度、分隔线位置与 ref chips 不变

#### Scenario: 仓库选择页不显示快捷按钮块
- **WHEN** 用户处在仓库选择页
- **THEN** header 右侧显示扫描目录概要，不显示 ref 快捷按钮，也不显示 ref chips，框架高度与其他页面一致

#### Scenario: 窄终端回退顺序
- **WHEN** 终端宽度逐步变窄
- **THEN** 快捷按钮先按从右到左的顺序丢失（最左的 `¹` 最后消失）；仍放不下时整个快捷按钮块隐藏；之后才截断左侧页面信息；ref chips 及其 `b`/`h` 键帽始终保留

#### Scenario: 窄终端不换行
- **WHEN** 终端宽度不足以显示 header 全部内容
- **THEN** 内容按回退顺序裁剪而不换行，页面总行数不变

### Requirement: 快捷项集合与可用性
系统 SHALL 提供两个快捷按钮，键位固定为上标数字：`¹` 默认基线（按现有自动识别顺序确定）到 working tree、`²` 最近 `n` 个提交（`HEAD~n..HEAD`，`n` 默认为 1）。当默认基线不存在时 `¹` MUST NOT 显示；当请求的 `HEAD~n` 不在历史中时 `²` MUST 不携带可应用的 base（可隐藏或保留输入入口以便输入其他 n）。若快捷项解析出的两端 ref 与已显示项完全相同，则该重复项 MUST 隐藏；键位 MUST 保持固定，不因前面某项隐藏而整体左移重编号。快捷项可用性与激活态刷新 MUST 复用一次加载变更列表时取得的 HEAD 快照（HEAD 哈希、短哈希、当前分支与提交总数），MUST NOT 为取得 HEAD 信息重复启动 git 进程。

#### Scenario: 正常仓库显示三项
- **WHEN** 仓库有足够历史且存在默认基线
- **THEN** 快捷栏依次显示 `¹` 基线名、`² last 1`（不再有 `³` 按钮）

#### Scenario: 历史不足时隐藏
- **WHEN** 仓库只有 1 个提交
- **THEN** `²` 不显示，只剩其余可用项（如 `¹`）

#### Scenario: 没有默认基线时隐藏相对基线项
- **WHEN** 仓库没有远端也没有 `main`/`master` 本地分支
- **THEN** `¹` 不显示，`²` 仍按历史显示

#### Scenario: 重复组合隐藏
- **WHEN** 两个快捷项解析出的两端 ref 完全相同
- **THEN** 只显示一次该组合，键位编号不变

#### Scenario: 刷新快捷项不重复查询 HEAD
- **WHEN** 变更列表加载完成并刷新快捷项
- **THEN** HEAD 哈希、短哈希、当前分支与提交总数从一次快照取得，快捷项结果与逐项查询时一致

#### Scenario: 移除 HEAD~1→wt 快捷项
- **WHEN** 仓库有足够历史且存在默认基线
- **THEN** 快捷栏中不显示 `HEAD~1→wt` 按钮，也不响应数字键 `3`

### Requirement: 最近 n 个提交的输入
系统 SHALL 让 `²` 按钮接受 `n` 参数：默认 `n` 为 1；单击 `²` 或按 `2` 进入输入态时 MUST 显示当前值并以选中背景整块高亮该值（MUST NOT 在值后插入 `▏` 追加光标），首个数字键 MUST 覆盖当前值，后续数字键追加（限制长度）；退格删除，清空后显示弱化的默认值 1；`Enter` 应用 `HEAD~n..HEAD` 并重新加载，`Esc` 取消并保持原比较范围。输入态下其他数字键 MUST 进入输入值而非触发其他快捷键。`n` 超出历史长度或无法解析时 MUST 给出可见提示且 MUST NOT 改变比较范围或重载。双击 `²` MUST 直接应用当前值（`last 3` 应用 `HEAD~3..HEAD`），不进入输入态。应用后标签显示 `last <n>`，下次再打开输入以当前 `n` 为默认值。

#### Scenario: 输入 n 并应用
- **WHEN** 用户在快捷栏按下 `2`，输入 `4` 并回车
- **THEN** base 设为 `HEAD~4`（解析为当前分支 + 该提交）、head 设为 `HEAD`（规范化为当前分支引用），变更列表重新加载，按钮显示 `last 4`

#### Scenario: 进入输入态显示选中值并覆盖输入
- **WHEN** 当前 `last 3`，用户单击 `²` 或按 `2` 进入输入态后按下数字 `5`
- **THEN** 进入输入态时 `3` 带选中背景整块高亮且无 `▏`；按 `5` 后显示 `5`（覆盖而非 `35`）；再按 `2` 显示 `52`

#### Scenario: 退格与清空占位
- **WHEN** 输入态中用户按退格清空已输入数字
- **THEN** 显示弱化的默认值 `1`，回车按默认值 1 应用

#### Scenario: 双击直接应用当前值
- **WHEN** 用户双击 `²` 按钮（标签形如 `last 3`）
- **THEN** 直接应用 `HEAD~3..HEAD` 并重载，不进入输入态

#### Scenario: Esc 取消
- **WHEN** 用户在输入态按 `Esc`
- **THEN** 输入态关闭，base 与 head 保持不变

#### Scenario: 空回车使用默认 1
- **WHEN** 用户在输入态未输入数字直接回车
- **THEN** 应用 `HEAD~1..HEAD`

#### Scenario: 超出历史长度
- **WHEN** 用户输入大于仓库提交数的 `n` 并回车
- **THEN** 界面给出可见提示，比较范围不变且不重载

### Requirement: 快捷项触发与激活态
系统 SHALL 把 ref 快捷项实现为文件树页页面声明中的快捷动作，因此只在文件树页响应数字键 `1`、`2` 与快捷按钮点击来应用对应快捷项；其他页面因未声明该动作组，MUST NOT 响应这些数字键或 header 快捷区域（ref picker 搜索输入态数字进入查询；帮助页数字用于滚动；diff 页数字保持原行为）。当前比较两端与某快捷项一致时，该按钮 MUST 以激活态（区别于普通按钮）显示；没有匹配时无激活态。

#### Scenario: 数字键切换范围
- **WHEN** 用户在文件树页按下 `1` 或 `2` 并完成输入（快捷按钮在 header 行）
- **THEN** 两端被设为对应组合，变更列表按新范围重新加载

#### Scenario: 点击快捷按钮
- **WHEN** 用户点击快捷栏上的某个按钮
- **THEN** 与按对应数字键相同的效果

#### Scenario: 非树页不响应快捷项
- **WHEN** 用户在 diff 页、ref picker 页或帮助页按下数字键或点击 header 对应区域
- **THEN** 比较范围不变且不重载，沿用该页面原有数字键行为

#### Scenario: 激活态显示
- **WHEN** 当前比较范围与某个快捷项完全相同
- **THEN** 该按钮标签以激活态样式显示，其他按钮为普通样式

### Requirement: 快捷项视觉风格
系统 SHALL 以低调的链接式按钮呈现快捷项：位于 header 右侧、ref chips 左边，与 ref chips 用分隔符隔开；上标数字键帽为中性白色加粗，标签使用次级暗色，按钮之间固定间隔；激活项标签仅以加粗白色提示（MUST NOT 加下划线），悬停项标签提亮为白色；MUST NOT 使用主题强调色（青色）、整块背景填充或边框。ref chips 名称 MUST 使用中性主体色而非主题强调色，chips 前的 `b`/`h` 快捷键键帽 MUST 与快捷项键帽同为中性加粗样式。所有宽度计算、裁剪与鼠标命中区间 MUST 以实际字符宽度为准，命中列区间 MUST 与渲染列一致。

#### Scenario: 键帽与标签样式
- **WHEN** 默认主题渲染 header
- **THEN** 快捷按钮块位于 ref chips 左侧并有分隔符，上标数字为白色加粗、标签为暗色，普通按钮无背景填充，不使用青色强调色；chips 前的 `b`/`h` 键帽为中性加粗，chip 名称使用主体色

#### Scenario: 激活项不加下划线
- **WHEN** 某个快捷项与当前比较范围一致
- **THEN** 该按钮标签以加粗白色显示，不加下划线、不加背景块

#### Scenario: 鼠标命中与渲染一致
- **WHEN** 用户点击某按钮渲染出的列区间
- **THEN** 触发该按钮；点击按钮之间的间隔不触发任何按钮

### Requirement: 快捷项设定后的 ref 展示
系统 SHALL 在通过快捷项设定两端后保持 ref chip 显示语义：`²` 的 base 为固定提交、head 为当前分支时，范围身份为同分支 commit range（`..` 分隔），base chip 将 `分支@短hash ⇣N` 写在 `‹›` 内，head chip 为 `‹分支› 󰉋`；`¹` head 为 working tree 时显示 `‹分支› 󰉋`（`DIFFWALK_ICONS=0` 为 `wt`）。分离 HEAD 或无分支名时 MUST 在 `‹›` 内显示提交短 hash 或 `detached`（head 为工作区时带 `󰉋`）。chips 名称 MUST 使用中性主体色，前方分别带 `b` 与 `h` 快捷键键帽，点击键帽、chip 主体或后缀均打开对应端 picker。

#### Scenario: 最近 n 个提交的 chip 显示
- **WHEN** 用户选择 `²` 并输入 `3`，且当前分支为 `main`、工作区干净
- **THEN** chip 为 `b ‹main@<HEAD~3 短hash>⇣3› .. h ‹main›`（`..` 同分支 range）

#### Scenario: 最近 n 个提交且工作区不干净
- **WHEN** 用户选择 `²` 并输入 `1`，当前分支为 `main`，工作区有未提交改动
- **THEN** base chip 显示 `main@<HEAD~1 短hash>⇣1`，head chip 显示 `main`，head chip 后带 `󰉋` 后缀

#### Scenario: 最近提交到工作区与基线的 chip 显示
- **WHEN** 用户选择 `¹`
- **THEN** base chip 显示基线名，head chip 显示 `<分支名>› 󰉋`（无分支时 `‹detached› 󰉋`），分隔符为 `...`（不同分支 MR）或 `..`（同分支范围）

#### Scenario: chip 前显示快捷键键帽
- **WHEN** 树页 header 渲染
- **THEN** base chip 前显示 `b` 键帽、head chip 前显示 `h` 键帽，点击键帽打开对应端 picker，与点击 chip 等效

### Requirement: 快捷栏文档与帮助
系统 SHALL 在帮助页、`diffwalk help keys` 输出与 README 中说明共享顶部快捷栏、上标数字键 `1`–`2`、`²` 的 `n` 输入方式（含编辑态覆盖输入与双击直接应用）。

#### Scenario: 帮助页列出快捷键
- **WHEN** 用户打开帮助页查看 tree 键位
- **THEN** 帮助内容说明 `¹ ²` header 快捷按钮及 `²` 的 n 输入、双击

#### Scenario: 命令行帮助与 README 一致
- **WHEN** 用户运行 `diffwalk help keys` 或阅读 README 的键位表
- **THEN** 文档包含共享快捷栏、两个数字键及 `n` 输入/双击的说明

### Requirement: 快捷项刷新避免重复解析 ref

ref 快捷栏刷新 SHALL 复用一次解析得到的 commit 结果完成去重、`Resolved` 元数据与 active 判定，MUST NOT 对同一个 ref 在单次刷新内重复执行 `rev-parse` 或等价解析命令。刷新得到的快捷项集合、顺序、标签与 active 标记 MUST 与一次性解析的结果一致。

#### Scenario: 单次刷新不重复解析同一 ref
- **WHEN** 变更列表重新加载触发一次 ref 快捷栏刷新
- **THEN** 对 base/head 与每个快捷项的 ref 只解析一次（或批量解析），不出现逐项重复的 `rev-parse` 进程

#### Scenario: 结果保持一致
- **WHEN** 快捷栏刷新后比较 active 标记、标签与顺序
- **THEN** 与原有逐项解析实现的结果完全一致，历史过短的 last n 项仍被隐藏
