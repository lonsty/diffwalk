# Design

## Context

当前实现是单层 `package main`：`main.go`（git 数据层与树构建）、`ui.go`（1863 行，包含 4 个页面、鼠标、布局与异步渲染）、`style.go`（主题、图标、宽度测量）、`app.go`（入口与 `--debug-diff`）、`dev_preview.go`（preview 构建标签）。包级全局状态包括 `repoRoot`/`rootOnce`、`remotes`、`theme`、`useIcons`、`version`，测试通过改写并冻结 `sync.Once` 来隔离仓库根目录。

已知行为缺陷：`listChanged` 用 `fileExists(path)` 判断 `IsDeleted`，这是从工作区文件系统读取，而不是从被比较的目标 ref 读取；同一比较范围被 `diffRange` 多次调用；所有 diff 均带 `--no-renames`。审阅标记只存在内存。diff 页没有 hunk 跳转和搜索。刷新走同步路径。除纯函数外几乎没有测试。

约束：保持现有 CLI、键位、环境变量、四页框架与渲染性能约束（见 `terminal-ui` 规格与 README）。不引入新依赖。Go 1.27、CI 执行 gofmt/vet（含 `preview` tag）/race 测试/构建。

## Goals / Non-Goals

**Goals:**
- 标准 Go 项目布局与分层，依赖方向单向、包间可通过接口替换以便测试。
- 由 git 数据决定状态，消除工作区推断；解析任意路径安全。
- 新增功能（持久化、hunk 跳转、搜索、异步刷新）都在清晰的边界内实现并可测。
- 用 `go test` 覆盖数据层与模型交互，不依赖真实终端。

**Non-Goals:**
- 不修改 CLI 参数、环境变量、主要键位语义与视觉设计。
- 不引入配置框架、插件系统或新的外部依赖。
- 不实现编辑器级的符号跳转、行级编辑或跨仓库比较。

## Decisions

### 1. 包布局：`cmd/diffwalk` + `internal/{git,diff,ui}`

```
cmd/diffwalk/main.go      入口：参数解析、--debug-diff、启动 tea.Program
internal/git/             Repository：git 命令封装、ref、分支/提交列表、diff 输出
internal/diff/            领域模型与纯逻辑：FileEntry、Status、tree、noisy、差集解析
internal/ui/              bubbletea model、页面、鼠标、布局
internal/ui/style.go      主题/图标/宽度工具/lineBuilder
dev_preview.go            preview tag 下的离屏驱动（保留，移动到合适包或同包）
```

依据：Go 官方《Organizing a Go module》推荐可执行文件放 `cmd/`，不对外公开的实现放 `internal/`；`internal/` 阻止外部模块依赖，允许后续调整接口。依赖方向 `cmd -> ui -> diff -> git`（`git` 不依赖 `diff`，`diff` 不依赖 `git`，仅使用值类型），防止包环。备选是把所有代码留在 `package main` 并按文件拆分——文件数增加了，但无法阻止包级全局状态与循环依赖，测试仍需构造全局环境；因此选择分目录。

### 2. 测试边界：接口定义在使用方

`ui` 对数据访问定义最小接口（如变更列表、文件 diff、分支/提交列表、审阅存储），`git.Repository` 实现它。依据：Go 谚语“accept interfaces, return structs”与“接口应定义在消费方”，接口越小越容易做 fake，也能让模型测试不启动 git 进程。`git.Repository` 本身持有工作目录与命令构造函数（`gitCmd`），可在测试中指向任意临时仓库；`Root`、`Remotes` 等通过结构体字段或方法注入，不再使用包级变量与 `sync.Once`。

### 3. 数据正确性：状态改由 `name-status` 判定，重命名默认启用

`listChanged` 的解析改为按 NUL 分隔，且同一范围只做两次批量调用：一次 `git diff --name-status -M -z` 得到状态与旧/新路径，一次 `git diff --numstat -M -z` 得到增删行数。当前实现会为状态循环再调用 `diffRange` 与 `--name-status`，并在文本行上按制表符切分；改为按 NUL 顺序读取记录后，可以安全处理含制表符/换行的路径，也不会重复求 merge-base。`IsNew`/`IsDeleted` 只来自状态字母 `A`/`D`/`R`，删除 `fileExists` 推断（解析 `numstat -z` 时重命名记录为 `added\tdeleted\t\0old\0new\0`，需按 NUL 读取后续两个路径）。

重命名：移除 `--no-renames`，`FileEntry` 增加 `OldPath string`；`Status()` 返回 `A`/`D`/`M`/`R`。`fileDiff` 对重命名文件传入 `-M` 并传递旧、新路径（`git diff -M -- old new`），使 diff 基于重命名对而不是空文件。

依据：`git diff` 的机器可读输出是 `-z` 设计的用途（`man git-diff`: 使用 NUL 分隔以处理特殊字符），解析稳定性优于文本行切分；状态由 git 计算是唯一在跨 ref 情况下正确的来源；`-M` 是 git 的默认行为，保留 `--no-renames` 只是早期简化。

### 4. 审阅状态存储：`.git/diffwalk/state.json`

键为 `sourceRev + ".." + targetRev` 的规范化范围与仓库内相对路径；值为该文件在源端与目标端的内容指纹（`git hash-object` 或对 diff 输入路径取内容哈希，源端与目标端各一个短哈希）。文件保存为 JSON，原子写（写临时文件后 rename）。加载时只命中当前范围，且指纹与当前计算值一致才恢复标记。写入失败只记录到日志/忽略，不影响会话内状态。

依据：git 目录天然不应进入版本控制，且每 worker/副本隔离；指纹能处理“同一范围但文件被编辑”的情况（目标为 working tree 时尤其常见）。备选是以 commit hash 为键并在 HEAD 变化时整体失效——太粗，且 working tree 的修改不会改 HEAD；备选是存到 XDG 配置目录——跨仓库键需要路径+ref，且会污染用户配置目录。

### 5. diff 内 hunk 跳转与搜索

delta 渲染会移除 hunk header，因此不能从渲染结果找 `@@`。方案：渲染时保留原始 diff 的 hunk 起始行（解析原始 diff 的 `@@ -a,b +c,d @@`），并让 delta 以 `--hunk-header-style=file line-number` 或在渲染行中保留可识别的行号信息；更简单且不依赖 delta 版本的做法是使用 `--hunk-header-style` 保留 hunk 行并解析渲染后的 `@@` 文本。权衡后采用：`renderWithDelta` 增加对 delta 输出的 hunk 定位——请求 delta 时不再 `--hunk-header-style=omit`，而是 `--hunk-header-style=raw`（仅保留 `@@` 行），解析这些行的渲染行索引作为跳转目标。若 delta 不可用（回退原始 diff），原始 diff 自带 `@@` 行，同样解析。

搜索：对每行去 ANSI 后的纯文本（预先计算并缓存）做大小写不敏感子串匹配；渲染时在匹配范围上插入高亮 SGR（主题新增 `Search`/`SearchCurrent` 颜色），只对当前页面可见行做，匹配列表在查询变化时计算。搜索模式复用 picker 的输入规则：仅可打印字符进入查询，控制键作为命令（`esc` 退出、`enter` 确认并保留高亮、`backspace`）。

依据：不改 delta 输出语义、不依赖固定 delta 版本；去 ANSI 后匹配使得颜色不会打断匹配。备选是引入第三方 diff 解析库——没必要，当前只需 hunk 起始行与纯文本。

### 6. 异步刷新

`reload` 拆成纯查询 `loadChangeList(ctx) tea.Cmd`，结果以 `reloadMsg{gen, files, err}` 返回；`model` 增加 `reloadGen` 与 `reloading bool`，`r` 时更新 `reloadGen` 并发命令，过期消息丢弃。与 `diffGen` 相同模式。审阅标记合并与持久化在 `reloadMsg` 处理里完成。

依据：与已有 diff 加载模式一致，避免引入新的并发原语。

### 7. 拆文件与内部接口设计

`ui.go` 按职责拆成 `model.go`（状态、Update、消息）、`tree.go`、`diff.go`、`picker.go`、`help.go`、`layout.go`、`mouse.go`、`render.go`（行渲染工具）；每个视图函数与方法同文件。命名遵循 Go 惯例：导出标识符只在跨包时使用（`git.Repository`、`diff.Entry` 等），包内函数小写；不写 `GetFoo`；接收者名一字母或短词统一；构造器命名为 `New...`；错误用 `%w` 包装、消息小写。

依据：Go Code Review Comments 与《Effective Go》的命名/接口约定；按页面拆文件使每个文件单一职责、便于评审与测试，同时保持包内共享状态简单（同一 `model` 的字段仍在一个包内可见）。

### 8. UI 与数据层的树结构

`diff.BuildTree` 返回树节点；`ui` 只负责展开状态与渲染。目录计数通过 `diff.Annotate` 计算，修改审阅状态时只更新受影响路径的祖先节点而不是整棵树重算。树的节点需支持指针回写到 `Entry`（或 `Entry` 值按路径索引），避免当前 `buildTree` 持有 `files` 切片指针而在 `rebuild` 后失联的问题。

依据：模型与渲染分离符合单一职责；增量更新维持性能目标。

## Risks / Trade-offs

- [状态文件与 git 操作的并发] 多人同时开多个 diffwalk 实例写同一文件 → 使用原子 rename 写入，最后一次写入生效；状态只是会话辅助，不要求强一致。
- [delta 版本差异导致 hunk 行解析失败] → 渲染器对 hunk 定位做防御：解析不到 hunk 行时跳转键为空操作，不 panic；测试覆盖“delta 缺失回退原始 diff”路径。
- [重命名启用后与 `statusOf` 的兼容] 现有测试与 `statusOf` 使用 `IsNew`/`IsDeleted` 布尔 → 改为 `Status` 枚举并保留兼容辅助方法或在重构中同步更新调用点。
- [refactor 范围较大，回归风险] → 分步推进：先建包并迁移，保持现有测试通过；再修数据层缺陷与加测试；最后加新功能。运行时用 `dev_preview.go` + 手工渲染对比验证外观不变。
- [搜索高亮破坏行宽稳定性] → 高亮只增加颜色序列，不改变可见文本；宽度计算在插入高亮前完成或使用与现有相同的 `widthOf` 跳过 SGR。
- [`go test -race` 下异步刷新与模型复制] → bubbletea 的 value receiver 模型与 `tea.Cmd` 闭包只捕获拷贝；共享的 `git.Repository` 需为无状态或只读字段，避免数据竞争。

## Migration Plan

一次性重构，无数据迁移。旧版没有持久化状态，无需迁移。保留现有公开行为（CLI、键位、环境变量）。回滚即恢复本次提交。

## Open Questions

（无）
