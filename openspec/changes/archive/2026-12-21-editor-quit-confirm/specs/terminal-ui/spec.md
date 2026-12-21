# Spec Delta

## MODIFIED Requirements

### Requirement: 评论编辑器键位说明准确
帮助页与 `--help` 中评论编辑器的按键说明 MUST 准确描述按键语义：`Enter` 保存，`Shift+Enter` 换行，`Ctrl+J` MUST 被说明为终端无法上报 `Shift+Enter` 时的换行回退，`Ctrl+S` MUST 被说明为与 `Enter` 等价的保存键；说明 MUST NOT 将 `Ctrl+S` 描述为 `Shift+Enter` 的回退或把终端兼容性原因归于 `Ctrl+S`。`Ctrl+C` MUST 被说明为退出 diffwalk 且在编辑器文本已修改时需二次确认。

#### Scenario: 键位说明准确
- **WHEN** 用户查看帮助页或 `--help` 的评论编辑器键位说明
- **THEN** `Ctrl+J` 被说明为终端无法上报 `Shift+Enter` 时的换行回退，`Ctrl+S` 被说明为与 `Enter` 等价的保存键，不再声称 `Ctrl+S` 是 `Shift+Enter` 的回退，`Ctrl+C` 说明包含编辑修改时需二次确认

#### Scenario: 编辑器 Ctrl+C 二次确认
- **WHEN** 评论或回复编辑器打开且文本已修改，用户按 `Ctrl+C`
- **THEN** 不退出程序，状态栏显示 `quit diffwalk? Ctrl+C confirm · any other key keep editing`；再次按 `Ctrl+C` 才退出，按其他键取消确认并保持编辑

#### Scenario: 未修改编辑器 Ctrl+C 直接退出
- **WHEN** 评论编辑器打开且文本未修改，用户按 `Ctrl+C`
- **THEN** 立即退出 diffwalk

#### Scenario: 编辑器外 Ctrl+C 不变
- **WHEN** 评论编辑器未打开时用户按 `Ctrl+C`
- **THEN** 立即退出 diffwalk，不显示确认提示
