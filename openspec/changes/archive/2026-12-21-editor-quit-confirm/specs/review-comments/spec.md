# Spec Delta

## ADDED Requirements

### Requirement: 评论编辑器未保存修改的退出确认
内联评论与回复编辑器打开且文本已修改时，`Ctrl+C` 首次 MUST 只显示退出确认提示而不退出，再次 `Ctrl+C` MUST 退出 diffwalk，任意其他键 MUST 取消确认并停留在编辑器继续编辑；文本未修改时 `Ctrl+C` MUST 直接退出。该确认 MUST 与 `Esc` 的丢弃确认相互独立且互不叠加。

#### Scenario: 已修改回复编辑器按 Ctrl+C
- **WHEN** 回复编辑器中有未保存文本，用户按一次 `Ctrl+C`
- **THEN** 编辑器保持打开，状态栏显示退出确认提示，不退出程序

#### Scenario: 再次 Ctrl+C 确认退出
- **WHEN** 退出确认显示后用户再次按 `Ctrl+C`
- **THEN** diffwalk 退出

#### Scenario: 其他键取消退出确认
- **WHEN** 退出确认显示后用户按任意其他键
- **THEN** 确认取消，该键不进入编辑器文本，编辑器继续编辑

#### Scenario: 未修改编辑器按 Ctrl+C
- **WHEN** 编辑器打开且文本未修改，用户按 `Ctrl+C`
- **THEN** 立即退出 diffwalk
