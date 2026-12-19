# Spec Delta

## ADDED Requirements

### Requirement: 模态优先级统一解析
界面模态的优先级（确认态、评论编辑器、outdated 处理模式、帮助覆盖层、header 内联输入）MUST 由单一解析入口给出，按键分发、鼠标分发与提示条件 MUST 复用该入口，MUST NOT 在多个分发点各自重复书写同一组模态判断。既有优先级顺序 MUST 保持不变：评论编辑器高于确认态、outdated 模式、帮助覆盖层与 header 输入（编辑器打开时不会同时存在确认态）；确认提示高于 outdated 模式、帮助覆盖层与页面快捷键；outdated 模式高于帮助覆盖层与页面快捷键；帮助覆盖层高于 header 内联输入与页面快捷键；header 内联输入未消费的键 MUST 模糊后继续下传给页面。鼠标事件在编辑器打开或 outdated 模式激活时 MUST 只交给对应模态处理，不触达 header 与页面。

#### Scenario: 按键按单一优先级分发
- **WHEN** 同时满足多个模态条件（例如确认态与 outdated 模式同时置位）并按下普通键
- **THEN** 按键只进入优先级最高的模态处理路径，其余模态与页面快捷键都不响应

#### Scenario: 鼠标模态与按键模态一致
- **WHEN** 编辑器打开或 outdated 模式激活时产生点击、滚轮或悬停事件
- **THEN** 鼠标事件只交给该模态处理，不触发 header 快捷按钮或页面行交互

#### Scenario: 行为保持不变
- **WHEN** 运行确认态、编辑器、outdated、搜索、帮助与 header 输入相关的全部测试
- **THEN** 键位响应、鼠标响应与提示内容与重构前一致
