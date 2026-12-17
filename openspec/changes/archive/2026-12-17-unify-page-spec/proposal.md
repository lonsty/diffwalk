# Proposal

## Why

当前每个页面的 header（标题、快捷按钮、右侧块）、footer（提示、尾部状态）和快捷键都分散在各自的 view/update 函数里，按 `m.cur` 硬编码分支；新增页面或给某个页面加快捷按钮、加 header 块时需要在多处修改并手工同步布局与鼠标命中。需要一套通用的页面声明模型，让每个页面集中定义自己的 chrome、快捷动作与键位。

## What Changes

- **页面声明（pageSpec）**：每个页面（tree、diff、ref picker、claude sessions、repo picker、help）声明一个描述符：左侧标题、右侧固定块、快捷动作组、页脚提示（hint）与尾部信息（tail）的生成函数。框架层按当前页面取描述符统一渲染 header/footer/body，不再在各页 `view*` 中硬编码标题拼接和 `scaffold` 参数。
- **快捷动作通用化**：快捷按钮从“tree 专属的 quickPick 列表”抽象为页面声明的一组 `quickAction`（固定键、标签、可编辑参数、激活判断、执行动作）。tree 注册现有的三个 ref 快捷动作（基线、`HEAD~1→wt`、`last n`），其他页面可声明自己的动作组；当前其他页面声明为空。
- **按键与鼠标按页面分派**：数字快捷键、header 快捷区点击/悬停只作用于当前页面声明的动作组；可编辑动作的内联输入沿用集中化的 `headerMode` 模式与统一失焦/重置。
- **窄屏回退由框架统一处理**：所有页面共用同一套 header 三块布局与回退顺序（动作从右到左 → 整组隐藏 → 标题截断 → 右侧块保留）。
- **现有行为不变**：各页面可见的 header 内容、footer 文案、键位与快捷按钮行为保持不变（tree 显示三项 ref 快捷按钮，其他页面不显示快捷按钮）。

## Capabilities

### New Capabilities

- `page-spec`: 页面声明模型——每个页面如何声明标题、右侧块、快捷动作组、页脚提示/尾部信息，框架如何据此统一渲染、回退、分派键盘/鼠标与重置瞬态输入。

### Modified Capabilities

- `terminal-ui`: 统一页面框架的 header/footer 组装改为从页面声明取值；明确各页面的 header/footer/快捷键归属由声明定义。
- `ref-quick-picks`: ref 快捷按钮改为 tree 页面声明中的通用快捷动作组（行为不变）。

## Impact

- 代码：`internal/ui/` 新增页面声明与快捷动作注册（可并入现有 `layout.go`/`quickpick.go` 或新增 `pagespec.go`），重构 `tree.go`、`diff.go`、`picker.go`、`claude_sessions.go`、`repo_picker.go`、`help.go` 的 `view*` 与 `update*` 以使用声明，收敛 `quickpick.go` 中按 `m.cur` 的硬编码（`headerTitle`、`headerRight`、`computeHeader` 中的 tree 特判），`model.go` 的键/鼠标分派改由声明驱动。
- 不新增外部依赖；不改状态存储与比较逻辑。
- 测试：页面声明一致性（每页标题/右侧块/hint/tail 与现状一致）、快捷动作按页面分派、非 tree 页面无快捷按钮、可编辑动作输入与失焦、窄屏回退、现有测试回归。
