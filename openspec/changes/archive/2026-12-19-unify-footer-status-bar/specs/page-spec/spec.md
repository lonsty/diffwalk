# Spec Delta

## MODIFIED Requirements

### Requirement: 声明驱动的页脚与悬停
系统 SHALL 从页面声明取得页脚 hint、tail 与上下文（模式/输入态）hint；上下文 hint MUST 与空闲 hint 使用同一键帽格式，并由当前页面声明根据页面状态给出（如 diff 页的 outdated 模式、预挂载态与确认态），框架 MUST NOT 在状态栏逻辑中硬编码特定页面的模式判断或长句文案。页面声明（或页面状态）提供的交互区 MUST 驱动鼠标悬停与点击命中（header 右侧块、header 快捷块、列表行），框架 MUST 使用同一份布局计算保证命中列与渲染列一致。页脚 hint MUST 是声明提供的已格式化文本（包含键帽加粗与说明暗色等样式），框架 MUST NOT 再对页脚提示统一套用暗色。哪些页面显示 ref chips（及其悬停/点击打开对应端 picker）MUST 由页面声明的能力决定，框架 MUST NOT 使用页面类型判断。瞬态输入（如可编辑快捷动作的内联输入）MUST 在失焦、切换页面、打开弹层或重置时统一清除。

#### Scenario: 页脚与悬停一致
- **WHEN** 页面渲染并移动鼠标或点击
- **THEN** 页脚内容与鼠标命中区域来自同一份声明与布局，点击命中与屏幕显示一致

#### Scenario: 提示由声明格式化
- **WHEN** 任一页面空闲或处于上下文态时渲染页脚
- **THEN** 键帽与说明的颜色/加粗由该页声明直接提供，框架只负责放入状态栏而不改变其样式；临时提示仍按框架优先级显示

#### Scenario: 上下文 hint 来自声明
- **WHEN** diff 页进入 outdated 模式或预挂载态
- **THEN** 状态栏的键帽式上下文提示由 diff 页声明提供，框架状态栏不包含针对 reattach/outdated 的专用分支

#### Scenario: 无 ref chips 的页面不响应 chips 悬停与点击
- **WHEN** 当前页面声明不显示 ref chips（如仓库选择页、Claude 会话页）
- **THEN** 标题栏悬停与点击不命中 ref chips，也不打开 ref picker

#### Scenario: 瞬态输入统一清除
- **WHEN** 可编辑快捷动作的输入打开后发生失焦按键、页面切换或点击其他区域
- **THEN** 输入状态被清除且不影响后续按键
