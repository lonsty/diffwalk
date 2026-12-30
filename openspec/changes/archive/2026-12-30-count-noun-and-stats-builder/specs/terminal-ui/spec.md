# Spec Delta

## ADDED Requirements

### Requirement: 计数文案与页面统计尾部单 Builder 构造并保持字节一致

`countNoun`、`comment.FormatCounts`/`formatCommentCounts`、文件树页标题统计段与 diff 页尾部（stat、评论计数、搜索命中/无匹配、位置读数）MUST 使用单个预分配 `strings.Builder` 构造文案，MUST NOT 通过 `fmt.Sprintf` 或多次 `+` 拼接临时字符串；输出 MUST 与旧实现逐字节一致（含单复数、三类型评论计数、低关注 hidden/low-attention 文案、reviewed filter `only` 后缀、搜索 `/q no match` 与 `/q i/n`）。

#### Scenario: 计数与统计逐字节一致
- **WHEN** 对同一状态分别调用新实现与旧参考实现生成 `countNoun`、`formatCommentCounts`、树页标题统计与 diff 页尾部
- **THEN** 在 0/1/多计数、三类型评论、过滤/低关注组合、搜索无匹配/有匹配与常见宽度下字符串完全相等

#### Scenario: 渲染分配不增加
- **WHEN** 运行 `BenchmarkTreeView` 与 `BenchmarkViewDiff`
- **THEN** 每帧分配次数不高于改动前且输出字节不变
