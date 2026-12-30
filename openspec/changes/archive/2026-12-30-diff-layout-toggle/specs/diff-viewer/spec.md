# Spec Delta

## ADDED Requirements

### Requirement: diff 布局三态与 auto 保持默认
差异页 SHALL 支持三种布局：`auto`（默认，终端宽度 >= 150 时使用 delta 并排布局，否则统一布局）、`unified`（强制统一布局）与 `split`（强制并排布局，即使终端窄于 150 列）。`deltaArgs` MUST 仅在 `split` 或 `auto` 且 width >= 150 时追加 `--side-by-side`，`unified` 永不追加；默认 `auto` 下既有参数和 150 列阈值 MUST 保持不变。

#### Scenario: auto 布局的宽度阈值
- **WHEN** 布局为 `auto`，分别以宽度 120 与 200 调用 delta 参数生成
- **THEN** 宽度 120 不含 `--side-by-side`，宽度 200 含 `--side-by-side`

#### Scenario: 强制布局忽略宽度
- **WHEN** 布局为 `unified`（宽度 200）或 `split`（宽度 80）
- **THEN** `unified` 不含 `--side-by-side`，`split` 含 `--side-by-side`

### Requirement: diff 页 s 键循环切换布局并复用缓存重渲染
diff 页 SHALL 接受 `s` 键按 `auto → unified → split → auto` 循环切换布局，并在已有缓存原始 diff 时立即通过 `rerenderCmd` 用缓存的原始 diff 重新渲染，MUST NOT 重新执行 `git diff`、重算 outdated 或重新加载文件；切换返回的命令 MUST 递增 `diffGen` 并置加载态，旧渲染结果仍按既有代际规则丢弃。没有缓存原始 diff 且加载在途或上次加载失败时 MUST 按新布局重发当前文件的加载命令（同样递增 `diffGen`、清错误、不重算 outdated）；其余无缓存情况仅更新布局状态并在下一次加载生效。

#### Scenario: 按键循环并通过缓存重渲染
- **WHEN** diff 页已有缓存的原始 diff，用户连续按三次 `s`
- **THEN** 布局依次变为 `unified`、`split`、`auto`，每次返回非空重渲染命令且 `diffLoading` 为 true

#### Scenario: 加载中按 s 重发加载
- **WHEN** 文件 diff 仍在加载（或上次加载失败）且尚无缓存原始 diff 时按下 `s`
- **THEN** 布局循环到下一态，返回按新布局重发的加载命令，`diffGen` 递增，旧错误被清除

### Requirement: diff 标题布局 badge 与页脚键位提示
diff 页标题 MUST 显示当前布局 badge（`[auto]`、`[unified]`、`[split]`），idle 页脚提示 MUST 包含 `layout` 键位提示，键位单一来源表 MUST 新增 `diff-layout` 条目（`s`，diff 上下文，帮助页与 README 键位块可达）。标题在窄终端裁剪多个 badge 时 MUST 从右侧逐个丢弃，保证 compare 模式 badge（`[2-dot]`/`[3-dot]`）仍优先存活。

#### Scenario: 标题与页脚显示布局状态
- **WHEN** 在 diff 页按 `s` 循环布局
- **THEN** 标题 badge 按 `[auto]`/`[unified]`/`[split]` 同步变化，idle 页脚提示含 `layout`

#### Scenario: 窄标题优先保留 compare badge
- **WHEN** 终端预算放不下两个 badge 时渲染 diff 标题
- **THEN** 先丢弃布局 badge，compare 模式 badge 仍显示

### Requirement: 布局切换后光标、搜索与折叠状态保持
布局切换触发重新加载渲染结果后，光标 MUST 仍落在当前文件的有效逻辑行（不越界、不回到文件头除非原本在文件头），搜索查询与命中数量 MUST 保持一致，评论卡片的折叠覆盖状态 MUST 保持不变；模态状态（评论编辑器、搜索输入、outdated 处理模式）下 `s` MUST 作为普通输入被模态层消费，不触发布局切换。

#### Scenario: 切换后状态不丢失
- **WHEN** diff 页光标位于可评论行、搜索查询有命中且某评论被显式折叠时，用户按 `s` 并应用重渲染结果
- **THEN** `diffCur` 仍在合法范围内，`searchHits` 数量不变，折叠覆盖表保留

#### Scenario: 模态隔离
- **WHEN** 评论编辑器或搜索输入态激活时用户输入 `s`
- **THEN** `s` 进入编辑器文本或搜索查询，布局保持不变

### Requirement: DIFFWALK_LAYOUT 环境变量与文档同步
`DIFFWALK_LAYOUT` SHALL 选择初始布局，取值 `auto`/`unified`/`split`（大小写与首尾空白不敏感），未设置、空值或未知值 MUST 回退到 `auto`；`OptionsFromEnv` MUST 读取该变量并写入 `Options.Layout`，新建模型 MUST 以该布局初始化。`diffwalk --help` 的环境变量说明 MUST 列出 `DIFFWALK_LAYOUT` 及其取值，README 配置表 MUST 包含 `DIFFWALK_LAYOUT` 行，README 键位块 MUST 通过键位单一来源生成并包含 `s` 布局行。

#### Scenario: 环境变量解析
- **WHEN** `DIFFWALK_LAYOUT` 分别设为 `split`、`unified`、`AUTO`、`bogus` 或空
- **THEN** `OptionsFromEnv().Layout` 分别为 `split`、`unified`、`auto`、`auto`、`auto`

#### Scenario: 文档与帮助一致
- **WHEN** 运行 `diffwalk --help` 或查看 README
- **THEN** 帮助环境变量说明含 `DIFFWALK_LAYOUT`，README 配置表含 `DIFFWALK_LAYOUT`，README 键位块含 `s` 布局行
