# Spec Delta

## ADDED Requirements

### Requirement: 评论编辑器支持 Ctrl+O 外部编辑器
根评论与回复内联编辑器 SHALL 在输入 `Ctrl+O` 时把当前缓冲文本写入 0600 权限临时文件并按 `$VISUAL` 优先于 `$EDITOR` 的命令（shell 风格引号切分，首 token 为程序，其余为参数）追加文件路径后通过释放终端的方式运行外部编辑器；外部编辑器退出后 MUST 重新发送增强键盘启用序列以恢复 Shift+Enter/Ctrl+Shift+Z 报告。外部编辑器退出后 MUST 读回文件、规范化换行并去控制字符：文本与当前缓冲不同时 MUST 作为一次可撤销编辑写入缓冲（`Ctrl+Z` 一次整体回退，撤销栈保留、重做栈清空），光标置于末尾并提示 `updated from editor`；文本未变时 MUST 提示 `no changes from editor` 且不新增撤销步；启动或读回失败时 MUST 提示 `editor failed: <err>` 并保留原文本；外部编辑结束后临时文件 MUST 删除。`$VISUAL` 与 `$EDITOR` 均为空时 MUST 不创建临时文件并在状态栏提示 `set VISUAL or EDITOR to open an external editor`。外部编辑器运行期间与返回后编辑器 MUST 保持打开及原模式（含回复历史与标题信息），运行期间到达的按键 MUST 被丢弃，确认态（discard/quit）下 `Ctrl+O` MUST 被消费且保持确认提示；键位单一来源表 MUST 新增 `editor-external`（`Ctrl+O`）并同步帮助页、`--help` 与 README。

#### Scenario: 外部编辑后回填且可撤销
- **WHEN** 用户在内联编辑器输入草稿后按 `Ctrl+O`，`$EDITOR` 把临时文件改写为 `longer body` 并正常退出
- **THEN** 编辑器缓冲变为 `longer body`，状态栏提示 `updated from editor`，临时文件已删除；一次 `Ctrl+Z` 恢复原草稿，按 `Enter` 则保存 `longer body`

#### Scenario: 未设置编辑器与环境选择
- **WHEN** `$VISUAL` 与 `$EDITOR` 都未设置时按 `Ctrl+O`，或 `$VISUAL="code --wait"` 时按 `Ctrl+O`
- **THEN** 前者提示 `set VISUAL or EDITOR to open an external editor` 且缓冲不变；后者以 `code --wait <tmpfile>` 启动并优先于 `$EDITOR`

#### Scenario: 无改动与失败保留原文本
- **WHEN** 外部编辑器未修改文件，或外部命令返回非零退出码
- **THEN** 前者提示 `no changes from editor` 且不产生撤销步；后者提示 `editor failed: <err>` 且缓冲内容不变
