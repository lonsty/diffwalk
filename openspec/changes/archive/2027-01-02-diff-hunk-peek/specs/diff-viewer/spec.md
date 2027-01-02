# Spec Delta

## ADDED Requirements

### Requirement: hunk 导航边界反馈
diff 页的 hunk 导航（`[` 上一个、`]` 下一个）在目标存在时 MUST 跳到该 hunk 首行并保持光标可见；目标不存在（已在首个/最后一个 hunk 或文件无 hunk）时 MUST 保持光标不变并在状态栏给出对应提示，不得静默无动作。

#### Scenario: 边界跳转
- **WHEN** 用户在 diff 页反复按 `]` 直到到达最后一个 hunk 后再次按下
- **THEN** 光标停在最后 hunk 首行，状态栏显示 `already at last hunk`
