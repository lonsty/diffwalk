# Spec Delta

## ADDED Requirements

### Requirement: 页脚提示单一 builder 拼接且字节不变

页脚的键帽提示组 MUST 由单个 `strings.Builder` 直接写出全部提示（组间两空格、key 为 bold body、描述为 dim），MUST NOT 为每个提示分别分配临时字符串再 `strings.Join`；重构后的提示文本、颜色转义序列与宽度 MUST 与原 `hintGroup(hintFor(...))` 逐字节一致（dark、light、mono 主题与全部页面/模态状态），页脚裁剪与悬停行为不变。

#### Scenario: 字节级一致
- **WHEN** 在 tree、diff、ref picker、仓库选择、Claude 会话与帮助页的各状态（默认、搜索、outdated、编辑器、过滤输入、n 输入）下分别渲染页脚
- **THEN** 新提示拼接结果与旧参考实现完全相同，含 `  ` 分隔、bold keycap 与 dim 描述

#### Scenario: 分配对象减少
- **WHEN** 运行 `BenchmarkHintGroup` 与参考实现 `BenchmarkRefHintGroup`
- **THEN** 新实现每次调用的分配对象数不高于旧实现
