# Spec Delta

## ADDED Requirements

### Requirement: 页面框架用单个预分配 Builder 拼装整帧

页面框架装配一帧 SHALL 把页眉、规则线、body 行、规则线与页脚写入一个预分配 buffer 后一次输出，MUST NOT 先用 `strings.Join` 生成 body 中间串再与其它段拼接；帧输出字节 MUST 与旧实现完全一致。

#### Scenario: 帧输出字节一致
- **WHEN** 任意页面渲染一帧（宽/窄终端、选中/悬停、含嵌入换行行）
- **THEN** 输出字符串与旧实现逐字节相同，行数等于终端高度

#### Scenario: 无中间 body 拼接串
- **WHEN** 装配一帧时写出 body 行
- **THEN** 各行直接写入最终 buffer，不分配完整的 body 中间字符串
