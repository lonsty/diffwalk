# Proposal

## Why

当前底部状态栏与页脚存在三个问题：

1. **`m` 键提示不符合功能**：diff 页空闲时页脚把 `m` 标为 `reattach`，但 `m` 实际进入的是 outdated 评论处理模式（挂载/跳过/解决/删除/退出），且帮助页与页脚对 `m` 的称谓不统一（`reattach`、`process outdated comments`、`outdated` 混用）。
2. **模式状态栏与所有页面不一致且信息重复**：outdated 处理模式（以及预挂载态）在 `layout.go statusBarText()` 里硬编码了一条很长的自定义状态栏（`outdated c1 (1/2) "..." › Enter attach · s skip · x resolve · d delete · Esc cancel · click pre-attach · double-click attach`），与页面声明提供的 hint 重复，违反了 page-spec 的声明驱动模型与 terminal-ui 的优先级规则（错误 > 加载 > 临时提示 > 键位提示）；模式中出现的临时提示（`skipped c1`、`reattached ...`、`target line already has a comment` 等）因此要么被整条提示覆盖、要么与摘要拼接，窄终端下被裁剪，显得杂乱。
3. **状态栏/页脚缺少统一设计**：各页面 Hint 各自拼接 `keyHint`，状态栏优先级分支散落在 `statusBarText()` 中并包含 diff 专属特判；缺少对成熟 TUI（`lazygit`、`btop`、`k9s`、`gh-dash`）模式的统一抽象（左侧上下文/模式标签 + 中部操作键帽 + 右侧计数/统计，以及覆盖在其上的临时消息行），后续新增页面或模式时容易继续堆叠特判。

## What Changes

- **修正 `m` 键文案**：diff 页空闲页脚把 `m` 标为 `outdated`（或 `outdated mode`），`?` 帮助与 README 统一为 `outdated comments` 处理模式描述；`m reattach` 之类旧称改为 `m outdated`；模式名称统一为 **outdated 模式**。
- **状态栏统一模型**：把底部区域收敛为一个声明驱动的 `footer` 结构：
  - `Status`（页面级错误/加载，语义色）> `notice`（临时提示，主体色，3 秒）> 当前上下文 hint（模式/输入态）> 页面空闲键帽提示；
  - 模式/输入态不再在 `statusBarText()` 中硬编码长句，而是作为页面声明的一个**上下文 hint**（用统一的 `keyHint` 键帽格式）参与渲染，右侧 `Tail`（位置/计数）保持可见；
  - 模式中的临时提示（`skipped c1` 等）以短消息形式显示在左侧提示区，并保留操作键帽（或在窄终端下让位），不再拼进摘要；
  - 移除 `layout.go statusBarText()` 中对 `reattachID`/`hasPreAttach` 的硬编码分支，改为页面声明/统一 `footerHint` 机制。
- **outdated 模式提示重排**：状态栏只显示紧凑的模式标签与当前评论位置（如 `outdated 1/2 · c1` + 短摘要），操作键帽统一为 `keyHint` 风格（`↑↓ move` `⏎ attach` `s skip` `x resolve` `d delete` `esc cancel`），预挂载态切换为 `⏎ attach` `esc cancel`；底部信息卡已展示 ID、序号、原行标签、原引用与正文，状态栏不再重复长摘要。
- **统一视觉与可维护性**：
  - 抽出统一 `footerState` / `footerHint` 构造器（上下文 hint 与空闲 hint 共用同一键帽渲染），所有页面（tree/diff/help/picker/repo/claude）迁移；新增模式只需实现一个 `hint` 回调，不再改框架；
  - 右侧 `Tail` 与左侧 hint 在同一行由 `bar()` 布局，窄终端裁剪规则明确（先裁剪说明后裁剪键帽/或被右侧计数挤占）；
  - 更新 `openspec/specs/terminal-ui/spec.md` 与 `page-spec` 的相关要求，保持在优先级与声明模型上一致。

## Capabilities

### Modified Capabilities

- `terminal-ui`: 统一底部状态栏反馈与键帽式键位提示的优先级/布局规则；outdated 处理模式与预挂载态状态栏提示改为键帽式上下文 hint，不再硬编码长句；`m` 键文案与帮助一致。
- `page-spec`: 页面声明增加统一的上下文 hint/状态栏布局约定（或明确 hint 生成在模式与输入态下的声明方式），移除框架层对 diff 模式的硬编码状态分支。

## Impact

- 代码：`internal/ui/layout.go`（statusBarText/footer 组装、键帽渲染、优先级）、`internal/ui/pagespec.go`（各页 Hint 与 diff 模式 hint、Tail 布局）、`internal/ui/model.go`（notice 与模式状态交互）、`internal/ui/comment.go`（模式摘要简化）、`internal/ui/help.go`（`m` 文案）、对应测试与 `README.md`。
- 行为：状态栏/页脚文案与视觉变化，但快捷键、模式动作、鼠标交互与评论/outdated 数据行为保持不变；不改变 `notice` 3 秒自动消失语义。
- 兼容性：不改变各页面现有键帽文案的主按键集合（仅统一格式与修正 `m` 名称）；不改变 mouse 命中与页面框架高度。
