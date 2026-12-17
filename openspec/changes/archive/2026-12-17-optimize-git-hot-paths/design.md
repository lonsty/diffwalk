# Design

## Context

当前实现（`internal/ui/store.go`、`internal/ui/model.go`、`internal/ui/picker.go`、`internal/ui/quickpick.go`）有三处同步 git 调用集中在交互热路径：

1. `syncReviewed()` → `persist()` → `ReviewStore.Save()` 遍历所有已读文件，每个文件调用 `fingerprint()`，即 `Repository.Fingerprint` 两次（源端 `rev-parse <rev>:<path>`、目标端 `hash-object -- <path>` 或 `rev-parse`）。`ReviewStore.Load()` 同样对每个变更文件逐文件算指纹。`openDiff` 对未标记文件自动调 `syncReviewed()`，所以打开文件也会触发。
2. `finishPick()` 直接调用同步的 `m.reload()`；而 `reloadCmd()` 已是异步路径并带 `reloadGen` 代号。`reload()` 内部还会调 `refreshQuickPicks()`，`openRepo`/`New` 也同步。
3. `computeQuickPicks(repo, lastN)` 每次刷新都跑 `HeadBranchName`、`rev-parse HEAD`、`rev-parse --short`、`rev-list --count HEAD`，外加每个快捷项一次 `rev-parse --verify HEAD~n` 与 `Resolved` 的若干次调用；`New()` 里 `reload()` 和 `New` 尾部各调一次 `refreshQuickPicks()`。

约束：`state.json` 的文件格式与范围键（`source..target` 及 `3dot:` 前缀）不能变；指纹失效语义（两端内容变化即失效、评论保留）不能变；没有仓库或只读 git 目录时持久化失败仍不能崩溃或阻塞。

## Goals / Non-Goals

**Goals:**
- 审阅标记/评论保存与恢复不再按文件数启动 git 进程；每次按键的 git 调用量与变更集规模无关（O(1) 级）。
- ref picker 确认选择走异步重载，按键/鼠标处理不阻塞。
- 快捷项刷新合并为一次 HEAD 快照，启动时不重复刷新。

**Non-Goals:**
- 不改动 diff 渲染（delta）路径、仓库扫描（`scanRepos` 串行 `git status`）与 pageSpec 框架收尾。
- 不改 `state.json` 结构、键格式，也不引入新依赖。
- 不做后台预计算/文件监听。

## Decisions

### D1：变更列表加载时批量取指纹并缓存

在 `git.Repository` 增加批量指纹方法，例如 `Fingerprints(rev string, paths []string) map[string]string`：
- 目标端为 working tree（`rev == ""`）：用一次 `git hash-object --stdin-paths` 或逐文件存在性检查后批量 `ls-files`/`hash-object`，缺失文件记 `"missing"`。注意 `hash-object --stdin-paths` 一次进程处理全部路径，与现有 `hash-object --` 结果一致。
- 目标端为 ref：用一次 `git ls-tree -r <rev> -- <paths...>` 取得 `<blobsha>\t<path>`，缺失记 `"missing"`。一次进程得到全部路径对象 ID。
- 保留单文件 `Fingerprint` 作为小路径回退（或仅在批量接口失败时降级）。

指纹快照在 `reload` 与 `reloadCmd` 中按当前 `files` 的路径计算一次，随 `reloadMsg` 回传给 `model`（新增字段 `fingerprints map[string]string`，键为 `path`，值为 `srcFP+":"+dstFP` 同现有格式）。`ReviewStore.Load` 使用传入快照校验恢复；`ReviewStore.Save` 使用传入快照写入 `state.json`。`model.persist` / `persistComments` 只读 `m.fingerprints`；为避免“打开后外部修改再重新标记却写入旧指纹”的语义回退，切换标记（空格）与打开文件自动标记时只重算**本次变化的这一个文件**的指纹（固定 1 个文件的 git 调用，与已阅文件总数无关）并更新快照，其余已阅文件仍复用缓存。`openDiff`、`syncReviewed`、`toggleCommentResolved` 不遍历全部已阅文件。重命名文件按现有语义以新路径为键，源端不存在新路径时记 `"missing"`，须与单文件 `Fingerprint` 一致。

启动（`New`）时同步 `reload()` 同样计算一次批量快照；`reload()` 与 `reloadCmd()` 共享构造快照的辅助函数，避免两份逻辑漂移。

备选：
- 仅增量计算新增标记文件的指纹：仍需处理首次加载全部已读文件（`Load` 校验），且缓存失效逻辑复杂；批量一次（1-2 个进程）已足够便宜。
- 指纹改用文件 mtime/size：语义弱于内容指纹，且改 `state.json` 格式，否决。

### D2：finishPick 走异步 reloadCmd

`finishPick()` 关闭 picker、重置树光标/偏移，返回 `m.reloadCmd()`；不设 notice（沿用现有无提示）。加载态 `m.reloading=true` 由 `reloadCmd()` 设置，状态栏已有 `reloading…` 显示。`reloadMsg` 到达时按 `reloadGen` 丢弃过期结果（现有机制）。双击分支默认项和 Enter 最终都调用 `finishPick()`，因此路径自然一致。

备选：保留同步 reload 但把 `ListChanged` 移到 `tea.Cmd`——那就是 `reloadCmd`，无额外收益。删除 `finishPick` 内的同步错误处理（错误由 `reloadMsg.err` → `m.listErr` 显示在状态栏）。

### D3：HEAD 快照一次取得，去除重复刷新

新增内部结构（如 `headSnapshot{hash, short, branch string, count int}`），由 `git.Repository` 一次性取得：
- `branch := HeadBranchName()`（1 次 `rev-parse --abbrev-ref HEAD`）
- `hash := rev-parse --verify HEAD`，`short := rev-parse --short HEAD`，`count := rev-list --count HEAD`
- 若嫌 4 次仍多，可改用一次 `git log -1 --format=%H %h` 拿 hash+short（1 次），加 `rev-list --count` 与 `rev-parse --abbrev-ref`，共 3 次；实现时选最简且可测者。`rev-parse --verify HEAD` 失败时返回零值快照，快捷项按现有规则全部隐藏/降级。

`computeQuickPicks(repo, headSnap, lastN)` 使用快照，不再内部调用 `HeadBranchName`/`rev-parse HEAD`/`rev-list --count`。`HEAD~n` 的 `rev-parse --verify HEAD~n` 仍按需执行（最多 2 次，因只有 `²` 和 `³`），可接受；`Resolved` 内部调用不变（仅在每次刷新对最多 3 项，量固定）。`refreshQuickPicks` 在 `reload()` 与 `reloadMsg` 处理中各调一次；`New()` 里 `reload()` 已调 `refreshQuickPicks()`，因此去掉 `New` 尾部重复调用（或保留幂等，但测试可断言一次）。

`quickNError` 用同一快照的 `count` 判断 `n >= count`，省掉一次 `rev-list --count HEAD`，仍保留 `rev-parse --verify HEAD~n` 的最终校验。

## Risks / Trade-offs

- [批量指纹与逐文件指纹结果不一致] → 精确比较：`ls-tree -r` 输出完整 blob hash 与 `rev-parse rev:path` 一致；`hash-object --stdin-paths` 输出与 `hash-object -- path` 一致。测试对比两者在新增/修改/删除/重命名/非 ASCII 路径下结果相同；缺失文件统一 `"missing"`。
- [working tree 中文件在获取快照后被修改] → 标记/取消标记与打开文件自动标记时只重算本次变化文件的指纹（见 D1），因此用户对已修改文件重新标记会写入新指纹，与现行为一致；未变化文件的指纹复用加载时快照。会话内其余文件若在加载后被外部修改，其已阅标记保留到下次 reload 重算校验——比“每次保存都重算”略宽松，但避免 O(N) 进程，且 reload（`r`）即可刷新。
- [`hash-object --stdin-paths` 对路径含换行不安全] → `--stdin-paths` 以换行分隔且不引号转义，路径含换行会被拆错。实现时对含换行/制表符的路径单独逐文件调用 `hash-object -- <path>`，其余路径走批量 `--stdin-paths`（或 `-z` 输入变体可用时统一走 `-z`）；在 `internal/git` 测试中加路径含制表符与换行的用例，对比与单文件结果一致。
- [去重 `New` 的 `refreshQuickPicks` 改变测试对调用次数的预期] → 现有 quickpick 测试多为行为断言，如发现依赖调用次序则更新测试，不改变行为。
- [异步 `finishPick` 后立即操作树（如连按 Enter）] → `reloading` 时 `reloadMsg` 会覆盖 `files`/`tree`，若用户在加载中操作旧树，打开 diff 仍基于旧 `files`；现有 `c` 切换模式已是这种行为，保持一致。可选在 `reloading` 时允许操作旧树，无需阻塞（与现有异步刷新一致）。

## Migration Plan

无数据迁移：`state.json` 格式不变。上线后旧状态文件可直接读取；每次启动按当前文件计算快照，指纹比较结果与之前一致。回滚即还原代码，无兼容问题。
