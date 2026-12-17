# page-spec Specification

## Purpose

定义通用的页面声明模型：每个页面集中声明自己的 header、footer 与快捷动作，框架统一负责渲染、窄屏回退、事件分派与瞬态输入重置，使新增页面或给页面添加交互只需修改该页面的声明。

## Requirements

### Requirement: 页面声明模型
系统 SHALL 为每个页面（文件树、diff、ref picker、claude sessions、仓库选择、帮助）定义一份页面声明，声明内容 MUST 包含：左侧标题生成、右侧固定块生成、快捷动作组（可为空）、页脚提示（hint）生成以及页脚尾部信息（tail）生成。框架渲染与事件分派 MUST 统一从当前页面的声明取值；新增页面或修改某页的 header/footer/快捷键 MUST 只需修改该页声明。当前页面切换时框架 MUST 使用新页面的声明，不再在框架代码中按页面类型硬编码标题或快捷键分支。

#### Scenario: 各页面从声明渲染 chrome
- **WHEN** 用户切换到文件树、diff、ref picker、claude sessions、仓库选择或帮助页
- **THEN** header 左侧标题、右侧块、footer hint 与 tail 均来自该页声明，且与现有文案一致

#### Scenario: 声明不含页面特判
- **WHEN** 检查框架的 header/footer 组装逻辑
- **THEN** 标题与右侧块由页面声明提供，框架不按页面类型编写标题或动作分支

### Requirement: 通用快捷动作组
系统 SHALL 允许每个页面声明一组快捷动作，每个动作 MUST 定义固定键、显示标签、激活判断与执行效果（可带可编辑的内联参数）。快捷按钮块 MUST 按当前页面的动作组渲染于 header 内、页面信息与右侧块之间，并用分隔符隔开。当前未声明动作的页面 MUST NOT 显示快捷按钮块且 MUST NOT 响应数字键或 header 快捷区域的点击。动作键位 MUST 固定，不因某项隐藏或去重而整体重编号。

#### Scenario: tree 声明并响应 ref 快捷动作
- **WHEN** 用户位于文件树页并按下动作键或点击按钮
- **THEN** 触发 tree 声明的对应 ref 快捷动作

#### Scenario: 无动作声明的页面
- **WHEN** 用户位于 diff、ref picker、仓库选择等未声明快捷动作的页面
- **THEN** header 不显示快捷按钮块，数字键与 header 快捷区域不触发任何快捷动作

#### Scenario: 动作组可扩展
- **WHEN** 给某页面声明增加一个快捷动作（含标签、键位与执行函数）
- **THEN** 该动作出现在该页 header 并可通过键位或点击触发，无需修改框架代码

### Requirement: 声明驱动的页脚与悬停
系统 SHALL 从页面声明取得页脚 hint 与 tail；页面声明（或页面状态）提供的交互区 MUST 驱动鼠标悬停与点击命中（header 右侧块、header 快捷块、列表行），框架 MUST 使用同一份布局计算保证命中列与渲染列一致。瞬态输入（如可编辑快捷动作的内联输入）MUST 在失焦、切换页面、打开弹层或重置时统一清除。

#### Scenario: 页脚与悬停一致
- **WHEN** 页面渲染并移动鼠标或点击
- **THEN** 页脚内容与鼠标命中区域来自同一份声明与布局，点击命中与屏幕显示一致

#### Scenario: 瞬态输入统一清除
- **WHEN** 可编辑快捷动作的输入打开后发生失焦按键、页面切换或点击其他区域
- **THEN** 输入状态被清除且不影响后续按键
