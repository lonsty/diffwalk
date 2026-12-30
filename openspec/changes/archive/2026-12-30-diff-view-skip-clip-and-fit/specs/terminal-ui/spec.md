# Spec Delta

## ADDED Requirements

### Requirement: diff 页代码行复用宽度避免重复 clip 与 fit

diff 页（`viewDiff`）渲染代码行时 SHALL 复用 `fitWidth` 已求得的行宽：选中/hover/折叠行经 `fitWidth` 后若宽度已不超过页面宽度，MUST NOT 再对其调用 `clip` 重复 `vw` 扫描；`applyDiffLoaded` SHALL 预计算文件是否有可见内容，`viewDiff` MUST NOT 每帧重新遍历 `diffPlain` 判断空文件（测试模型无 `diffPlain` 时保留回退）。每行输出字节与 diff 页渲染结果 MUST 与旧实现完全一致。

#### Scenario: 各类代码行输出一致
- **WHEN** diff 页包含普通行、选中行、hover 行、折叠评论行、搜索匹配行、超宽行与空文件/no changes 文件，多种宽度与主题
- **THEN** 每行渲染字节与旧 `viewDiff` 完全一致，且选中行不再重复扫描
