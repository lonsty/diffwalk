# Spec Delta

## ADDED Requirements

### Requirement: 树页根行与页脚状态栏单 Builder 拼装并保持字节一致

页面框架渲染文件树根行（`treeRootLine`）与底部状态栏（`footerLineMode`）时 MUST 使用单个预分配 `strings.Builder` 写入各段，输出（项目名/分支/仓库状态、徽章、中间提示/通知/hover 文本、右侧尾部）MUST 与旧实现逐字节一致：包括窄终端下徽章先于尾部裁剪、hover 尾部无省略号裁剪、普通模式 `clip` 带省略号、非 simple 宽度（emoji/组合字符）截断路径以及 `statusOK=false` 早退；MUST NOT 为拼接整行创建多层临时字符串。

#### Scenario: 根行与状态栏逐字节一致
- **WHEN** 对同一模型状态分别调用新实现与旧参考实现渲染根行与状态栏
- **THEN** 在宽度 1–200、空/长文案、有无徽章、hover 开关、dark/light/mono/自定义主题下的字符串完全相同

#### Scenario: 树页渲染分配不增加
- **WHEN** 运行 `BenchmarkTreeView` 渲染树页一帧
- **THEN** 每帧分配次数不高于改动前且输出字节不变
