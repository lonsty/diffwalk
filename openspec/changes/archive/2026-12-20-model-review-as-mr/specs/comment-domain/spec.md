# Spec Delta

## ADDED Requirements

### Requirement: 评论锚定侧 blob hash
评论领域模型 MUST 包含评论锚定侧的 blob hash 字段，并在持久化 JSON 中保存与恢复；新侧评论（有 `new` 行号）的 blob hash MUST 对应目标侧文件，旧侧评论（只有 `old` 行号）的 MUST 对应基线/源端侧文件。缺少该字段的评论 MUST 视为锚定侧已变化并被判定为 outdated。

#### Scenario: 持久化并恢复 blob hash
- **WHEN** 一条带锚定侧 blob hash 的评论被序列化后重新加载
- **THEN** 评论恢复出的 blob hash 与保存前一致

#### Scenario: 缺少 blob hash 的评论为 outdated
- **WHEN** 加载一条没有锚定侧 blob hash 的评论
- **THEN** 该评论判定为 outdated

## MODIFIED Requirements

### Requirement: 评论领域逻辑不依赖终端界面
评论领域逻辑（评论模型与 JSON 字段、行锚点、评论 ID 校验与编号、三类型计数与格式化、outdated 推导、导出 Markdown 格式）MUST 由不依赖终端界面的领域包实现；其依赖图 MUST NOT 包含终端 UI 库（bubbletea、lipgloss、ansi）；`internal/ui` MUST 通过该领域包完成这些计算，MUST NOT 在 UI 包内保留重复的同类实现。outdated 推导 MUST 同时校验锚定行当前原文与评论保存的原文一致，以及锚定侧文件当前 blob hash 与评论记录的 blob hash 一致。

#### Scenario: 领域包依赖图不含 UI 库
- **WHEN** 检查评论领域包的导入依赖（含传递依赖）
- **THEN** 不包含 `github.com/charmbracelet/bubbletea`、`github.com/charmbracelet/lipgloss` 或 `github.com/charmbracelet/x/ansi`

#### Scenario: 锚定侧 blob 变化判定为 outdated
- **WHEN** 评论锚定行文本仍与保存的引用一致，但锚定侧文件当前 blob hash 与评论记录不同
- **THEN** outdated 推导把该评论标记为 outdated

#### Scenario: 界面行为不因下沉而改变
- **WHEN** 运行现有评论计数、outdated 模式、导出与持久化测试
- **THEN** 计数、状态推导、导出文本、持久化格式与既有行为完全一致
