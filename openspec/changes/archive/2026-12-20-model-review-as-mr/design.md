# Design

## Context

- 现有状态存储 `internal/ui/store.go`：`rangeKey(mode, source, target)` 生成 `source.Rev() + ".." + target.Rev()`，three-dot 加 `3dot:` 前缀；`source.Rev()`/`target.Rev()` 对分支返回分支名，对 working tree 返回 `""`，对固定提交返回 hash。`ReviewStore` 只读 `Ranges`/`Comments`/`NextCommentID` 三个字段。
- `internal/git/git.go` 的 `Ref{ Branch, Commit, Short, Behind, AtTip }`；`performReload`（`internal/ui/model.go:404`）调用 `ListChanged`、`Resolved`、`fingerprintsFor`、`store.Load/LoadComments`、`comment.ComputeOutdated`。
- 生效基线：two-dot 比较 `source..target`（target 为 working tree 时是 source 对工作区），基线是源端解析 commit；three-dot 先 `MergeBase(base, head)` 再比较 `merge-base..target`（head 为空时按 HEAD），基线是 merge-base commit。`Repository.MergeBase` 对 head 为空按 HEAD 处理。
- `comment.ComputeOutdated`（`internal/comment/outdated.go:15`）按 `target.Rev()`/`source.Rev()` 调 `FileLines` 取行，与 `Quote` 比较。
- 创建/重新挂载评论写 `Comment{ID, Old, New, Quote, Text, Resolved}`，持久化走 `persistComments` → `store.SaveComments`。
- 现有规格 `review-comments`/`review-state` 的隔离前提是“比较范围与比较模式”；`git-change-list` 保留两种比较模式与默认 two-dot。

## Goals / Non-Goals

**Goals:**
- 评论/审阅标记拥有稳定的 MR 身份；同一分支对在 working tree 与分支 tip 入口共享同一组数据。
- 每条 MR 条目记录生效基线 commit；基线变化可见提示并只重判受影响的评论。
- 每条评论记录锚定侧 blob hash，堵住行偏移/基线前进导致的静默锚错行。
- 状态结构可同时容纳多个 MR 与非分支对范围条目，互不覆盖。

**Non-Goals:**
- 不实现 MR 状态机、生命周期（open/merged/closed）、列表页或远端平台同步。
- 不移除 two-dot/three-dot，不改变比较模式的设置入口与界面徽标。
- 不改变审阅标记的“内容指纹失效”语义与已有缓存优化。

## Decisions

### 1. MR 身份与键格式

在 `internal/ui/store.go` 定义存储身份 `reviewIdentity`：

```
字段：mode（two-dot/three-dot）、kind（mr / range）、baseKey、branchKey、baseCommit
MR 键：   "<modePrefix><base分支名>...<feature分支名>"
range 键： "<modePrefix><source解析commit>..<target解析commit 或 working-tree hash>"
modePrefix：three-dot 为 "3dot:"，two-dot 为空
```

- 判定为 MR 的条件：源端 ref 是分支引用（`Branch != ""` 且不是纯 hash 选择），且目标端是 working tree（`target.Branch == "" && target.Commit == ""` 且 HEAD 在分支上，feature 分支取 `head.Branch`）或目标端是分支引用（`target.Commit == "" && target.Branch != ""`）。
- 目标端是 working tree 时，feature 分支来自 HEAD 快照的 `head.Branch`；若 detached（`head.Branch == ""`）则不构成 MR，退回 range 键。
- 源端是固定提交（picker 选历史 commit，`Ref.Commit != ""` 且 `Branch == ""`，或分支带 pin commit 且该 commit 不是分支 tip）时按固定 commit 参与 range 键；固定 hash 作为 source 不构成 MR。
- 同一分支对：`origin/master` + working tree（feature/x）与 `origin/master` + `feature/x` 生成相同 MR 键，天然共享评论与审阅标记。
- 键中只用分支名，不含 hash，因此基底前进、分支推进都不改变键，评论始终归同一 MR；equivalent-range 分裂消失。
- 备选：把解析后的 commit 对当 key——每次 fetch/commit 后键变化导致评论与审阅标记“消失”，拒绝；在 key 中保留 `target=""` 的旧形态——丢失 feature 分支身份，切换分支串数据，拒绝。

### 2. 状态文件结构与基线元数据

`storeFile` 增加条目层元数据，保留 `Ranges`/`Comments`/`NextCommentID` 的顶层形状以便最小改动，新增 `Entries`：

```go
type entryMeta struct {
    BaseCommit string `json:"baseCommit,omitempty"` // 上次加载时生效的比较基线
}
// storeFile:
//   Ranges  map[entryKey]map[path]fingerprint
//   Comments map[entryKey]map[path]map[id]Comment
//   Meta    map[entryKey]entryMeta
```

- `entryKey` 为上面生成的 MR 键或 range 键。
- `performReload` 解析当前执行比较的实际基线：two-dot `baseCommit = source 解析 commit`；three-dot `baseCommit = MergeBase(source commit, target.Rev() 或 HEAD)`。与 `Meta[key].BaseCommit` 不同时记为 `baseMoved{before, after}`，reload 结果带出。
- 保存时写入当前 `baseCommit`；`SaveComments`/`Save` 同时更新 `Meta[key]`。重载时先比较再更新内存与落盘。
- 备选：把基线存进每条评论——重复且与“MR 共享基线”语义不符，拒绝；把基线放顶层——多 MR 互串，拒绝。

### 3. 评论锚定 blob hash

`comment.Comment` 增加 `Blob string \`json:"blob,omitempty"\``（锚定侧文件 blob hash）。

- 新侧评论（`New > 0`）：锚定侧是目标侧（working tree 时为当前工作区文件 hash，`Fingerprints(target.Rev(), paths)` 已按 `hash-object` 计算；分支/commit target 时为 `ls-tree` blob hash），记录该 hash。
- 旧侧评论（`New <= 0 && Old > 0`）：锚定侧是基线侧。语义上“旧行号”属于比较基线与目标对比的旧文件：two-dot 用源端树，three-dot 用 merge-base 树。创建时统一用当前生效基线 commit 的 `revFingerprints` 取该路径 blob（`OldPath` 对重命名旧路径），记为 blob。
- 创建评论（`setComment`）、重新挂载（`confirmReattachTarget`）时从 `m.fingerprints`/一次批量 `Fingerprints(rev, paths)` 取锚定侧 blob 写入；`m.fingerprints` 已是 `"source:target"` 拼接，需要拆出或另行保留 `m.sideBlobs map[string][2]string`（源侧/基线与目标侧）。设计上在 `performReload`/`loadCmd` 处一并生成 side blob 快照存入 model，避免逐评论启动 git。
- `ComputeOutdated` 签名增加当前两侧 blob 映射 `blobs map[path]string`（键为锚定侧路径，由调用方按 `New>0` 取目标 hash、否则取基线 hash），以及评论自身 `c.Blob`：`c.Blob == ""` 或 `c.Blob != blobs[anchorPath]` 时直接标记 outdated；否则再走原有行号与 `Quote` 校验。
- `ComputeOutdated` 中旧侧 `rev` 从 `source.Rev()` 改为生效基线 commit（three-dot 为 merge-base，two-dot 为 source commit），保证旧侧行与 blob 属于同一基线快照；目标侧 `rev` 保持 `target.Rev()`（working tree 为 `""`）。
- 备选：只存整文件指纹（已存在的 `"source:target"` 对）——无法区分新侧/旧侧哪一侧变化，且评论按行，拒绝；用文件 mtime——不可靠且跨 worktree，拒绝。

### 4. 基线前进提示与重判

- `performReload` 返回 `baseMoved` 信息（旧、新短 hash，及本轮被新判为 outdated 的评论数）；`reload()` 与 `reloadMsg` 应用后调用 `setNotice`，文案含旧→新短 hash 与重新校验数量，例如 `base moved a1b2c3..d4e5f6 · 2 comments rechecked`。
- 重判只发生在 `ComputeOutdated` 按 blob 规则自然判定的评论：锚定侧 blob 未变且 quote 一致保持 active，不额外全量失效。
- 基线未变时不提示。基线变化但无评论受影响时仍提示移动（含 0 rechecked），用户可见 base 已前进。
- 备选：基线变化全量标 outdated——噪音大且与“只重判锚定侧 blob 变化”的决定冲突，拒绝。

### 5. 保留 two-dot / three-dot

- MR 键前缀继续按模式区分，评论与审阅标记按模式隔离的既有行为不变。
- 基线计算按模式分别实现（two-dot 用源端 commit，three-dot 用 merge-base），其余逻辑共用。

## Risks / Trade-offs

- [分支重命名/换源分支后旧 MR 键不再命中] → 评论按新键视为新 MR。
- [working tree 每有改动目标侧 blob 就变，评论立即 outdated] → 这正是“对着 working tree 边改边看、改后评论 outdated 需重挂”的既有预期路径；旧版依赖 quote 一致可能误判 active，现将明确 outdated。
- [旧侧评论基线取 merge-base 后与 source 分支名分开存] → 基线 commit 已在 MR Meta 中保存；模型上同时保留生效基线 commit 供 old 侧读取。
- [工作区有多个 worktree 检出同一分支] → 评论按分支名共享，另一 worktree 的 working tree 内容不同会使部分评论 outdated，符合“同一 MR 评论落到一起”。
- [每文件新增一侧 blob 读取可能增加 git 调用] → 复用 `Fingerprints`/`revFingerprints` 批量接口；在 reload 与 diff 加载同一批路径各一次，不逐评论调用。

## Migration Plan

无。
