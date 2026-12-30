# Spec Delta

## ADDED Requirements

### Requirement: 树行状态区数字与目录计数零临时字符串分配且输出不变

文件树行状态区的统计文本（`statOf`/`statOfPlain`/暗化行的 faint 统计）与目录行计数标签（`N`、`N/M`，含 reviewed 高亮与 bold）MUST 用栈缓冲数字（`strconv.AppendInt`）与单次预分配 builder 构造，MUST NOT 通过 `strconv.Itoa` 生成临时字符串再拼接或多次 `fg`/`bold` 嵌套分配；输出（含所有主题、Reviewed/LowAttention/Added/Deleted/Untracked/Binary、0/大计数、加粗与颜色 SGR 字节顺序）MUST 与旧实现逐字节一致，宽度与右对齐位置不变。

#### Scenario: 输出逐字节一致
- **WHEN** 对任意文件状态、主题与目录计数组合分别调用新实现与旧参考实现
- **THEN** 返回文本、宽度与拼接结果完全相同

#### Scenario: 分配减少
- **WHEN** 运行 `BenchmarkStatOf` 与 `BenchmarkRefStatOf`（及树视图 benchmark）
- **THEN** 每次分配不高于旧参考实现且输出字节不变
