# Spec Delta

## MODIFIED Requirements

### Requirement: 顶部区块快捷栏
系统 SHALL 把 ref 快捷按钮作为文件树页页面声明中的通用快捷动作组（见 `page-spec`）渲染于文件树页的单行 header：header 从左到右分为三块——页面信息（标题与统计）、快捷动作块、ref chips，块之间用分隔符隔开；header 下方为分隔线，然后才是页面主体。头部高度 MUST 在所有页面恒定，切换页面 MUST NOT 使分隔线或正文起点跳动。文件树页声明该动作组，其余页面 MUST NOT 声明 ref 快捷动作，因此 MUST NOT 显示快捷按钮块（但保留相同的 header 高度与 ref chips）；仓库选择页没有 refs，header 右侧只显示扫描目录概要，不显示快捷按钮块。终端宽度不足时 MUST 按以下顺序回退：快捷动作块从右到左逐个消失，然后整个快捷动作块消失，最后才省略左侧页面信息；ref chips MUST 保留到最后一刻，且任何阶段 MUST NOT 换行或破坏固定框架高度。

#### Scenario: 文件树页 header 含三块
- **WHEN** 用户位于文件树页
- **THEN** header 行依次包含左侧页面信息、ref 快捷动作块和 ref chips，分隔线与正文位于相同的屏幕行

#### Scenario: 其他页面不显示快捷按钮
- **WHEN** 用户在 diff、ref picker 或帮助页
- **THEN** header 不显示快捷按钮块，但 header 高度、分隔线位置与 ref chips 不变

#### Scenario: 仓库选择页不显示快捷按钮块
- **WHEN** 用户处在仓库选择页
- **THEN** header 右侧显示扫描目录概要，不显示 ref 快捷按钮，也不显示 ref chips，框架高度与其他页面一致

#### Scenario: 窄终端回退顺序
- **WHEN** 终端宽度逐步变窄
- **THEN** 快捷按钮先按从右到左的顺序丢失（最左的 `¹` 最后消失）；仍放不下时整个快捷按钮块隐藏；之后才截断左侧页面信息；ref chips 始终保留

#### Scenario: 窄终端不换行
- **WHEN** 终端宽度不足以显示 header 全部内容
- **THEN** 内容按回退顺序裁剪而不换行，页面总行数不变

### Requirement: 快捷项触发与激活态
系统 SHALL 把 ref 快捷项实现为文件树页页面声明中的快捷动作，因此只在文件树页响应数字键 `1`、`2`、`3` 与快捷按钮点击来应用对应快捷项；其他页面因未声明该动作组，MUST NOT 响应这些数字键或 header 快捷区域（ref picker 搜索输入态数字进入查询；帮助页数字用于滚动；diff 页数字保持原行为）。当前比较两端与某快捷项一致时，该按钮 MUST 以激活态（区别于普通按钮）显示；没有匹配时无激活态。

#### Scenario: 数字键切换范围
- **WHEN** 用户在文件树页按下 `1` 或 `2` 或 `3` 并完成输入（快捷按钮在 header 行）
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
