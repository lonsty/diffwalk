# Spec Delta

## ADDED Requirements

### Requirement: diff 页脚显示水平列偏移
diff 页的水平偏移大于 0 时，页脚尾部 MUST 在行进度信息之前显示 `col N`（N 为当前偏移列数）；偏移为 0 时 MUST NOT 显示该指示，默认页脚字节不变。该指示 MUST NOT 挤占页脚键帽提示区域（仅显示在已有 tail 区域）。

#### Scenario: 偏移指示只在滚动后出现
- **WHEN** diff 页初始渲染与向右滚动 8 列后分别查看页脚
- **THEN** 初始页脚不含 `col`；滚动后页脚含 `col 8`
