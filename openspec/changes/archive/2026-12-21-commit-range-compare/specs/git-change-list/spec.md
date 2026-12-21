# Spec Delta

## ADDED Requirements

### Requirement: commit 范围解析与空树/第一父规则
系统 SHALL 支持把单个 commit 或连续 commit 区间解析为比较范围：单 commit 的比较基线为其第一父提交（`commit^1`），连续区间 `oldest..newest` 的基线为 `oldest` 的第一父提交；根提交没有父提交时 MUST 使用 git 空树对象作为基线；merge commit MUST 使用其第一父提交。比较 MUST 按两端的树直接 diff（two-dot），MUST NOT 应用 three-dot 的 merge-base 逻辑。仅含 `Commit` 的 ref MUST 把该 commit 作为其 rev 解析，不得当作 working tree。

#### Scenario: 单 commit 范围
- **WHEN** 对非根 commit 解析单 commit 范围
- **THEN** 基线为该 commit 的第一父，head 为该 commit 本身，计数为 1

#### Scenario: 根提交范围
- **WHEN** 对仓库根 commit 解析单 commit 范围
- **THEN** 基线为空树对象，head 与变更列表为该 commit 相对空树的全部新增文件

#### Scenario: 连续 commit 区间
- **WHEN** 解析 `oldest..newest` 连续区间
- **THEN** 基线为 `oldest` 的第一父，head 为 `newest`，文件列表为该区间内所有提交的合并变更

#### Scenario: 仅 commit 的 ref 作为比较端
- **WHEN** 比较端是只携带完整 commit hash 的 ref
- **THEN** 差异读取使用该 commit 的树，而不是工作区

#### Scenario: merge commit 取第一父
- **WHEN** 解析的 commit 是 merge commit
- **THEN** 基线为其第一父提交
