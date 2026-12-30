# Spec Delta

## ADDED Requirements

### Requirement: 文本输入支持行内光标编辑
所有页面文本输入（文件树路径过滤、diff 搜索、ref picker 分支搜索、仓库选择过滤、Claude 会话过滤与帮助页搜索）MUST 共享单行行编辑语义：`←`/`→`（及 `Ctrl+B`/`Ctrl+F`）按 rune 移动光标，`Home`/`End`（及 `Ctrl+A`/`Ctrl+E`）到行首/行尾，`Ctrl+←`/`Ctrl+→`（及 `Alt+B`/`Alt+F`）按词移动；可打印字符（含粘贴的多 rune）MUST 插入在光标处而不是只追加到末尾；`Backspace` MUST 删除光标前一个 rune，`Delete`/`Ctrl+D` 删除光标处 rune，`Ctrl+W`/`Alt+Backspace` 删除光标前一个词，`Ctrl+U` 删除到行首；每次内容变化 MUST 立即触发该页原有的过滤/搜索刷新，`Enter` 保留查询并退出输入态、`Esc` 清空并退出输入态的行为 MUST 不变。输入态中这些编辑键 MUST 被输入框消费而 MUST NOT 触发页面快捷键。

#### Scenario: 行中插入与删除
- **WHEN** 树路径过滤中已输入 `alpha/beta`，用户按 `←` 三次后输入 `X`，再按 `Delete`
- **THEN** 查询文本变为 `alpha/bXeta`，树行按新查询过滤；再次 `Delete` 删除光标处字符并刷新

#### Scenario: 词删除与行首清除
- **WHEN** 任意搜索框内容为 `foo bar baz`，光标在末尾时按 `Ctrl+W`，随后按 `Ctrl+U`
- **THEN** 第一次变为 `foo bar ` 并刷新过滤；第二次变为空并通过该页原有逻辑恢复未过滤结果

#### Scenario: Enter 与 Esc 语义保持
- **WHEN** 输入中按 `Enter`，或按 `Esc`
- **THEN** `Enter` 保留查询文本并退出输入态；`Esc` 清空查询、退出输入态并恢复该页原有清除行为

### Requirement: 文本输入编辑键文档化
键位单一来源表 MUST 新增一条输入编辑说明条目（`input-edit`），列出移动、删除与保留/清除键，并 MUST 同步出现在帮助页、`--help` 与 README 键位块；该条目 MUST NOT 占用页面空闲页脚宽度。

#### Scenario: 文档生成同步
- **WHEN** 运行键位文档一致性测试并查看帮助页与 `--help`
- **THEN** 帮助页、`--help` 与 README 均包含输入编辑键说明行，页面默认页脚字节不变
