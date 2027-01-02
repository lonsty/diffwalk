# diff-viewer Specification

## Purpose

在终端中完整展示单个文件的 diff：异步加载、经由格式化器渲染为带行号的文本、支持滚动、hunk 跳转与文本搜索，并在文件切换、缩放与模式切换时保持响应性。

## Requirements

### Requirement: 异步 diff 加载与渲染
系统 SHALL 在后台加载并渲染当前文件的 diff，不阻塞按键处理；旧的加载结果在用户已切换到其他请求后 MUST 被丢弃。渲染宽度随终端宽度变化，窄终端 MUST 保持在可读的统一布局，宽终端 MAY 使用并排布局。调用渲染器 MUST 隔离用户 gitconfig（`--no-gitconfig`）、按当前主题传 `--dark`/`--light`，并把原始 tab 统一按 4 个空格展开（`--tabs 4`）。连续到达的终端尺寸变化 MUST 合并为一次重新渲染（防抖），只按最后一个尺寸渲染，期间到达的过期重渲染结果 MUST 被丢弃。

#### Scenario: 切换文件不被阻塞
- **WHEN** 用户在一个大文件 diff 加载期间按下下一文件键
- **THEN** 界面立即响应并丢弃先前请求的结果，只显示最新文件

#### Scenario: 终端宽度变化
- **WHEN** 终端宽度改变且 diff 页面已打开
- **THEN** 当前 diff 按新宽度重新渲染

#### Scenario: 连续缩放合并为一次重渲染
- **WHEN** 用户拖拽终端窗口连续触发多次尺寸变化
- **THEN** 只在最后一次尺寸稳定后重新调用一次渲染器，之前的尺寸变化不各自启动渲染进程

#### Scenario: 用户 gitconfig 不影响行号解析
- **WHEN** 用户 `~/.gitconfig` 的 `[delta]` 配置了自定义行号格式或并排开关
- **THEN** 渲染输出仍使用 diffwalk 决定的行号格式与布局，评论锚点解析不失效

#### Scenario: tab 缩进按 4 空格展开
- **WHEN** diff 代码行包含制表符缩进（一个或多个 `\t`）
- **THEN** 渲染结果中每个制表符展开为 4 个空格，不沿用 delta 默认的 8 空格

### Requirement: 滚动与定位
系统 SHALL 在 diff 页维护当前行光标，支持逐行移动光标、半页滚动、跳到顶部与底部，并让光标始终处于可见区域，同时显示当前位置（行范围或进度）。光标 MUST 可移到任意渲染行（含 hunk 头、标记行）；折行的同一代码行组（编号首行与并排布局续行）MUST 视为一个逻辑行：选中高亮 MUST 覆盖整个行组，键盘逐行移动 MUST 按逻辑行跳过续行，点击续行 MUST 把光标规范化到该行组首行。hunk 跳转与搜索定位 MUST 同步把光标移到目标行；切换文件、切换整文件/hunk 视图或重新加载 MUST 把光标重置到合法的起始位置。鼠标滚轮 MUST 只滚动视口且 MUST NOT 改变当前行光标；键盘移动光标时视口 MUST 随光标滚动以保持光标可见。当当前文件没有可见 diff 内容时，系统 MUST 显示说明而不是空白页面。

#### Scenario: 逐行移动光标
- **WHEN** 用户在 diff 页按下向下移动键
- **THEN** 当前行光标向下移动一行，视口在光标到达可见区域边缘时随之滚动

#### Scenario: 半页滚动
- **WHEN** 用户在 diff 页面按下向下半页键
- **THEN** 当前行光标向下移动半页并保持在内容范围内，视口跟随

#### Scenario: 折行逻辑行光标
- **WHEN** 光标位于并排布局中折成多个显示行的代码行上
- **THEN** 该行组所有显示行一起高亮；按向下移动键跳到下一个逻辑行而不是进入续行；点击续行时高亮整组且光标落在组首

#### Scenario: 滚轮只滚动视口
- **WHEN** 用户在 diff 页滚动鼠标滚轮
- **THEN** 视口移动而当前行光标保持原选中行不变

#### Scenario: 搜索定位同步光标
- **WHEN** 用户搜索并跳转到某个匹配或按 `[`/`]` 跳到某个 hunk
- **THEN** 视口定位到目标行，当前行光标也位于该目标行

#### Scenario: 空 diff
- **WHEN** 当前文件的 diff 渲染后没有任何可见行
- **THEN** 页面显示“no changes in this file”及当前模式说明

### Requirement: hunk 跳转
系统 SHALL 提供跳到下一个与上一个变更 hunk 起始位置的键位；当前已在最后一个 hunk 时，跳到下一个 MUST 停留在最后一个 hunk，在第一个 hunk 时跳到上一个 MUST 停留在第一个 hunk。

#### Scenario: 跳到下一个 hunk
- **WHEN** 用户按下跳到下一个 hunk 的键
- **THEN** 视口定位到当前之后的第一个 hunk 起始行

#### Scenario: 边界停留
- **WHEN** 用户已在最后一个 hunk 时再次跳到下一个 hunk
- **THEN** 视口保持不变，不越界

### Requirement: diff 内搜索
系统 SHALL 支持在 diff 页面进入搜索模式并输入查询串，匹配 MUST 忽略颜色等不可见序列且大小写不敏感。搜索输入 MUST 遵循统一文本输入规则：任意可打印 Unicode 字符（含多字符粘贴）进入查询串，不触发快捷键；`Backspace` 删除查询末尾一个字符；`Enter` 退出输入态并保留查询与高亮；`Esc` 清空查询、清除高亮并退出输入态；再次 `Esc` 在无查询时走统一返回导航。`?` 在搜索输入态 MUST 作为查询字符；系统 MUST 高亮可见匹配并自动定位到首个匹配，支持用 `n`/`N` 在匹配之间前后移动，退出搜索 MUST 清除高亮并恢复普通键位。`n`/`N` MUST 只用于搜索匹配跳转：没有搜索查询或没有匹配时按下 MUST 不做任何事，MUST NOT 切换文件。搜索定位 MUST 同步更新当前行光标。查询非空且没有匹配时，页脚尾部 MUST 显示明确的无匹配提示（不再仅显示 `0/0`），输入态与保留查询态均可见，清空查询后提示 MUST 消失；有匹配时仍显示匹配序号与总数。

#### Scenario: 输入搜索并定位
- **WHEN** 用户在 diff 页面按下搜索键并输入查询串
- **THEN** 可打印字符进入查询串，首个匹配被高亮且视口与当前行光标滚动到它

#### Scenario: 搜索中的快捷键隔离
- **WHEN** 搜索模式下输入包含 `n`、`q` 或 `?` 在内的字符
- **THEN** 这些字符作为查询内容处理，不触发文件切换、退出或打开帮助

#### Scenario: 搜索接受 Unicode 与粘贴
- **WHEN** 搜索模式下输入中文等非 ASCII 字符或粘贴多字符文本
- **THEN** 所有可打印字符按顺序进入查询串，匹配按大小写不敏感方式计算

#### Scenario: 匹配间导航
- **WHEN** 存在多个匹配且用户按下 `n` 或 `N`
- **THEN** 当前匹配向下或向上移动并在到达末尾时回绕或停住，且视口跟随

#### Scenario: 无搜索时 n/N 不切换文件
- **WHEN** 用户在 diff 页面没有活动搜索匹配时按下 `n` 或 `N`
- **THEN** 当前文件与光标保持不变，不会切换到其他文件

#### Scenario: 无匹配
- **WHEN** 查询串没有任一匹配
- **THEN** 页脚尾部显示明确的无匹配提示（如 `/zzz no match`），不移动视口且不崩溃；清空查询后提示消失

#### Scenario: 退出搜索
- **WHEN** 搜索输入态下用户按下 `Esc`
- **THEN** 查询与高亮清除，输入态退出，普通键位恢复；若此前按 `Enter` 保留了查询，再按 `Esc` 清除查询且留在 diff 页

### Requirement: 相邻文件导航
系统 SHALL 支持从 diff 页面用 `J`/`K` 直接切换到可见列表中的下一个或上一个文件，跳转保持在同一渲染模式，并在到达列表边界时不做任何事。文件切换 MUST 只由 `J`/`K` 触发，MUST NOT 由 `n`/`N` 触发。

#### Scenario: 下一个文件
- **WHEN** 用户在 diff 页面按下 `J`
- **THEN** 打开可见文件列表中的下一个文件并保持在 diff 页面

#### Scenario: 上一个文件
- **WHEN** 用户在 diff 页面按下 `K`
- **THEN** 打开可见文件列表中的上一个文件并保持在 diff 页面

#### Scenario: 到达列表边界
- **WHEN** 用户在最后一个文件按 `J` 或在第一个文件按 `K`
- **THEN** 停留当前文件，不做任何事

### Requirement: diff 内评论导航
系统 SHALL 在 diff 页提供跳转到下一个与上一个评论的快捷键（`}` / `{`），在文件内按渲染行顺序移动光标。跳转 MUST 包含已折叠与已解决的评论，并在落到折叠评论时自动展开该评论；文件没有评论时 MUST 给出可见提示且不移动光标。到达首尾时 MUST 回绕。

#### Scenario: 跳到下一个评论
- **WHEN** 当前文件有多个评论，用户按 `}`
- **THEN** 光标移到当前位置之后的第一个评论所在代码行并保持可见；已是最后一个时回到第一个

#### Scenario: 跳到折叠评论自动展开
- **WHEN** 下一个评论处于折叠状态（含已解决评论的默认折叠）
- **THEN** 光标移到该代码行且评论卡片自动展开，不改变其已解决状态

#### Scenario: 没有评论
- **WHEN** 当前文件没有任何评论时用户按 `}` 或 `{`
- **THEN** 状态栏提示当前文件没有评论，光标保持不变

#### Scenario: 评论不在当前视图
- **WHEN** 文件保存有评论但其代码行不在当前渲染视图（如 hunk 视图未包含该行）时用户按 `}` 或 `{`
- **THEN** 状态栏提示当前视图没有评论，光标保持不变

### Requirement: diff 搜索匹配区间预计算

diff 页 SHALL 在搜索查询变化时一次性计算并缓存每行的匹配区间（spans），渲染高亮时 MUST 直接使用缓存的匹配区间与查询小写形式，MUST NOT 在每一帧对可见行重复执行大小写转换或朴素匹配扫描。查询清空、退出搜索、切换文件或 diff 重新加载时 MUST 清除缓存；高亮结果 MUST 与原有语义一致（忽略 ANSI 序列、大小写不敏感、当前命中与普通命中颜色不同）。

#### Scenario: 渲染复用预计算区间
- **WHEN** 用户在 diff 页查询一个匹配多行的词并滚动/移动光标
- **THEN** 高亮直接使用查询时算好的匹配区间，不因每帧渲染重新做 ToLower 与匹配扫描，高亮位置与颜色不变

#### Scenario: 查询变化与重载清空缓存
- **WHEN** 用户修改或清空搜索查询，或切换/重新加载当前 diff 文件
- **THEN** 缓存的匹配区间随新查询重算或清空，不出现旧查询高亮残留

### Requirement: 差异页空内容判定复用纯文本行

差异页渲染 SHALL 复用加载时预计算的纯文本行判定内容是否为空（无可见行或仅显示 `(no changes)` 时视为空），MUST NOT 在每帧渲染中重复对全部差异行剥除 ANSI 转义；结果 MUST 与逐帧剥除判定一致。

#### Scenario: 重复渲染不重复剥 ANSI
- **WHEN** 差异内容已加载并完成空内容判定后，界面在同一文件上多次渲染（滚动、光标移动、悬停）
- **THEN** 空内容判定直接使用缓存的纯文本行，渲染结果与逐帧剥除 ANSI 判定一致

#### Scenario: 仅含空行或无变化提示仍显示空态
- **WHEN** 差异行只有空白行或仅包含 `(no changes)`
- **THEN** 页面显示 `no changes in this file` 空态

### Requirement: 差异搜索复用预计算小写行

差异搜索 SHALL 在加载差异内容时预计算每行的小写 rune 表示并在查询变化时复用，MUST NOT 在每次查询变化时对整文件行重复大小写转换与 rune 切片转换；命中行、span 高亮与跳转结果 MUST 与逐次转换一致。

#### Scenario: 查询变化复用缓存
- **WHEN** 用户在差异页搜索输入中逐字输入或删除查询
- **THEN** 搜索复用已缓存的小写行，命中行列表与高亮范围与逐次 `ToLower` 结果一致

#### Scenario: 内容重载后缓存更新
- **WHEN** 差异内容重新加载或切换到另一个文件
- **THEN** 后续搜索使用新内容的小写行，不残留旧文件内容

### Requirement: hunk 索引复用纯文本行

差异加载 SHALL 复用已剥除 ANSI 的纯文本行定位 hunk 标题（可见文本以 `@@ ` 开头或等于 `@@`），MUST NOT 为 hunk 定位对原始行重复剥 ANSI；定位结果 MUST 与逐行剥 ANSI 判定一致。

#### Scenario: 带 ANSI 的 hunk 标题
- **WHEN** 差异渲染行中 hunk 标题带有颜色转义序列
- **THEN** hunk 索引包含该行，与逐行剥 ANSI 后判定结果一致

#### Scenario: 非标题行不误判
- **WHEN** 行内代码包含 `@@` 但不位于行首（或无 `@@ ` 前缀）
- **THEN** 该行不进入 hunk 索引

### Requirement: 差异行元数据单遍解析

差异行元数据解析 SHALL 在一次遍历中探测格式并产出每行的行列号与可评论标记，MUST NOT 为探测与产出对同一批行重复执行完整解析；解析出的旧行号、新行号、可评论标记与分组结束标记 MUST 与逐格式多遍解析一致。

#### Scenario: unified 格式不重复解析
- **WHEN** 加载 delta unified 渲染的差异行
- **THEN** 每行只解析一次，行列号与 quote 与旧实现一致

#### Scenario: 格式优先级保持
- **WHEN** 差异行包含 side-by-side 或 raw unified 形态
- **THEN** 选择的解析格式与输出元数据与旧实现一致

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
- **WHEN** 运行 `diffwalk help keys` 或查看 README
- **THEN** 帮助环境变量说明含 `DIFFWALK_LAYOUT`，README 配置表含 `DIFFWALK_LAYOUT`，README 键位块含 `s` 布局行

### Requirement: diff 页 w 键切换忽略空白视图
diff 页 SHALL 接受 `w` 键切换忽略空白视图，切换后 MUST 通过既有 reload 管线重新读取变更列表与当前文件 diff（置加载态并递增代际），MUST NOT 破坏光标、搜索与折叠状态；关闭时恢复默认视图。切换视图 MUST NOT 改变任何评论的 outdated 状态或丢失审阅标记（fingerprint、marks 与 outdated 始终基于未过滤的完整变更集计算）。reload 失败 MUST 清除加载态保留旧 diff；因 scope 过期被丢弃的旧 diff 结果在文件仍属变更集时 MUST 按当前状态重发加载。开启状态下标题 MUST 显示 `[ignore-ws]` badge（关闭时不显示），idle 页脚提示 MUST 包含 `whitespace` 键位提示，键位单一来源表 MUST 新增 `diff-whitespace` 条目（`w`，diff 上下文）。模态状态（评论编辑器、搜索输入、outdated 处理模式）下 `w` MUST 作为普通输入被消费，不触发切换。

#### Scenario: 按键切换重新加载
- **WHEN** diff 页按下 `w`
- **THEN** 忽略空白状态翻转、返回重加载命令并置加载态，标题出现 `[ignore-ws]` badge；再按 `w` 恢复且 badge 消失

#### Scenario: 模态隔离
- **WHEN** 评论编辑器或搜索输入态激活时输入 `w`
- **THEN** `w` 进入编辑器文本或搜索查询，忽略空白状态不变

### Requirement: DIFFWALK_WHITESPACE 初始视图与文档同步
`DIFFWALK_WHITESPACE` SHALL 设置初始忽略空白状态，取值 `ignore`、`1`、`true`（大小写与首尾空白不敏感）启用，其余或未设置 MUST 为关闭；`OptionsFromEnv` MUST 读取该变量写入 `Options.IgnoreWhitespace`，新建模型 MUST 以此初始化。`diffwalk --help` 环境变量说明 MUST 列出 `DIFFWALK_WHITESPACE`，README 配置表 MUST 包含 `DIFFWALK_WHITESPACE` 行，README 键位块 MUST 通过键位单一来源生成并包含 `w` 忽略空白行。

#### Scenario: 环境变量解析
- **WHEN** `DIFFWALK_WHITESPACE` 分别设为 `ignore`、`1`、`TRUE`、`off` 或空
- **THEN** `OptionsFromEnv().IgnoreWhitespace` 分别为 true、true、true、false、false

#### Scenario: 文档与帮助一致
- **WHEN** 运行 `diffwalk help keys` 或查看 README
- **THEN** 帮助环境变量说明含 `DIFFWALK_WHITESPACE`，README 配置表含该行，README 键位块含 `w` 忽略空白行

### Requirement: diff 页按行号跳转
diff 页 SHALL 接受 `:` 打开行号输入，键入文件行号后按 `Enter` 把行光标跳到 diff 中对应的代码行：先匹配 new 侧行号，未命中再匹配 old 侧行号，折行续行 MUST 归一化到其逻辑行组首行并保持光标可见；命中后关闭输入并清除状态栏提示。输入只接受数字（最多 6 位），非数字键 MUST 被输入框消费而 MUST NOT 触发页面快捷键；`Esc` 取消并保持原光标；空输入按 `Enter` 视为取消。输入态中页脚 MUST 显示 `line <输入>` 徽标与输入提示；关闭 diff、重新加载、打开搜索或进入编辑器/切换页面 MUST 关闭并清空行号输入。未命中任何行号时 MUST 关闭输入并提示 `line N is not in this diff`，不移动光标。键位单一来源表 MUST 新增 `diff-goto-line`（`:`）条目并同步到帮助页、`diffwalk help keys` 与 README。

#### Scenario: 按行号跳转到 new 侧行
- **WHEN** diff 页按 `:`，键入 `3`，按 `Enter`
- **THEN** 行光标移到 new 侧第 3 行对应的代码行并滚动到可见位置，输入态关闭

#### Scenario: 回退匹配 old 侧与未命中
- **WHEN** 输入仅 old 侧存在的行号，或输入 diff 中不存在的行号 `9999`
- **THEN** 前者跳到 old 侧对应行；后者关闭输入并在状态栏提示 `line 9999 is not in this diff`，光标保持原位

#### Scenario: 取消与非数字输入
- **WHEN** 行号输入中按 `Esc`，或键入字母并按 `Enter`
- **THEN** `Esc` 关闭输入并保持光标与文本不变；字母被忽略，数字被保留用于跳转

### Requirement: diff 页长行水平滚动
diff 页 SHALL 支持对超出视口宽度的代码行水平滚动：`Shift+→` 向右滚动 8 列、`Shift+←` 向左滚动 8 列，偏移 MUST 夹紧在 `[0, max(0, 最长可见行宽 - 视口宽)]`；滚动只作用于代码行，注释卡片、行内编辑器与预挂载卡片 MUST 保持完整显示不被左截。加载或重新渲染文件（`applyDiffLoaded`）、打开另一个文件、整文件/换行视图切换、切换布局、切换忽略空白、重新加载与关闭 diff MUST 把偏移归零，同一文件内移动光标 MUST 保留偏移。当前文件所有可见行都不超过视口宽度时按 `Shift+→` MUST 为 no-op 并在状态栏提示 `no long lines to scroll`。偏移大于 0 时 diff 页脚 MUST 显示当前列偏移（`col N`）。键位单一来源表 MUST 新增 `diff-scroll-left` / `diff-scroll-right` 条目并同步到帮助页、`diffwalk help keys` 与 README。

#### Scenario: 长行滚动看到后半段
- **WHEN** 当前文件有一行宽于终端宽度，用户在 diff 页按 `Shift+→`
- **THEN** 代码行左移 8 列，视口内可见行尾文本；页脚显示 `col 8`；按 `Shift+←` 回到 `col 0`

#### Scenario: 偏移夹紧与短行 no-op
- **WHEN** 偏移已到达最大可滚动列时继续按 `Shift+→`，或在所有行都短于视口的文件上按 `Shift+→`
- **THEN** 前者停在最大偏移不越界；后者偏移保持 0 并提示 `no long lines to scroll`

#### Scenario: 卡片与编辑器不随水平偏移裁剪
- **WHEN** 偏移大于 0 时文件中有打开的注释卡片或行内编辑器
- **THEN** 卡片与编辑器的文本从行首完整显示，不被左侧裁掉

### Requirement: diff 水平滚动状态重置与文档同步
切换文件、重新加载、切换整文件/hunk、布局或忽略空白时水平偏移 MUST 归零；帮助页、`diffwalk help keys` 与 README 键位块 MUST 经单一来源表包含 `Shift+←`/`Shift+→` 水平滚动条目，README diff 说明段落 MUST 描述水平滚动行为。

#### Scenario: 切换文件后偏移归零
- **WHEN** 在文件 A 中向右滚动后按 `J` 切换到文件 B 或按 `r` 重新加载
- **THEN** 新文件的水平偏移为 0，不沿用旧偏移

### Requirement: diff 搜索无匹配时回退检索整个文件
diff 页搜索 SHALL 仅在以下全部成立时回退检索 head 侧完整文件（工作区读磁盘，命名 ref 用 `git show <rev>:<path>`）：当前查询非空、当前显示行无任何命中、未处于整文件视图（`!diffFull`）、diff 加载无错误、当前文件非二进制且 diff 实际渲染出 hunk 内容（`diffHasContent` 且存在 hunk 行）。匹配 MUST 与 diff 搜索一致（大小写不敏感子串、按匹配行数计数）。整文件行 MUST 以 head rev + 路径为 key 缓存于内存并在读取成功时预计算小写行，随后查询变化 MUST 基于缓存同步重算而不重复启动 git 进程；读取失败 MUST 不缓存空结果且后续刷新可重试；diff 重载、切换文件或关闭 diff MUST 失效缓存，过期异步结果（generation/key/scope 不匹配）MUST 被丢弃并允许重试。

#### Scenario: 未改动区域命中时回退整文件
- **WHEN** 文件未改动区域含 `marker` 而当前改动 hunk 不含，用户在 diff 页按 `/` 输入 `marker`
- **THEN** diff 命中为 0，整文件读取完成后页脚显示 `/marker  no match in diff · 1 line in file`，输入提示显示 `⏎ whole file`

#### Scenario: 缓存复用与失效
- **WHEN** 同一文件先搜索 `zzz` 再搜索 `marker`，按 `Esc` 清查询后重新输入，随后按 `r` 重新加载并再次搜索
- **THEN** 第二次查询与 Esc 后重输复用缓存行、不新增 `git show` 进程；重新加载后缓存失效并重新读取，旧 generation/key 的迟到结果被丢弃

#### Scenario: 无 hunk 的 diff 与整文件视图不回退
- **WHEN** 当前文件是二进制、纯重命名、`w` 下仅空白改动（无 hunk 内容）、diff 加载失败，或用户已处于整文件视图，搜索无命中查询
- **THEN** 不调度整文件读取，`fileHits` 为 0，页脚显示 `/q  no match`，不提供整文件回退

#### Scenario: 读取失败可重试与离开页面清理
- **WHEN** 整文件读取返回失败，或用户在无命中搜索后关闭 diff 再打开其他文件
- **THEN** 失败不会缓存空文件、后续刷新重新读取；关闭后整文件命中、缓存与在途结果清空，不显示在其他文件页脚

### Requirement: 搜索无 diff 命中时 Enter 切到整文件视图
搜索输入态下，查询无 diff 命中且整文件有命中时，页脚尾部 MUST 显示 `no match in diff · N lines in file` 且保留键提示显示 `⏎ whole file`；按 `Enter` MUST 保留查询、切换整文件视图并重载当前文件，加载完成后重跑搜索并定位到首个匹配，状态栏提示 `no match in diff · showing whole file`。若整文件读取仍在途，`Enter` MUST 退出输入态并记住回退意图，读取落地且有命中时自动执行切换。整文件也无命中时页脚 MUST 保持 `/q  no match  `，`Enter` MUST 仅保留查询而不切换视图。由回退进入的整文件视图 MUST 只对当前文件生效：打开其他文件或关闭 diff 时 MUST 恢复为 changed hunks 视图，手动按 `f` 切换后不再视为回退视图。清空查询或返回 MUST 清空整文件命中与查询标记但保留同一文件的缓存行。

#### Scenario: Enter 切到整文件并定位
- **WHEN** 搜索 `marker` 且 diff 零命中、整文件命中，用户按 `Enter`
- **THEN** 视图切为 whole file 并重载，加载完成后定位到 `marker` 行，状态栏显示 `no match in diff · showing whole file`；随后打开其他文件回到 changed hunks 视图

#### Scenario: 读取未完成时按 Enter
- **WHEN** 输入 `marker` 后整文件读取尚未返回用户即按 `Enter`
- **THEN** 输入态退出且不立即重载；读取返回命中后自动切到整文件视图并重载定位，返回无命中则不切换

#### Scenario: 整文件也无命中保持原行为
- **WHEN** 查询 `zzz` 在 diff 与整文件都没有命中，用户按 `Enter`
- **THEN** 页脚保持 `/zzz  no match`，视图仍为 changed hunks 且不触发重载，查询按旧语义保留

### Requirement: diff 搜索查询跨文件保持

diff 页存在已提交（保留）的搜索查询时，按 `J`/`K` 切换相邻文件 MUST 保留该查询并在新文件加载完成后重新计算命中与高亮；搜索输入框激活时 `J`/`K` 仍是普通输入字符（不切换文件）。保留的查询在新文件 diff 无命中时 MUST 显示无命中状态并可按既有整文件回退逻辑按 Enter 切换整文件视图；返回树、打开 ref picker（`b`/`h`）、`r` 重载与 `Esc` 清空 MUST 清空查询；`f` 整文件切换保留查询并在新视图重算命中。

#### Scenario: J 保留查询并重算命中
- **WHEN** 当前文件搜索 `foo` 后按 `J` 切到下一个文件
- **THEN** `searchQuery` 仍为 `foo`，新文件命中数按新 diff 重算，光标跳到首个命中

#### Scenario: 新文件无命中
- **WHEN** 保留查询的文件在新文件中无 diff 命中
- **THEN** footer 显示 no match 状态，不自动切换整文件视图

#### Scenario: 返回树清空
- **WHEN** 保留查询后按 `Esc` 返回树
- **THEN** searchQuery 清空

### Requirement: diff 页搜索多词 AND

diff 页 `/` 搜索 SHALL 将查询按空白切分为多个不区分大小写的词并执行 AND：仅当同一行包含全部词时该行计为命中；单词查询 MUST 与既有子串搜索等价；仅空白查询 MUST 等同无搜索（清除命中、不占 Esc 步骤、页脚不显示计数段）。命中高亮 MUST 标记每个词的非重叠匹配区间并合并重叠或相邻区间，且 MUST NOT 在字素簇内部插入高亮（拆分字素簇的区间被丢弃，该行仍计命中）；`n`/`N` 按命中行循环，页脚计数为命中行序号/命中行数；diff 内无命中时的整文件回退计数 MUST 只统计同时包含全部词的文件行。

#### Scenario: 多词同行命中
- **WHEN** diff 含 `func main() {`、`func other()`、`main only` 三行，搜索 `func main`
- **THEN** 只有第一行命中并高亮 `func` 与 `main` 两个词，页脚显示 `1/1`

#### Scenario: 单词与空白查询
- **WHEN** 搜索单词 `main` 或仅输入空白后 Enter
- **THEN** 单词命中集合与高亮位置同旧实现；空白查询等同无搜索且 Esc 直接执行返回

#### Scenario: 整文件回退多词
- **WHEN** diff 内无匹配但整文件某行同时含 `alpha beta`，搜索 `alpha beta`
- **THEN** 页脚提示整文件命中行数且只统计同时含两个词的行

### Requirement: diff 页 C 键复制当前行到剪贴板

diff 页 SHALL 接受 `C` 键把光标所在的代码行文本写出到系统剪贴板（OSC 52 序列，tmux 下走 DCS 透传），文本 MUST 是原始 diff 行内容（不含行号、装饰符、颜色与侧边栏填充）；光标位于 hunk 头、装饰行、空 diff 或越界行时 MUST NOT 写剪贴板，状态栏提示 `nothing to copy on this line`；成功时状态栏提示 `copied <path>:<line> (<n> chars)`（new 行优先，否则 old；n 为字符（rune）数）；文本为空时 MUST 不写剪贴板（不得清空）并提示 `nothing to copy on this line`。

#### Scenario: 复制新增行

- **WHEN** 光标位于新增代码行（new:2）且该行原始文本为 `TWO`，用户按 `C`
- **THEN** 剪贴板序列携带 `TWO`，状态栏提示 `copied a.txt:2 (3 chars)`

#### Scenario: 非代码行与空 diff

- **WHEN** 光标位于 hunk 头行或 diff 为空时按 `C`
- **THEN** 不写剪贴板，状态栏提示 `nothing to copy on this line`

#### Scenario: 合成行回退与侧边布局

- **WHEN** 没有原始 diff 文本（合成渲染行）时按 `C`，或在侧边布局下按 `C`
- **THEN** 复制 `parseDiffMeta` 截出的代码文本（不含行号与右侧空格填充）

### Requirement: 树页 W 与 diff 页 w 共享忽略空白状态

`w`（diff 页）与 `W`（文件树页）SHALL 读写同一忽略空白状态：任一页切换后两页的标题 badge、变更列表 reload 结果与 `DIFFWALK_WHITESPACE` 初始值语义一致，outdated 状态 MUST 继续按完整变更集推导（隐藏的仅空白文件上的评论不翻转 outdated）。

#### Scenario: 树页切换影响 diff 页
- **WHEN** 用户先按 `W` 隐藏仅空白文件，再打开 diff 页
- **THEN** diff 页标题显示 `[ignore-ws]` 且隐藏文件上的评论未变为 outdated

### Requirement: diff 页审阅键位与文档同步

diff 页键位表 SHALL 新增 `v`（切换当前文件 reviewed）与 `V`（切换全部 reviewed）；diff 页 footer hint MUST 在 whitespace 提示之后含 `v reviewed`；README 键位块 MUST 含两行（`| \`v\` | mark the current file reviewed / unreviewed |`、`| \`V\` | toggle all files reviewed (mark every file in the change set, or clear all marks) |`），README Reviewing 段落 MUST 说明 diff 页可直接切换审阅标记。

#### Scenario: 键位与 hint
- **WHEN** 文件在 diff 页打开（非搜索/编辑/outdated 模态）
- **THEN** footer hint 含 `v reviewed`，按 `v` 切换当前文件 reviewed，按 `V` 切换全部文件

#### Scenario: 文档一致
- **WHEN** 运行 `UPDATE_README=1 go test ./internal/ui -run TestReadmeKeymapUpToDate`
- **THEN** README 键位块包含 `v` 与 `V` 两行

### Requirement: hunk 导航边界反馈
diff 页的 hunk 导航（`[` 上一个、`]` 下一个）在目标存在时 MUST 跳到该 hunk 首行并保持光标可见；目标不存在（已在首个/最后一个 hunk 或文件无 hunk）时 MUST 保持光标不变并在状态栏给出对应提示，不得静默无动作。

#### Scenario: 边界跳转
- **WHEN** 用户在 diff 页反复按 `]` 直到到达最后一个 hunk 后再次按下
- **THEN** 光标停在最后 hunk 首行，状态栏显示 `already at last hunk`
