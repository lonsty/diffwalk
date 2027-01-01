# Spec Delta

## ADDED Requirements

### Requirement: 文件树页支持忽略空白视图

文件树页 SHALL 支持 `W` 键切换忽略空白视图（与 diff 页 `w` 共享同一模型状态并触发同样的变更列表 reload）；开启时树页标题 MUST 追加 `[ignore-ws]` badge，footer hint MUST 含 `W` 的 whitespace 提示，且当仅空白改动的文件全部隐藏后列表为空时 MUST 显示仅空白隐藏数量与 `W show them` 提示；树页切换后进入 diff 页标题 MUST 同步显示或隐藏 `[ignore-ws]`。

#### Scenario: 树页 W 隐藏仅空白文件
- **WHEN** 当前范围含仅空白改动文件 b.txt 与实质改动文件 a.txt，用户在树页按 `W`
- **THEN** 忽略空白状态翻转、变更列表 reload 后 b.txt 从树中消失、标题含 `[ignore-ws]`、hint 含 whitespace 提示

#### Scenario: 仅空白文件隐藏后的空态
- **WHEN** 当前范围只有仅空白改动文件，用户开启忽略空白视图
- **THEN** 树页空态显示 `only whitespace-only changes (1 hidden)` 与 `W show them`

#### Scenario: 树页与 diff 页共享状态
- **WHEN** 用户在树页按 `W` 开启忽略空白后打开 diff 页（或反过来在 diff 页按 `w` 后返回树页）
- **THEN** 两页标题的 `[ignore-ws]` badge 状态一致
