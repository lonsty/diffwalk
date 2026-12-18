# Design

## Context

See proposal.md 的 Why；行为契约见 `specs/review-state/spec.md`。

现状（`internal/ui/model.go`、`internal/ui/store.go`）：

- 审阅标记持久化在 `.git/diffwalk/state.json` 的 `ranges`：`rangeKey(mode, source, target) -> path -> "sourceHash:targetHash"`；`store.Load(mode, source, target, paths, fps)` 只在启动同步 `reload()` 与异步 `reloadCmd` 里比对指纹恢复标记；`store.Save` 写入 `reviewed` 集合与 `m.fingerprints` 快照。
- `reload()` 与 `reloadCmd()` 在开始前收集旧 `m.files` 中 `f.Reviewed == true` 的路径，直接合并进 `reviewed`（`reloadCmd` 的 `oldReviewed`；`reload()` 从 `m.files` 收集 `reviewed`），因此内存中已审阅状态绕过指纹校验被无条件保留；`reloadCmd` 结束后 `m.fingerprints = msg.fingerprints`（新指纹），下一次 `persist` 会把未变化判定错误地持久化为已审阅。
- `reloadCmd` 在异步 goroutine 里运行期间，用户可能已切换 ref/mode 或重新加载（`reloadGen` 丢弃过期结果）；`m.source`/`m.target` 会被 `Resolved` 规范化（commit hash 可能变化，例如分支 `master` 解析为 commit 或分支 tip 变化）。
- diff 页 `loadCmd` 目前只取 diff 与评论 outdated 状态，不校验当前文件的审阅指纹；打开 diff 会自动标记已审阅（`openDiff`），刷新 `r` 需要能检测该文件是否在审阅后变化。
- 指纹计算 `fingerprintsFor(repo, source, target, paths)` 按侧批量（`ls-tree` / `hash-object --stdin-paths`），单文件变更时只刷新该路径。测试 `TestToggleReviewMarkDoesNotScaleGitCalls` 断言单次切换 mark 的 git 调用 ≤ 2。

## Goals / Non-Goals

**Goals:**

- 重新加载（同步/异步）、切换范围/模式、diff 页刷新时按内容指纹重新校验已审阅状态；已改文件转为未审阅并持久化。
- 保持现有持久化格式、批量指纹获取和单文件刷新成本约束。
- 补充回归测试：已审阅文件内容变化后 `r` 重载转为未审阅、未变保持、切换范围/模式不携带旧标记、diff 页刷新失效提示。

**Non-Goals:**

- 不改变评论的 active/outdated 判定、存储与导出格式。
- 不把审阅状态迁移到 SQLite 或新存储；不新增依赖。
- 不做文件变化自动轮询/监听；只在加载、重载、刷新等既有交互时机校验。
- 不改变 `r`/`R` 键位与审阅切换语义。

## Decisions

### 1. 记录已加载范围的键（range identity）

model 新增 `rangeScope string`（或 `loadedRange` 结构），由 `rangeKey(m.compare, m.source, m.target)` 计算，在 `reload()` / `reloadCmd()` 成功装载后更新；`reloadCmd` 闭包携带发起时的 `mode/source/target` 键。

- 重载开始收集旧标记时，仅当旧 `rangeScope` 与本次发起的范围键一致才允许携带内存中的已审阅标记；否则不带入任何旧标记（新范围只靠 `store.Load` 按自身持久化标记与指纹恢复）。
- 原因：范围/模式切换后同一路径的旧审阅与旧指纹都不再有意义，且不能只比较路径。
- 备选：每次 reload 都从 `store.Load` 重读并忽略内存旧标记——但用户在本次会话里刚切换审阅、尚未来得及 persist 的瞬时状态会丢（实际上 syncReviewed 已同步 persist，风险小），且 `store.Load` 对未落盘的标记不可见；保留“同范围 + 旧指纹一致”路径更贴近“重新加载保留未变化文件的标记”，同时不破坏未持久化的场景。采用方案：`oldReviewed` 与 `oldFps` 都从 model 取，逐路径比较。

### 2. 携带旧标记时校验旧指纹

在 `reloadCmd`（以及同步 `reload`）里：

- 发起时快照 `oldReviewed`（已审阅路径）与 `oldFps`（这些路径在 model `m.fingerprints` 中的旧指纹，以及旧 `rangeScope`）。
- 异步结果拿到 `paths` 后计算 `fps := fingerprintsFor(repo, source, target, paths)`（已有一次批量）。
- 对每个 `oldReviewed[p]`：仅当 `oldRangeKey == newRangeKey` 且 `oldFps[p] == fps[p]` 且 `fps[p] != ""` 时放入 `reviewed[p]`；否则丢弃。
- 然后 `store.Load(...)` 叠加持久化标记（同样只保留指纹一致的），最终 `files[i].Reviewed = reviewed[files[i].Path]`。
- 同步 `reload()` 用相同规则（旧快照在函数开头取，重算 `fps` 后比较）。
- 范围键一致性的比较必须使用规范化后的 source/target（`Resolved` 之后的 `Rev()`，或发起时快照与结果快照使用的同一 pair）；发起时 `m.source/m.target` 已是上一次 Resolved 的 Ref，异步开始前但 `Resolved` 可能改变 `Rev()`? `Ref.Resolved` 填充 Commit/Short 但不改变 `Rev()`（Rev 返回 Commit 若能则 Branch）；为稳妥，携带比较在结果回填后用 `rangeKey(mode, msg.source, msg.target)` 与发起时 `oldScope` 比较。
- 备选：仅在 `persist` 时按指纹过滤——已审阅状态在 UI 上仍错误显示一段时间，且首次渲染不一致，拒绝。

### 3. diff 页刷新与打开文件校验

- `loadCmd(path)` 在异步 goroutine 里除 diff/outdated 外，计算当前文件指纹 `fp := fingerprintsFor(repo, source, target, []string{path})[path]`，并随 `diffLoadedMsg` 返回 `fingerprint string`（以及发起时的 path/scope）。
- 处理 `diffLoadedMsg` 时：若该文件在 `m.files` 中已审阅且 `m.fingerprints[path]` 与返回的 `fp` 不同（且 `fp` 非空），把 `f.Reviewed` 设为 false，更新 `m.fingerprints[path] = fp`（避免用旧指纹），调用 `syncReviewed()`/persist（或用 `m.persist(path)` 刷新该文件指纹并写盘），状态栏提示 `review invalidated · file changed`（可包含文件名）。
- 打开 diff（`openDiff`）时若文件未审阅会先标记已审阅；当打开时拿到新指纹，若发现该文件先前已审阅且指纹已变，转为未审阅（打开后看的是新内容，但语义上“旧审阅失效”；避免自动重新标为已审阅：`openDiff` 在当前代码里对 `!Reviewed` 一律标记——需要在 openDiff 时先校验：加载前用当前指纹与存储比较判断旧审阅是否已失效，若失效则不自动标记）。设计：`openDiff` 保留“打开文件即标记已审阅”的现有会话行为，但 `diffLoadedMsg` 返回的指纹与 model 记录不同时，若打开时自动标记用的旧指纹已过期，先置 false 并提示（即刚打开看到的新内容留给用户决定/下一步切换）。
  - 简化：在 `openDiff` 发起前不标记；等 `diffLoadedMsg` 返回指纹后，若文件指纹与旧记录不一致（旧审阅失效）→ 提示失效并保持未审阅；若一致且打开的是新文件 → 标记已审阅。但既有测试 `TestOpenDiffMarksReviewedAndPersists` 期望打开后立即 `m.diffFile.Reviewed == true`（通过 `runCmd` 跑完 cmd 后）。需要在测试与实现间保持：`runCmd` 会执行 loadCmd 并应用 diffLoadedMsg，所以仅在加载完成后标记也能通过测试，但 `openDiff` 同步返回后的 `m.diffFile.Reviewed` 在 `runCmd` 之前会是 false——检查测试是先 `nm, cmd := m.Update(enter)` 再 `m = runCmd(...)` 后断言，安全。
  - 另一个细节：`openDiff` 打开前 `m.diffFile` 指向 `files` 副本；加载完成后需更新 `f.Reviewed` 并 `syncReviewed` 同步 tree。用 `rebuild` 或直接更新 `m.files` 中对应项并刷新 tree 节点（tree 持指针到 files 副本？`rebuild` 里 `diff.BuildTree(visible)` 用 `&files[i]`，若 `m.files` 被重建需要重建 tree）。稳妥：统一 `m.setReviewed(path, false, notice)` helper：更新 `m.files` 对应项、同步 tree 节点（遍历 tree 设置 `n.File.Reviewed`）、`diff.Annotate(m.tree)`、`m.persist(path)`（刷新该路径指纹并保存）。
- 备选：把指纹校验仅放在 `r` 重载——diff 页 `r` 现有 `loadCmd` 路径可以携带校验，openDiff 不校验；但打开文件时也应发现失效，采用统一处理。

### 4. 持久化与性能

- `persist(refresh ...string)` 保持：变化文件传入路径即只刷新该路径指纹；`reload` 结束后 `m.fingerprints = fps` 已含整批结果，不额外调用 git。
- `TestToggleReviewMarkDoesNotScaleGitCalls` 保持 ≤2 调用：`syncReviewed` 只对 changed 路径调用 `persist(changed...)`，不变。
- `store.Load` 无需改动；旧标记正确性靠 `reload`/`loadCmd` 的指纹比较保证。

## Risks / Trade-offs

- [异步 reload 与用户操作竞态（切换 range/重载）] → 现有 `reloadGen` 丢弃过期结果；发起时的 `oldScope`/`oldFps` 与结果一起使用，只在结果被接受时套用；若结果代次过期直接忽略（已存在）。
- [指纹为空/读取失败导致误失效] → `fps[p]` 空串或未知时不保留旧标记（保守视为失效），store.Load 同样不恢复；`fingerprintsFor` 对不可读文件返回空串。
- [打开 diff 自动标记的时机变化影响既有测试] → 明确 `openDiff` 与 `diffLoadedMsg` 的状态流；保留 `TestOpenDiffMarksReviewedAndPersists` 语义（runCmd 后 Reviewed=true），新增“打开已改文件不自动恢复已审阅”的测试。
- [R fetch 后 reload 的旧范围对比] → `applyFetch` 在 refs 更新时触发 `reloadCmd`，期间 `rangeScope` 尚未变（source/target 的 Rev 在 reloadCmd 结果回填前仍是旧值）；发起 `oldScope` 与结果 `rangeKey(mode, msg.source, msg.target)` 比较，若 fetch 使 target/source Rev 变化（分支 tip 前进），范围键不同则旧标记不携带，由新范围和 store.Load 恢复；这正符合“比较范围变化时不套用旧标记”。

## Open Questions

（无）
