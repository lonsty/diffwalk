# Spec Delta

## ADDED Requirements

### Requirement: 树页行保证已限宽并跳过 scaffold 重复裁剪

树页（`viewTree`）输出的每一行 SHALL 在页面内保证显示宽度不超过终端宽度：`renderRow` 在构造宽度超过 `width` 时裁剪到 `width`，`treeRootLine` 两分支均裁剪后补齐；树页帧组装 SHALL 跳过 `scaffoldLines` 对每行的 `trimWidth` 复扫，其余页面行为不变。树页各行内容、补齐/截断与输出字节 MUST 与旧实现一致（窄宽度溢出缺陷修复除外，输出宽度不超过终端宽度）。

#### Scenario: 树页输出与旧帧组装一致
- **WHEN** 任意宽度、主题、图标开关、树根/目录/文件行与空状态
- **THEN** 树页帧输出与逐行 `trimWidth` 的旧组装逐字节一致，且每行宽度不超过终端宽度
