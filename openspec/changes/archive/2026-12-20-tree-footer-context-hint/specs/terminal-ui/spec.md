## ADDED Requirements

### Requirement: 文件树页脚提示跟随光标行上下文
文件树页空闲状态页脚中的 `Space` 键帽描述 MUST 跟随光标所在行类型：光标位于文件行时显示 `Space reviewed`，位于目录行时显示 `Space fold`。光标无效或树为空时 MUST 回退为 `Space reviewed`。该切换 MUST 仅改变提示文案，MUST NOT 改变键位或行为（目录行 `Space` 仍折叠/展开目录，文件行仍切换已审阅标记），也 MUST NOT 改变过滤输入态、header 输入态与状态反馈对页脚提示的现有优先级。

#### Scenario: 文件行提示 reviewed
- **WHEN** 文件树页光标位于文件行且无输入态
- **THEN** 页脚 `Space` 键帽后显示 `reviewed`

#### Scenario: 目录行提示 fold
- **WHEN** 文件树页光标位于目录行且无输入态
- **THEN** 页脚 `Space` 键帽后显示 `fold`，按 `Space` 仍折叠或展开该目录且不改变任何文件的已审阅标记

#### Scenario: 空树回退
- **WHEN** 树为空或光标无效
- **THEN** 页脚 `Space` 键帽后显示 `reviewed`，不崩溃
