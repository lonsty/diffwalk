# Spec Delta

## MODIFIED Requirements

### Requirement: 统一页面框架
系统 SHALL 用同一个框架组装所有页面（文件树、diff、ref picker、claude sessions、help、仓库选择）的 header、分隔线、主体与页脚，使页面切换时框架高度、header 与各分隔线所在行恒定不变。每个页面 MUST 通过页面声明（见 `page-spec`）提供自己的左侧页面信息、右侧固定块、快捷动作组与页脚文案；header MUST 为单行三块布局：页面信息、快捷动作块（仅声明了动作的页面）、右侧块（单仓库页面为 ref chips，仓库选择页为扫描目录概要），header 下方为分隔线、再为正文。正文起点 MUST 固定在该 header 与分隔线之后。每个页面的主体 MUST 被裁剪到固定行数，每一行 MUST 被裁剪到不超过终端宽度；带选中或悬停背景的行 MUST 补齐到终端宽度使高亮铺满整行。单仓库页面的标题栏右侧 MUST 显示源端与目标端两个 ref chip；仓库选择页面尚未选定仓库，标题栏右侧 MUST 显示扫描目录概要而 MUST NOT 显示 ref chip。

#### Scenario: 页面切换框架不跳动
- **WHEN** 用户从文件树进入 diff 页面再返回，或打开 ref picker、帮助页
- **THEN** header、两条分隔线与页脚位于相同的屏幕行，主体高度不变

#### Scenario: 快捷按钮并入公共 header
- **WHEN** 文件树页渲染
- **THEN** header 单行依次显示页面信息、快捷按钮块与 ref chips，正文从分隔线之后开始，鼠标坐标映射与正文起点一致

#### Scenario: 其他页面 header 无快捷按钮
- **WHEN** diff、ref picker、帮助页或仓库选择页渲染
- **THEN** header 不显示快捷按钮块，高度与其他页面一致

#### Scenario: 页面 chrome 来自页面声明
- **WHEN** 任一页面渲染
- **THEN** 左侧页面信息、右侧块、快捷动作块（如有）与页脚提示/尾部信息来自该页面的声明

#### Scenario: 长行不溢出
- **WHEN** 某主体的行内容宽度超过终端宽度
- **THEN** 该行被截断到终端宽度，不换行也不破坏框架
