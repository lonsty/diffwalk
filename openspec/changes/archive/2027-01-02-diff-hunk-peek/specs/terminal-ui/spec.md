# Spec Delta

## ADDED Requirements

### Requirement: diff 页 hunk 位置显示与边界提示
diff 页标题 MUST 在光标位于某个 hunk 内时显示当前 hunk 序号与总数（`hunk K/N`，K 为 1-based），光标位于首个 hunk 之前或无 hunk 时不显示该段；该段作为普通详情段，窄终端下 MUST 可被标题裁剪丢弃且不得溢出。按 `[`/`]` 在边界处无可跳转目标时 MUST 在状态栏给出提示（`already at first hunk` / `already at last hunk`），文件没有 hunk 时 MUST 提示 `no hunks in this file`；成功跳转不留下旧提示。键位表 `diff-hunk` 条目的帮助说明 MUST 描述这些边界与无 hunk 行为，并同步到帮助页、`--help` 与 README。

#### Scenario: 标题显示 hunk 编号
- **WHEN** 打开含 3 个 hunk 的 diff 文件并把光标移到第二个 hunk 的任意行
- **THEN** diff 页标题包含 `hunk 2/3`

#### Scenario: hunk 边界提示
- **WHEN** 光标位于首个 hunk 且用户按 `[`，或位于最后一个 hunk 且用户按 `]`
- **THEN** 状态栏分别显示 `already at first hunk` / `already at last hunk`，光标位置不变

#### Scenario: 无 hunk 文件提示
- **WHEN** 当前 diff 没有 hunk（如整文件视图或空 diff）时用户按 `]`
- **THEN** 状态栏显示 `no hunks in this file`
