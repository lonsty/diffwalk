# Spec Delta

## MODIFIED Requirements

### Requirement: 顶部区块快捷栏
系统 SHALL 把 ref 快捷按钮作为文件树页页面声明中的通用快捷动作组（见 `page-spec`）渲染于文件树页的单行 header：header 从左到右分为三块——页面信息（标题、统计与 `[2-dot]`/`[3-dot]` 模式徽标，不带 `diffwalk` 品牌前缀）、快捷动作块、带快捷键键帽的 ref chips，块之间用分隔符隔开；header 下方为分隔线，然后才是页面主体。头部高度 MUST 在所有页面恒定，切换页面 MUST NOT 使分隔线或正文起点跳动。文件树页声明该动作组，其余页面 MUST NOT 声明 ref 快捷动作，因此 MUST NOT 显示快捷按钮块（但保留相同的 header 高度与 ref chips）；仓库选择页与 Claude 会话页没有 refs，header 右侧只显示扫描目录或仓库目录概要，不显示快捷按钮块。终端宽度不足时 MUST 按以下顺序回退：快捷动作块从右到左逐个消失，然后整个快捷动作块消失，最后才省略左侧页面信息；ref chips MUST 保留到最后一刻，且任何阶段 MUST NOT 换行或破坏固定框架高度。

#### Scenario: 文件树页 header 含三块
- **WHEN** 用户位于文件树页
- **THEN** header 行依次包含左侧页面信息（无 `diffwalk` 前缀，含 `[2-dot]`/`[3-dot]` 徽标）、ref 快捷动作块和带 `s`/`t` 键帽的 ref chips，分隔线与正文位于相同的屏幕行

#### Scenario: 其他页面不显示快捷按钮
- **WHEN** 用户在 diff、ref picker 或帮助页
- **THEN** header 不显示快捷按钮块，但 header 高度、分隔线位置与 ref chips 不变

#### Scenario: 仓库选择页不显示快捷按钮块
- **WHEN** 用户处在仓库选择页
- **THEN** header 右侧显示扫描目录概要，不显示 ref 快捷按钮，也不显示 ref chips，框架高度与其他页面一致

#### Scenario: 窄终端回退顺序
- **WHEN** 终端宽度逐步变窄
- **THEN** 快捷按钮先按从右到左的顺序丢失（最左的 `¹` 最后消失）；仍放不下时整个快捷按钮块隐藏；之后才截断左侧页面信息；ref chips 及其 `s`/`t` 键帽始终保留

#### Scenario: 窄终端不换行
- **WHEN** 终端宽度不足以显示 header 全部内容
- **THEN** 内容按回退顺序裁剪而不换行，页面总行数不变

### Requirement: 快捷项视觉风格
系统 SHALL 以低调的链接式按钮呈现快捷项：位于 header 右侧、ref chips 左边，与 ref chips 用分隔符隔开；上标数字键帽为中性白色加粗，标签使用次级暗色，按钮之间固定间隔；激活项标签仅以加粗白色提示（MUST NOT 加下划线），悬停项标签提亮为白色；MUST NOT 使用主题强调色（青色）、整块背景填充或边框。ref chips 名称 MUST 使用中性主体色而非主题强调色，chips 前的 `s`/`t` 快捷键键帽 MUST 与快捷项键帽同为中性加粗样式。所有宽度计算、裁剪与鼠标命中区间 MUST 以实际字符宽度为准，命中列区间 MUST 与渲染列一致。

#### Scenario: 键帽与标签样式
- **WHEN** 默认主题渲染 header
- **THEN** 快捷按钮块位于 ref chips 左侧并有分隔符，上标数字为白色加粗、标签为暗色，普通按钮无背景填充，不使用青色强调色；chips 前的 `s`/`t` 键帽为中性加粗，chip 名称使用主体色

#### Scenario: 激活项不加下划线
- **WHEN** 某个快捷项与当前比较范围一致
- **THEN** 该按钮标签以加粗白色显示，不加下划线、不加背景块

#### Scenario: 鼠标命中与渲染一致
- **WHEN** 用户点击某按钮渲染出的列区间
- **THEN** 触发该按钮；点击按钮之间的间隔不触发任何按钮

### Requirement: 快捷项设定后的 ref 展示
系统 SHALL 在通过快捷项设定两端后保持现有 ref chip 显示语义：源端设定为具体提交时 MUST 解析为该提交所属的当前分支并显示 `分支@短hash`（落后分支最新提交时带 `~N` 后缀）；目标端为 `HEAD` 时 MUST 解析为当前分支的最新提交并显示 `分支@短hash`（无 `~N` 后缀）；目标端为 working tree 时 MUST 显示 `working tree`。分离 HEAD 或无分支名时 MUST 显示提交短 hash 而非空分支。chips 名称 MUST 使用中性主体色，前方分别带 `s` 与 `t` 快捷键键帽，点击键帽或 chip 均打开对应端 picker。

#### Scenario: 最近 n 个提交的 chip 显示
- **WHEN** 用户选择 `³` 并输入 `3`，且当前分支为 `main`
- **THEN** 源端 chip 显示 `main@<HEAD~3 短hash> ~3`，目标端 chip 显示 `main@<HEAD 短hash>`（无 `~N`）

#### Scenario: 最近提交到工作区与基线的 chip 显示
- **WHEN** 用户选择 `²` 或 `¹`
- **THEN** `²` 源端 chip 显示 `当前分支@<短hash> ~1`、目标端为 `working tree`；`¹` 源端 chip 显示基线名、目标端为 `working tree`

#### Scenario: chip 前显示快捷键键帽
- **WHEN** 树页 header 渲染
- **THEN** 源端 chip 前显示 `s` 键帽、目标端 chip 前显示 `t` 键帽，点击键帽打开对应端 picker，与点击 chip 等效
