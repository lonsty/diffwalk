# Spec Delta

## MODIFIED Requirements

### Requirement: outdated 模式统一预挂载挂载路径
outdated 评论处理模式中，系统 SHALL 统一键盘与鼠标的挂载路径：任何定位到可评论行的操作（键盘 `↑↓`/`j k`/分页/`g G` 移动或鼠标单击）MUST 进入预挂载并在该行下方显示预览卡；`Enter` MUST 始终确认挂载当前预挂载目标；双击可评论行 MUST 等价于「定位并确认」，直接挂载；光标落到不可评论行或已有其他评论的行时 MUST 清除预挂载并回到底部信息卡并提示原因；`Esc` 在预挂载状态 MUST 只取消预挂载，在无预挂载时 MUST 退出模式；已解决（resolved）outdated 评论 MUST NOT 被挂载或预挂载（拒绝并提示）。重读发现当前待处理评论已被外部删除或不再属于 outdated 列表时，挂载确认与双击路径 MUST 自动切到下一条剩余 outdated 评论或退出模式，MUST NOT 停留在失效条目并给出 `cannot reattach here`。

#### Scenario: 键盘移动进入预挂载
- **WHEN** 模式中用户按 `j` 或 `k` 把光标移到可评论行
- **THEN** 该行下方显示虚线预挂载预览卡、底部信息卡隐藏；按 `Enter` 挂载到该行

#### Scenario: 鼠标单击与键盘移动一致
- **WHEN** 模式中用户单击一个可评论行
- **THEN** 光标移到该行并进入预挂载（预览卡显示、信息卡隐藏），与键盘移动结果一致

#### Scenario: 双击直接挂载
- **WHEN** 模式中用户双击一个可评论行
- **THEN** 等价于定位到该行并确认预挂载，当前评论直接挂载到该行

#### Scenario: 光标落到不可评论或已占用行
- **WHEN** 预挂载状态下光标移动到不可评论行或已有其他评论的行
- **THEN** 预挂载清除、底部信息卡恢复显示并提示拒绝原因，模式保持

#### Scenario: 已解决评论不可挂载
- **WHEN** 当前评论已标记为 resolved 且用户按 `Enter` 或双击
- **THEN** 系统拒绝挂载并提示该评论已解决，不改变评论状态，模式保持

#### Scenario: 模式中当前评论被外部删除后确认挂载
- **WHEN** 模式中当前评论被 CLI 删除后用户按 `Enter` 或双击可评论行
- **THEN** 模式自动切到下一条剩余 outdated 评论或退出，不停留在失效 ID，也不显示误导性的 `cannot reattach here`

