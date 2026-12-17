# Spec Delta

## MODIFIED Requirements

### Requirement: 快捷项集合与可用性
系统 SHALL 提供固定三项快捷按钮，键位固定为上标数字：`¹` 默认基线（按现有自动识别顺序确定）到 working tree、`²` `HEAD~1` 到 working tree、`³` 最近 `n` 个提交（`HEAD~n..HEAD`，`n` 默认为 1）。当默认基线不存在时 `¹` MUST NOT 显示；当历史中不存在 `HEAD~1` 时 `²` MUST NOT 显示；当请求的 `HEAD~n` 不在历史中时 `³` MUST 不携带可应用的源端（可隐藏或保留输入入口以便输入其他 n）。若快捷项解析出的两端 ref 与已显示项完全相同，则该重复项 MUST 隐藏；键位 MUST 保持固定，不因前面某项隐藏而整体左移重编号。快捷项可用性与激活态刷新 MUST 复用一次加载变更列表时取得的 HEAD 快照（HEAD 哈希、短哈希、当前分支与提交总数），MUST NOT 为取得 HEAD 信息重复启动 git 进程。

#### Scenario: 正常仓库显示三项
- **WHEN** 仓库有足够历史且存在默认基线
- **THEN** 快捷栏依次显示 `¹` 基线名、`² HEAD~1→wt`、`³ last 1`

#### Scenario: 历史不足时隐藏
- **WHEN** 仓库只有 1 个提交
- **THEN** `²` 不显示，其余可用项仍显示

#### Scenario: 没有默认基线时隐藏相对基线项
- **WHEN** 仓库没有远端也没有 `main`/`master` 本地分支
- **THEN** `¹` 不显示，`²` 与 `³` 仍按历史显示

#### Scenario: 重复组合隐藏
- **WHEN** 默认基线与某个 `HEAD~N` 项解析出的两端 ref 完全相同
- **THEN** 只显示一次该组合，其余键位编号不变

#### Scenario: 刷新快捷项不重复查询 HEAD
- **WHEN** 变更列表加载完成并刷新快捷项
- **THEN** HEAD 哈希、短哈希、当前分支与提交总数从一次快照取得，快捷项结果与逐项查询时一致
