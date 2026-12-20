## ADDED Requirements

### Requirement: ref picker 窄终端列宽不为负
ref picker 在任意终端宽度下 MUST 计算非负的左右列宽：左列宽度 MUST NOT 超过 `max(0, width-3)`，右列宽度 MUST NOT 小于 0；当终端窄到无法容纳两列并排时 MUST 仍能渲染而不 panic、不换行破坏框架高度。

#### Scenario: 极窄终端渲染 ref picker
- **WHEN** 终端宽度小于 25 列且用户打开 ref picker（提交列为空或非空）
- **THEN** 页面正常渲染，视图行数等于终端高度，不 panic

### Requirement: 仓库选择页初始扫描显示扫描状态
仓库选择页启动时的初始仓库扫描 MUST 与手动重扫（`r`）一样处于加载状态：扫描期间页脚状态栏显示 `scanning repositories…`，正文 MUST NOT 提前显示 `no repositories found` 空态；扫描完成后按结果展示仓库树或空态。

#### Scenario: 启动扫描期间
- **WHEN** 启动时 `Init` 发出初始扫描命令而扫描尚未返回
- **THEN** `rps.loading` 为真，页脚显示 `scanning repositories…`，正文不显示空态

#### Scenario: 扫描完成
- **WHEN** 初始扫描完成并返回仓库或空结果
- **THEN** `loading` 复位，按结果展示仓库树或无仓库说明
