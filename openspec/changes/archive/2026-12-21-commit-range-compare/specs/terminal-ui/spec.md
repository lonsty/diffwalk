# Spec Delta

## ADDED Requirements

### Requirement: 统一比较选择器与 commit 模式
ref picker 页面 MUST 作为统一比较选择器提供三种模式：`range`（默认，分支列与提交列，保留原有单端选择语义）、`commit`（单 commit）与 `commits`（连续 commit 区间），并 MUST 支持以 `1` / `2` / `3` 切换模式。`commit` 与 `commits` 模式 MUST 以单列提交列表展示提交，并在列表上方实时预览当前光标或选区的比较范围。`c` 仅在 `range` 模式切换 two-dot/three-dot。页面标题 MUST 显示当前模式，页眉徽标在选区激活时显示 `select`。

#### Scenario: 模式切换重置选区
- **WHEN** 用户按 `1` / `2` / `3` 切换模式
- **THEN** 当前选区被清除，range 模式保持原双列与单端选择行为

#### Scenario: 提交模式实时预览
- **WHEN** 用户在 commit 或 commits 模式移动光标或扩展选区
- **THEN** 列表上方预览行显示 `preview commit <short>` 或 `preview <oldest>..<newest> (N commits)`

#### Scenario: compare 切换只在 range 模式
- **WHEN** 用户在 commit 或 commits 模式按 `c`
- **THEN** 比较仍保持 two-dot，不切换为 three-dot

### Requirement: commit 模式的选区与应用
在 `commit` 模式按 `Enter` 或双击提交 MUST 应用该 commit 的 `commit^..commit` 并返回树页。在 `commits` 模式 MUST 支持 `v` 开始或取消连续选区（初始为光标行）与上下移动扩展选区，按 `Enter` MUST 应用 `oldest^..newest`。鼠标在 `commits` 模式按住提交行拖动并松开 MUST 应用跨过的连续区间；`Shift+点击` MUST 把选区从光标位置扩展到该行。

#### Scenario: 单 commit 模式应用提交
- **WHEN** 用户在比较选择器按 `2` 进入 commit 模式并把光标停在某提交上按 `Enter`
- **THEN** 比较对象变为该 commit 的 `commit^..commit`，返回文件树并重载变更列表

#### Scenario: 连续 commit 模式选择与应用
- **WHEN** 用户在 commits 模式按 `v` 后向下移动若干行并按 `Enter`
- **THEN** 比较对象变为 `oldest^..newest` 的连续区间并返回文件树

#### Scenario: 鼠标拖选连续区间
- **WHEN** 用户在 commits 模式的提交列按住鼠标从一行拖到另一行并松开
- **THEN** 选中的连续区间被应用为比较对象

#### Scenario: Shift 点击扩展选区
- **WHEN** 用户在 commits 模式按住 Shift 点击另一提交行
- **THEN** 选区从光标位置扩展到该行

### Requirement: commit 比较对象的 chip 与标题
当当前比较为单 commit 或连续 commit 区间时，header MUST 只显示一个 chip：`commit <short>` 或 `<oldest>..<newest>`，前方带 `r` 键帽，MUST NOT 显示 source→target 的双 ref 形式；点击该 chip MUST 以对应模式重新打开比较选择器。树与 diff 标题徽标 MUST 显示 `[commit]` 或 `[commits]`，且 MUST NOT 显示 `[2-dot]`/`[3-dot]`。

#### Scenario: 单 commit chip
- **WHEN** 当前比较对象是单个 commit
- **THEN** header 显示 `r ‹commit <short>›`，点击打开 commit 模式的比较选择器

#### Scenario: 连续区间 chip
- **WHEN** 当前比较对象是连续 commit 区间
- **THEN** header 显示 `r ‹<oldest>..<newest>›`，点击打开 commits 模式的比较选择器

#### Scenario: 标题徽标
- **WHEN** 当前比较对象是单 commit 或连续 commit 区间
- **THEN** 标题徽标显示 `[commit]` 或 `[commits]`
