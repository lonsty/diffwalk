# Design

## Context

- `ReviewIdentity(repo, mode, base, head, headBranch)` 产出 scope key：MR `<prefix><baseBranch>...<featureBranch>` 或 range `<baseCommit>..<headKey>`。
- `git.Ref{Branch, Commit}`：`Branch != ""` 表示分支身份；`Commit != ""` 表示固定到某个历史提交；零值 Ref 表示 working tree。
- header chip 目前用 `refChipParts` 按 `Ref` 字段渲染，分隔符按 `m.compare` 显示 `..`/`...` 并可点击切模式；hover 只高亮无文案。

## Goals / Non-Goals

**Goals:**
- Scope 身份与 chip 形态一一对应：看到 `...` 就是分支对 MR，看到 `..` 就是精确快照 range。
- working tree 统一为 `WT` / `󰉋` 状态，不再携带会变化的 HEAD hash。
- 用户能从 hover 文案与导出文本直接拿到完整 scope 键。
- 分隔符只做 identity 视觉，不参与交互；比较模式只由 `c` 与标题徽标控制。

**Non-Goals:**
- 不改变 diff 内容解析、fingerprints、blob/outdated 判定与 baseline 前进提示。
- 不实现应用层数据迁移/兼容别名。
- 不新增浮层/tooltip；hover 文案复用 footer 中间段。

## Decisions

### 1. 身份规则

```
isMR = base.Branch != "" &&
       feature != "" && feature != base.Branch
feature = head.Branch（若 head.Branch != ""）
        = headBranch（若 head 是零值 working tree）
        = ""（若 head 是纯 commit）
```

- 两端不同分支才 MR；同分支无论是否固定 commit 都走 range。
- range：`baseCommit = ResolvedCommit(repo, base)`；`headKey = ResolvedCommit(repo, head)` 当 `head.Rev() != ""`，否则 `"WT"`。
- `ResolvedHeadKey` 不再解析 HEAD，避免 working tree 的 key 随提交变化，并消除热路径 git 调用。
- CLI 纯 commit hash 参数没有 Branch，与 TUI 纯 commit 一致走 range；分支名参数有 Branch，正常参与 MR 判定。

### 2. chip 模型

新增 `chipPart{name, hash, behind, view, wt}` 与 `chipParts()`，按 scope 是否 MR 生成：

- MR base：`name=base.Branch`；`base.Commit != ""` 且非 at-tip 时 `view=true, hash=short, behind=Behind`（渲染在 `›` 外）。
- MR head：`name=head.Branch` 或检出分支；working tree 时 `wt=true`；head 固定历史提交时同 base 的 view 后缀。
- range base：分支时 `name=Branch, hash=short(Inside), behind=Behind`；纯 commit 时 `name=short`。
- range head：working tree 时 `name=headBranch`（无则 `detached`）, `wt=true`；分支时 `name=Branch, hash=short(Inside), behind=Behind`；纯 commit 时 `name=short`。
- 分隔符 `...`（MR）/ `..`（range），不随 `compare` 变化。
- WT 图标：`󰉋`（U+F024B, nf-md-folder_open）；`DIFFWALK_ICONS=0` 时 `wt`。放在 head chip 的 `›` 外，属于 head 点击区。

### 3. 窄宽度回退

`chipRender()` 生成 base/sep/head 三段：

1. 全宽不够 `width-1` → 去掉两侧 `view` 后缀（MR 固定提交的 `@short⇣N`）。
2. 仍不够 → 循环缩短两侧较长的 branch name（尾部替换为 `…`，至少保留 1 字符），保留 `@hash` 与 WT 图标。
3. 极端宽度 → 交给现有 `trimWidth` 裁剪并保持单行。

`refChipZones`/`refChipLayout`/`hoverChipAt` 都基于同一 `chipRenderedSpans()`，保证命中列与渲染一致。分隔符不再有 zone、hover 或点击。

### 4. hover 文案

footer 中间段优先级：确认提示 > 编辑器确认 > 页面 Status(加载/错误) > notice > chip hover 文案 > 页面 Hint。`scaffold` 仅在 `statusBarText()` 为空时用 `chipHoverText(m.hoverChip)`（1 base / 2 head）替换页面 Hint，并以右裁剪模式（无省略号、丢 scope 尾部）渲染：

```
角色 值 · 状态 · click to open picker · scope <完整 key>
```

- 值：`branch`（MR tip / WT 分支）、`branch@short`（固定提交或 range 分支）、`short`（纯 commit）。
- 状态：MR wt → `working tree`；MR 有 view 后缀 → `pinned N behind tip`；MR 无后缀 → `branch tip`；range wt → `working tree`；range branch 带 Behind>0 → `commit N behind tip`；其余 → `commit`。
- 颜色用 Dim；鼠标移出/按键/切页时沿用既有 hover 清空逻辑。

### 5. 导出/发送头

`comment.Format` 增加 `scope string` 参数：首行加入 `scope: <key>`，并新增一行 `list with: diffwalk comment list --scope <key>`。`exportText()` 传入 `m.displayScope()`（已加载的 scope，保证与导出的评论一致；未加载时回退 live identity），导出剪贴板、副本与发送共用。hover footer 的 scope 也使用 `m.displayScope()`。

## Risks / Trade-offs

- [已有 comments 的旧 `wt@` scope 不再命中] → 一次性人工重挂本地 SQLite；不写迁移代码。
- [working tree key 不再区分 HEAD] → diff 内容/最终锚定仍按当前 HEAD 实时计算，评论状态由 blob 判定；切到另一 commit 的 WT 视角视为同一范围快照，符合 `WT` 状态语义。
- [同分支两端纯分支引用从 MR 变 range] → 该比较 diff 为空，无实际评论场景；规则更统一。

## Migration Plan

应用不迁移。发布后对本地 `~/.diffwalk/diffwalk.db` 备份并执行一次性重挂脚本：把 `..wt@<hash>` 结尾的 scope 改名为 `..WT`（保留 `3dot:` 前缀），合并 comments 与 marks 到目标 scope。
