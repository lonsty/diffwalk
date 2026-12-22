# Design

## Context

- `ReviewIdentity(repo, mode, base, head, headBranch)`（`internal/store/store.go`）决定评论、回复、审阅标记与 scope 元数据的存储键。
- 现状要求 `base.Branch != "" && base.Commit == ""` 且 head 为纯分支引用或 working tree（`head.Commit == ""`）才生成 MR 键 `<modePrefix><baseBranch>...<feature>`；其他情况落到 `<modePrefix><baseCommit>..<headKey>`，其中 `ResolvedHeadKey` 对分支头解析成 commit hash、对 working tree 生成 `wt@<HEAD>`。
- 结果是：从 picker 选择 `origin/master` 的历史提交后 base 变成 `git.Ref{Branch:"origin/master", Commit:"5b914ab..."}`，同一对分支从 MR 降级为 range 键；working tree 与分支 tip 的 range 键也互不相等；任何提交或 fetch 都会改变 key，评论“消失”。
- 用户意图：评论挂在“虚拟 MR”上，类似 GitHub/GitLab PR/MR——base/head 分支无论前进多少、无论当前固定到该分支的哪个 commit 查看，评论都属于同一对分支。

## Goals / Non-Goals

**Goals:**
- 分支对比较的 scope 身份只由 `(比较模式, base 分支名, head 分支名)` 决定，`Commit`/`Behind`/`AtTip` 等只影响 diff 内容与 chip 展示。
- 固定分支上的历史 commit、在两个分支 tip 与 working tree 之间切换、分支前进或 fetch 后，scope 键保持不变。
- 只有真正无法确定分支身份的比较（detached HEAD 的 working tree，或两端都无分支名的 commit 对）才使用 range key。
- 计算 scope 不再触发额外 git 调用。

**Non-Goals:**
- 不改变 `git.Ref` 的 `Rev()`、`Resolved()` 语义，不改变 diff 内容解析、fingerprints/blob/outdated 逻辑。
- 不改变基线 commit 的计算（two-dot 为 base 解析 commit，three-dot 为 merge-base），也不抑制基线前进提示。
- 不做应用层数据迁移或兼容别名；本地数据库中因旧规则挂错 scope 的测试评论用一次性人工 SQL 修复。

## Decisions

### 1. 分支端一律参与 MR 身份

`ReviewIdentity` 判定 MR 的条件改为：

- base 端存在分支名：`base.Branch != ""`（无论 `base.Commit` 是否为空）。
- head 端存在分支名：`head.Branch != ""`（无论 `head.Commit` 是否为空），或 head 为 working tree（`Branch == "" && Commit == ""`）且检出分支 `headBranch != ""`。

满足时返回 `<modePrefix><baseBranch>...<featureBranch>`，`mr=true`。`Commit`、`Behind`、`AtTip`、`Short` 不参与键生成。例外：当 base 与 head 是同一分支且任一端固定了 commit（如快捷项 `HEAD~n..HEAD`、在同一分支上固定历史提交对当前分支）时不再视为 MR，保持按解析后 commit 计算的 range key，避免不同 `n` 或不同历史点挤进同一个 `branch...branch` MR。

- 理由：picker 选择分支上的历史 commit 仍保留 `Branch` 字段（`git.Ref{Branch: branch, Commit: hash}`），只有真正无分支的 detached/纯 hash 选择才没有 `Branch`。
- 权衡：在历史提交上查看时评论仍显示并可能立即 outdated（因为锚定侧 blob 与当前内容不同），这正是“虚拟 MR”的预期；不再为每个历史提交产生孤立评论集。

### 2. range key 只在无分支末端使用 commit

非 MR 时的键为 `<modePrefix><baseKey>..<headKey>`：

- `baseKey`：`ResolvedCommit(repo, base)`（固定 commit 直接用 `Commit`，否则解析分支/HEAD）。
- `headKey`：`ResolvedHeadKey(repo, head)`（`ResolvedCommit` 解析，detached working tree 用 `"wt@" + ResolvedCommit(repo, HEAD)`）。
- `ResolvedHeadKey` 保留原语义（`ResolvedCommit` 解析分支/commit，working tree 用 `wt@<HEAD>`），只在非 MR 时调用。
- 理由：当 base 无分支名（纯 commit 选择）时，range key 仍按解析后 commit 对隔离，兼容 CLI `--base <hash> --head <hash>` 与 detached 场景；TUI picker 选择分支上的历史 commit 时 `git.Ref` 仍携带 `Branch`，因此仍走 MR；CLI 分支名参数同样携带 `Branch`，纯 hash 参数不携带。

### 3. 统一 head 分支来源

新增 model 辅助 `headBranchName()`：优先 `m.headInfo.Branch`，空时回退 `m.repo.HeadBranchName()`；`rangeKey`、`performReload`、`applyCreate`、`persist` 的 kind 判定统一使用它，避免创建评论与持久化标记对 MR/range 分类不一致。

## Risks / Trade-offs

- [固定 base commit 与分支 tip 的 diff 内容不同却共享评论] → 评论按锚定侧 blob hash 判定 active/outdated，切换后状态正确；这是虚拟 MR 的预期代价。
- [两个不相关分支 tip 恰好同 commit hash] → 身份仍按分支名区分，不会串数据。
- [本地已有按旧 range 键存储的评论不自动可见] → 一次性人工修复本地 3 条测试评论；不写兼容层。

## Migration Plan

应用代码不做迁移。本地 `~/.diffwalk/diffwalk.db` 中 3 条评论（`5b914ab...wt@9a18ab5`）通过人工 SQL 改挂到 `origin/master...yazi-all-files`，并补齐目标 scope 行。
